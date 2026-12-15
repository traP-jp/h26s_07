package handler

import (
	"context"
	"errors"

	"github.com/google/uuid"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func convertMessageToOpenAPI(message model.Message) openapi.Message {
	return openapi.Message{
		MessageID: uuid.UUID(message.MessageID),
		Content:   message.Content,
		Author: openapi.User{
			UserID: openapi.UserID(message.Author),
		},
		CreatedAt: message.CreatedAt,
	}
}

func (h *HTTPHandler) CreateMessage(
	ctx context.Context,
	req openapi.CreateMessageRequestObject,
) (openapi.CreateMessageResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	content := req.Body.Content
	message, err := h.roomService.PostMessage(ctx, model.RoomID(req.RoomID), userID, content)
	if err != nil {
		if errors.Is(err, model.ErrMessageInvalid) {
			return openapi.CreateMessage400JSONResponse{Message: "message invalid"}, nil
		} else if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.CreateMessage404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomMessageNotAllowed) {
			return openapi.CreateMessage403JSONResponse{Message: "message not allowed"}, nil
		} else if errors.Is(err, model.ErrRoomMessageNotPostable) {
			return openapi.CreateMessage409JSONResponse{Message: "message not postable"}, nil
		} else {
			return nil, err
		}
	}
	return openapi.CreateMessage200JSONResponse(convertMessageToOpenAPI(*message)), nil
}

func (h *HTTPHandler) ListMessages(ctx context.Context, req openapi.ListMessagesRequestObject) (openapi.ListMessagesResponseObject, error) {
	messages, err := h.roomService.GetMessages(ctx, model.RoomID(req.RoomID), authmiddleware.UserID(ctx))
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.ListMessages404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.ListMessages403JSONResponse{Message: "room message not allowed"}, nil
		}
		return nil, err
	}
	result := make([]openapi.Message, 0, len(messages))
	for _, message := range messages {
		result = append(result, convertMessageToOpenAPI(message))
	}
	return openapi.ListMessages200JSONResponse(result), nil
}
