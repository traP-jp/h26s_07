package handler

import (
	"github.com/traP-jp/h26_07/backend/internal/openapi"
	"github.com/traP-jp/h26_07/backend/internal/service"
)

type HTTPHandler struct {
	roomService *service.Services
}

var _ openapi.StrictServerInterface = (*HTTPHandler)(nil)

func NewHTTPHandler(roomService *service.Services) *HTTPHandler {
	return &HTTPHandler{
		roomService: roomService,
	}
}

var (
	roomNotFoundResponse  = openapi.RoomNotFoundJSONResponse{Message: "room not found"}
	adminRequiredResponse = openapi.AdminRequiredJSONResponse{Message: "admin required"}
)
