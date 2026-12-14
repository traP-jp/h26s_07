package repository

import (
	"context"
	"errors"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

var ErrInvalidRoomAggregate = errors.New("invalid room aggregate")
var ErrRoomCodeConflict = errors.New("active room code already exists")

type RoomCreator interface {
	CreateRoom(ctx context.Context, room *model.Room) error
}

type RoomReader interface {
	// GetRoom はルーム本体の行を取得する。
	GetRoom(ctx context.Context, roomID model.RoomID) (*model.Room, error)
}

type RoomLister interface {
	GetRooms(ctx context.Context) ([]*model.Room, error)
}

type RoomLocker interface {
	// GetRoomForUpdate は呼び出し元のトランザクションが終わるまでルームの行をロックする。
	GetRoomForUpdate(ctx context.Context, roomID model.RoomID) (*model.Room, error)
}

type RoomStateReader interface {
	// GetRoomStateForShare は投稿・参加中の状態変更を防ぎ、共有ロック同士は競合させない。
	GetRoomStateForShare(ctx context.Context, roomID model.RoomID) (model.RoomState, error)
}

type RoomSettingsWriter interface {
	UpdateRoomSettings(ctx context.Context, roomID model.RoomID, settings model.RoomSettings) error
}

type RoomStateWriter interface {
	UpdateRoomState(ctx context.Context, roomID model.RoomID, state model.RoomState, pickState model.RoomPickState) error
}

type PickStateWriter interface {
	UpdateRoomPickState(ctx context.Context, roomID model.RoomID, pickState model.RoomPickState) error
}

type QRCodeWriter interface {
	UpdateRoomQRCode(ctx context.Context, roomID model.RoomID, visible bool) error
}
