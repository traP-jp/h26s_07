package handler

import (
	"context"
	"errors"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func (h *HTTPHandler) StartGame(ctx context.Context, req openapi.StartGameRequestObject) (openapi.StartGameResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.StartGame(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.StartGame404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.StartGame403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		} else if errors.Is(err, model.ErrRoomNotStartable) {
			return openapi.StartGame409JSONResponse{Message: "room not startable"}, nil
		}
		return nil, err
	}
	return openapi.StartGame204Response{}, nil
}

func (h *HTTPHandler) FinishGame(ctx context.Context, req openapi.FinishGameRequestObject) (openapi.FinishGameResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.FinishGame(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.FinishGame404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.FinishGame403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		} else if errors.Is(err, model.ErrRoomNotFinishable) {
			return openapi.FinishGame409JSONResponse{Message: "room not finishable"}, nil
		}
		return nil, err
	}
	return openapi.FinishGame204Response{}, nil
}
