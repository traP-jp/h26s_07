package repository

import (
	"context"
	"errors"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

var ErrInvalidRoomAggregate = errors.New("invalid room aggregate")
var ErrRoomCodeConflict = errors.New("room code already exists")

type RoomRepository interface {
	DeleteRoom(ctx context.Context, roomID model.RoomID) error
	CreateRoom(ctx context.Context, room *model.Room) error
	// GetRoom はルーム本体の行を取得する。
	GetRoom(ctx context.Context, roomID model.RoomID) (*model.Room, error)
	GetRooms(ctx context.Context) ([]*model.Room, error)
	// GetRoomForUpdate は呼び出し元のトランザクションが終わるまでルームの行をロックする。
	GetRoomForUpdate(ctx context.Context, roomID model.RoomID) (*model.Room, error)
	GetRoomState(ctx context.Context, roomID model.RoomID) (model.RoomState, error)
	// GetRoomStateForShare は参加登録のトランザクションが終わるまで状態変更を防ぐ。
	GetRoomStateForShare(ctx context.Context, roomID model.RoomID) (model.RoomState, error)
	UpdateRoomSettings(ctx context.Context, roomID model.RoomID, settings model.RoomSettings) error
	UpdateRoomState(ctx context.Context, roomID model.RoomID, state model.RoomState, pickState model.RoomPickState) error
	UpdateRoomPickState(ctx context.Context, roomID model.RoomID, pickState model.RoomPickState) error
	UpdateRoomQRCode(ctx context.Context, roomID model.RoomID, visible bool) error
	IsRoomMember(ctx context.Context, roomID model.RoomID, user model.UserID) (bool, error)
}
