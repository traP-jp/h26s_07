package handler

import (
	"context"
	"errors"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func (h *HTTPHandler) StartPick(ctx context.Context, req openapi.StartPickRequestObject) (openapi.StartPickResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.StartPick(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.StartPick404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		}
		if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.StartPick403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		}
		if errors.Is(err, model.ErrRoomPickNotStartable) || errors.Is(err, model.ErrNoDrawableBalls) {
			return openapi.StartPick409JSONResponse{Message: "pick is not startable"}, nil
		}

		return nil, err
	}
	return openapi.StartPick204Response{}, nil
}

func (h *HTTPHandler) CancelPick(ctx context.Context, req openapi.CancelPickRequestObject) (openapi.CancelPickResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.CancelPick(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.CancelPick404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		}
		if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.CancelPick403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		}
		if errors.Is(err, model.ErrRoomPickNotCancelable) {
			return openapi.CancelPick409JSONResponse{Message: "pick is not cancelable"}, nil
		}

		return nil, err
	}
	return openapi.CancelPick204Response{}, nil
}

func (h *HTTPHandler) FinishPick(ctx context.Context, req openapi.FinishPickRequestObject) (openapi.FinishPickResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.FinishPick(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.FinishPick404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		}
		if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.FinishPick403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		}
		if errors.Is(err, model.ErrRoomPickNotFinishable) ||
			errors.Is(err, model.ErrNoDrawableBalls) || errors.Is(err, model.ErrBallAlreadyPicked) {
			return openapi.FinishPick409JSONResponse{Message: "pick is not finishable"}, nil
		}

		return nil, err
	}
	return openapi.FinishPick204Response{}, nil
}
