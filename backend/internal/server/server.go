package server

import (
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/config"
	"github.com/traP-jp/h26_07/backend/internal/handler"
	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
	"github.com/traP-jp/h26_07/backend/internal/repository/gorm"
	"github.com/traP-jp/h26_07/backend/internal/service"
)

func New(cfg config.Config, db *gorm.DB) (*echo.Echo, error) {
	validate, err := authmiddleware.OpenAPIValidator()
	if err != nil {
		return nil, err
	}
	e := echo.New()

	e.Use(middleware.Recover())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:  true,
		LogURI:     true,
		LogStatus:  true,
		LogLatency: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			slog.InfoContext(
				c.Request().Context(),
				"request",
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
			)
			return nil
		},
	}))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: cfg.CORSAllowOrigins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, "X-Forwarded-User"},
	}))

	registerRoutes(e, cfg, db, validate)

	return e, nil
}

func registerRoutes(e *echo.Echo, cfg config.Config, db *gorm.DB, validate echo.MiddlewareFunc) {
	e.GET("/healthz", handler.NewHealthHandler().Get)

	api := e.Group("", authmiddleware.ForwardedUser, validate)
	if db == nil {
		httpHandler := openapi.NewStrictHandler(handler.NewHTTPHandler(nil), nil)
		wrapper := openapi.ServerInterfaceWrapper{Handler: httpHandler}
		api.GET("/api/me", wrapper.GetMe)
		return
	}

	webSocketHub := handler.NewWebSocketHub()
	eventSender := handler.NewWebSocketEventSender(webSocketHub)
	roomService := service.NewServices(
		gormrepo.NewTransaction(db, func(r *gormrepo.Repository) repository.Repository { return r }),
		eventSender,
	)

	openapi.RegisterHandlers(api, openapi.NewStrictHandler(handler.NewHTTPHandler(roomService), nil))
	roomWebSocketHandler := handler.NewRoomWebSocketHandler(roomService, webSocketHub, cfg.CORSAllowOrigins)
	e.GET("/api/rooms/:roomId/ws", roomWebSocketHandler.Connect, authmiddleware.ForwardedUser)
}
