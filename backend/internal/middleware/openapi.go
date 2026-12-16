package middleware

import (
	"fmt"

	"github.com/labstack/echo/v5"
	oapimiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func OpenAPIValidator() (echo.MiddlewareFunc, error) {
	spec, err := openapi.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI specification: %w", err)
	}
	// パスに /api が含まれているため、開発用ホストの指定だけを外す。
	spec.Servers = nil
	// 認証は先に実行される ForwardedUser が担当する。
	spec.Security = nil

	return oapimiddleware.OapiRequestValidator(spec), nil
}
