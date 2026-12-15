package service

import (
	"context"
	"sync"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

// subscriptions は、このプロセス内でルーム更新と WebSocket 購読開始の順序を調整する。
// DB 上の整合性は repository のトランザクションとロックが担う。
type subscriptions struct {
	sender RoomEventSender
	// mu は entries と roomGate.refs を保護する。roomGate の取得待ち中は保持しない。
	mu      sync.Mutex
	entries map[model.RoomID]*roomGate
}

type roomGate struct {
	// exclusive は排他、shared は共有ロックを使う。
	// exclusive な更新は同じルームの投稿・参加や購読登録と重ならない。
	sync.RWMutex
	// publish はコミット後の通知バッチが同時に送られないようにする。
	// shared な更新同士では、DB のコミット順と通知順は保証しない。
	publish sync.Mutex
	// refs は gate を取得済み、または取得待ちの呼び出し数。
	// 0 になった gate は entries から削除する。
	refs int
}

// roomLockMode は、同じルームの処理を直列化するか、並行実行してよいかを表す。
type roomLockMode string

const (
	// exclusive は同じルームの他の処理と重ねない。
	exclusive roomLockMode = "exclusive"
	// shared は shared の処理同士を並行実行する。
	shared roomLockMode = "shared"
)

func (g *subscriptions) acquire(id model.RoomID, mode roomLockMode) (*roomGate, func()) {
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
	// ロック取得待ちの間も refs を保持し、別の呼び出しが gate を削除しないようにする。
	lock, unlock := entry.Lock, entry.Unlock
	if mode == shared {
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

// LockRoom は初期状態の読み取りから購読登録まで排他し、その間に更新イベントが抜けるのを防ぐ。
func (g *subscriptions) LockRoom(id model.RoomID) func() {
	_, release := g.acquire(id, exclusive)
	return release
}

type command struct {
	tx   repository.Transaction[repository.Repository]
	gate *subscriptions
}

func (c command) run(
	ctx context.Context,
	id model.RoomID,
	mode roomLockMode,
	save func(repository.Repository) error,
	publish func(RoomEventSender),
) error {
	gate, release := c.gate.acquire(id, mode)
	defer release()
	if err := c.tx(ctx, save); err != nil {
		return err
	}
	// コミット後も購読登録と通知の順序を保つ。
	gate.publish.Lock()
	defer gate.publish.Unlock()
	publish(c.gate.sender)
	return nil
}
