package middleware

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func CorsValidate() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     CorsAllowedOrigin,
		AllowHeaders:     CorsAllowedHeader,
		AllowMethods:     CorsAllowedMethod,
		ExposeHeaders:    CorsExposeHeader,
		AllowCredentials: true,
		MaxAge:           3600,
	})
}
