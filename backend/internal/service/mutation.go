package service

import (
	"context"
	"log/slog"
	"sync"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

// 購読開始とゲーム進行の順序を保ち、投稿・参加同士の DB 処理は並行させる。
type subscriptions struct {
	sender  RoomEventSender
	mu      sync.Mutex
	entries map[model.RoomID]*roomGate
}

type roomGate struct {
	sync.RWMutex
	publish sync.Mutex
	refs    int
}

type ordering int

const (
	ordered ordering = iota
	concurrent
)

func (g *subscriptions) acquire(id model.RoomID, order ordering) (*roomGate, func()) {
	g.mu.Lock()
	if g.entries == nil {
		g.entries = make(map[model.RoomID]*roomGate)
	}
	entry := g.entries[id]
	if entry == nil {
		entry = &roomGate{}
		g.entries[id] = entry
	}
	entry.refs++
	g.mu.Unlock()
	lock, unlock := entry.Lock, entry.Unlock
	if order == concurrent {
		lock, unlock = entry.RLock, entry.RUnlock
	}
	lock()
	return entry, func() {
		unlock()
		g.mu.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(g.entries, id)
		}
		g.mu.Unlock()
	}
}

// LockRoom は初期状態の読み取りから購読登録までイベントの割り込みを防ぐ。
func (g *subscriptions) LockRoom(id model.RoomID) func() {
	_, release := g.acquire(id, ordered)
	return release
}

type command struct {
	tx   repository.Transaction[repository.Repository]
	gate *subscriptions
}

type eventQueue struct {
	id      model.RoomID
	sender  RoomEventSender
	pending []func(context.Context) error
}

func (c command) run(ctx context.Context, id model.RoomID, order ordering, fn func(repository.Repository, *eventQueue) error) error {
	gate, release := c.gate.acquire(id, order)
	defer release()
	queue := eventQueue{id: id, sender: c.gate.sender}
	if err := c.tx(ctx, func(store repository.Repository) error { return fn(store, &queue) }); err != nil {
		return err
	}
	// 同じ変更の通知をひとまとまりでキューに入れる。DB 接続はすでに返却済み。
	gate.publish.Lock()
	defer gate.publish.Unlock()
	for _, send := range queue.pending {
		if err := send(ctx); err != nil {
			slog.ErrorContext(ctx, "room event broadcast failed", "room_id", id, "error", err)
		}
	}
	return nil
}

func (q *eventQueue) room(value event.Event) {
	q.pending = append(q.pending, func(ctx context.Context) error { return q.sender.SendRoom(ctx, q.id, value) })
}

func (q *eventQueue) participant(user model.UserID, value event.Event) {
	q.pending = append(q.pending, func(ctx context.Context) error { return q.sender.SendParticipant(ctx, q.id, user, value) })
}
