package handler

import (
	"context"
	"errors"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
	"github.com/traP-jp/h26_07/backend/internal/service"
)

func convertUserIDsToModel(userIDS []openapi.UserID) []model.UserID {
	var result []model.UserID
	for _, userID := range userIDS {
		result = append(result, model.UserID(userID))
	}
	return result
}

func convertOptionalUserIDsToModel(userIDs *[]openapi.UserID) []model.UserID {
	if userIDs == nil {
		return []model.UserID{}
	}
	return convertUserIDsToModel(*userIDs)
}

func convertOptionalUserIDsToModelPointer(userIDs *[]openapi.UserID) *[]model.UserID {
	if userIDs == nil {
		return nil
	}
	converted := convertUserIDsToModel(*userIDs)
	return &converted
}

func convertUserIDsToOpenAPI(userIDs []model.UserID) []openapi.User {
	var result []openapi.User
	for _, userID := range userIDs {
		result = append(result, openapi.User{UserID: openapi.UserID(userID)})
	}
	return result
}

func convertRoomSettingsToModel(settings openapi.GameSettingsInput) model.RoomSettings {
	return model.RoomSettings{
		Name:        settings.Name,
		Description: settings.Description,
		Admins:      convertOptionalUserIDsToModel(settings.AdminUserIds),
	}
}

func convertRoomSettingsUpdateToService(settings openapi.GameSettingsInput) service.RoomSettingsUpdate {
	return service.RoomSettingsUpdate{
		Name:        settings.Name,
		Description: settings.Description,
		Admins:      convertOptionalUserIDsToModelPointer(settings.AdminUserIds),
	}
}

func convertRoomSettingsToOpenAPI(settings model.RoomSettings) openapi.GameSettings {
	return openapi.GameSettings{
		Name:        settings.Name,
		Description: settings.Description,
		Admins:      convertUserIDsToOpenAPI(settings.Admins),
	}
}

func (h *HTTPHandler) UpdateGameSettings(
	ctx context.Context,
	req openapi.UpdateGameSettingsRequestObject,
) (openapi.UpdateGameSettingsResponseObject, error) {
	userID := authmiddleware.UserID(ctx)
	settings, err := h.roomService.PutSettings(ctx, model.RoomID(req.RoomID), userID, convertRoomSettingsUpdateToService(req.Body.Settings))
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return openapi.UpdateGameSettings404JSONResponse{RoomNotFoundJSONResponse: roomNotFoundResponse}, nil
		} else if errors.Is(err, model.ErrRoomForbidden) {
			return openapi.UpdateGameSettings403JSONResponse{AdminRequiredJSONResponse: adminRequiredResponse}, nil
		} else if errors.Is(err, model.ErrRoomSettingsInvalid) {
			return openapi.UpdateGameSettings400JSONResponse{
				BadRequestJSONResponse: openapi.BadRequestJSONResponse{Message: "invalid room settings"},
			}, nil
		} else if errors.Is(err, model.ErrRoomNotConfigurable) {
			return openapi.UpdateGameSettings409JSONResponse{Message: "room is not configurable"}, nil
		}
		return nil, err
	}
	return openapi.UpdateGameSettings200JSONResponse(convertRoomSettingsToOpenAPI(settings)), nil
}
