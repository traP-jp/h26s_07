package handler

import (
	"context"
	"errors"

	"github.com/google/uuid"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func convertParticipantsToOpenAPI(participants []model.Participant) []openapi.ParticipantSummary {
	result := make([]openapi.ParticipantSummary, 0, len(participants))
	for _, participant := range participants {
		result = append(result, openapi.ParticipantSummary{
			User:     openapi.User{UserID: openapi.UserID(participant.UserID)},
			JoinedAt: participant.JoinedAt,
		})
	}
	return result
}

func convertBingoSummariesToOpenAPI(bingoSummaries []model.BingoSummary) []openapi.BingoSummary {
	result := make([]openapi.BingoSummary, 0, len(bingoSummaries))
	for _, bingoSummary := range bingoSummaries {
		bingoOrders := make([]int, 0, len(bingoSummary.BingoOrders))
		for _, bingoOrder := range bingoSummary.BingoOrders {
			bingoOrders = append(bingoOrders, int(bingoOrder))
		}
		result = append(result, openapi.BingoSummary{
			BingoOrders: bingoOrders,
			CreatedAt:   bingoSummary.CreatedAt,
			User:        openapi.User{UserID: openapi.UserID(bingoSummary.UserID)},
		})
	}
	return result
}

func convertReachSummariesToOpenAPI(reachSummaries []model.ReachSummary) []openapi.ReachSummary {
	result := make([]openapi.ReachSummary, 0, len(reachSummaries))
	for _, reachSummary := range reachSummaries {
		result = append(result, openapi.ReachSummary{
			CreatedAt: reachSummary.CreatedAt,
			User:      openapi.User{UserID: openapi.UserID(reachSummary.UserID)},
		})
	}
	return result
}

func convertRoom(room model.RoomSummary) openapi.Room {
	return openapi.Room{
		RoomID:         openapi.RoomID(uuid.UUID(room.RoomID)),
		Settings:       convertRoomSettingsToOpenAPI(room.Settings),
		State:          openapi.RoomState(room.State),
		PickState:      openapi.PickState(room.PickState),
		QrCodeVisible:  room.QrCodeVisible,
		Participants:   convertParticipantsToOpenAPI(room.Participants),
		BingoSummaries: convertBingoSummariesToOpenAPI(room.BingoSummaries),
		ReachSummaries: convertReachSummariesToOpenAPI(room.ReachSummaries),
		CreatedAt:      room.CreatedAt,
		UpdatedAt:      room.UpdatedAt,
		RoomCode:       openapi.RoomCode(room.RoomCode),
	}
}

func (h *HTTPHandler) CreateRoom(ctx context.Context, req openapi.CreateRoomRequestObject) (openapi.CreateRoomResponseObject, error) {

	room, err := h.roomService.CreateRoom(ctx, convertRoomSettingsToModel(req.Body.Settings), authmiddleware.UserID(ctx))
	if err != nil {
		if errors.Is(err, model.ErrRoomSettingsInvalid) {
			return openapi.CreateRoom400JSONResponse{
				BadRequestJSONResponse: openapi.BadRequestJSONResponse{Message: "invalid room settings"},
			}, nil
		}
		return nil, err
	}
	return openapi.CreateRoom200JSONResponse(convertRoom(room.Summary())), nil
}

func (h *HTTPHandler) GetRoom(ctx context.Context, req openapi.GetRoomRequestObject) (openapi.GetRoomResponseObject, error) {
	room, err := h.roomService.GetRoomDetail(ctx, model.RoomID(req.RoomID), authmiddleware.UserID(ctx))
	if err != nil {
		switch {
		case errors.Is(err, model.ErrRoomForbidden):
			return openapi.GetRoom403JSONResponse{Message: "room view forbidden"}, nil
		case errors.Is(err, model.ErrRoomNotFound):
			return openapi.GetRoom404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		default:
			return nil, err
		}
	}
	return openapi.GetRoom200JSONResponse(convertRoom(room)), nil
}

func convertRoomSummary(rooms []model.RoomSummary) []openapi.Room {
	result := make([]openapi.Room, 0, len(rooms))
	for _, room := range rooms {
		result = append(result, convertRoom(room))
	}
	return result
}

func (h *HTTPHandler) ListRooms(ctx context.Context, _ openapi.ListRoomsRequestObject) (openapi.ListRoomsResponseObject, error) {
	roomSummary, err := h.roomService.ListRooms(ctx)
	if err != nil {
		return nil, err
	}
	return openapi.ListRooms200JSONResponse(convertRoomSummary(roomSummary)), nil

}

func (h *HTTPHandler) DeleteRoom(ctx context.Context, req openapi.DeleteRoomRequestObject) (openapi.DeleteRoomResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	if err := h.roomService.DeleteRoom(ctx, model.RoomID(req.RoomID), userID); err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.DeleteRoom404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.DeleteRoom403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		}
		return nil, err
	}
	return openapi.DeleteRoom204Response{}, nil
}
