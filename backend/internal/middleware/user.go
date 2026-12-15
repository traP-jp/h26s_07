package middleware

import (
	"context"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type userContextKey struct{}

func ForwardedUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		req := c.Request()
		userID := strings.TrimSpace(req.Header.Get("X-Forwarded-User"))
		if userID == "" {
			return echo.ErrUnauthorized
		}
		c.SetRequest(req.WithContext(context.WithValue(req.Context(), userContextKey{}, model.UserID(userID))))
		return next(c)
	}
}

func UserID(ctx context.Context) model.UserID {
	userID, _ := ctx.Value(userContextKey{}).(model.UserID)
	return userID
}
