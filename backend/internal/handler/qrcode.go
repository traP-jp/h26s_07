package handler

import (
	"context"
	"errors"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func (h *HTTPHandler) ShowQRCode(ctx context.Context, req openapi.ShowQRCodeRequestObject) (openapi.ShowQRCodeResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.ShowQRCode(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.ShowQRCode404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.ShowQRCode403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		}
		return nil, err
	}
	return openapi.ShowQRCode204Response{}, nil
}

func (h *HTTPHandler) HideQRCode(ctx context.Context, req openapi.HideQRCodeRequestObject) (openapi.HideQRCodeResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.HideQRCode(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.HideQRCode404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.HideQRCode403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		}
		return nil, err
	}
	return openapi.HideQRCode204Response{}, nil
}
