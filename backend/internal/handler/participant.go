package handler

import (
	"context"
	"errors"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func (h *HTTPHandler) JoinRoom(ctx context.Context, req openapi.JoinRoomRequestObject) (openapi.JoinRoomResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.PostParticipants(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.JoinRoom404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		}
		if errors.Is(err, model.ErrRoomNotJoinable) {
			return openapi.JoinRoom409JSONResponse{Message: "room is not joinable"}, nil
		}
		return nil, err
	}

	return openapi.JoinRoom204Response{}, nil
}
