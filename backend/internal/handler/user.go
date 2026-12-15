package handler

import (
	"context"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func (h *HTTPHandler) GetMe(ctx context.Context, _ openapi.GetMeRequestObject) (openapi.GetMeResponseObject, error) {
	return openapi.GetMe200JSONResponse{UserID: openapi.UserID(authmiddleware.UserID(ctx))}, nil
}
