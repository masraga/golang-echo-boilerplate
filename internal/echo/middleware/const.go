package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

const (
	AuthValidationFilterMethodPost = "POST"
	AuthValidationFilterMethodGet  = "GET"
)

var (
	CorsAllowedOrigin []string = []string{
		"http://localhost",
		"http://127.0.0.1",
	}
	CorsAllowedMethod []string = []string{
		http.MethodGet,
		http.MethodHead,
		http.MethodPut,
		http.MethodPatch,
		http.MethodPost,
		http.MethodDelete,
	}
	CorsAllowedHeader []string = []string{
		echo.HeaderOrigin,
		echo.HeaderContentType,
		echo.HeaderAccept,
		echo.HeaderAuthorization,
	}
	CorsExposeHeader []string = []string{
		"X-Request-Id",
	}
)

var (
	skipAuthValidationFilterMap = map[string]AuthValidationFilterMethod{
		// "/api/v1/ping": {
		// 	Method: []string{
		// 		AuthValidationFilterMethodPost,
		// 		AuthValidationFilterMethodGet,
		// 	},
		// },
		"/api/v1/oauth/google": {
			Method: []string{
				AuthValidationFilterMethodPost,
			},
		},
		"/api/v1/oauth/google/callback": {
			Method: []string{
				AuthValidationFilterMethodGet,
			},
		},
		"/api/v1/auth/register/phone": {
			Method: []string{
				AuthValidationFilterMethodPost,
			},
		},
		"/api/v1/auth/otp/verify": {
			Method: []string{
				AuthValidationFilterMethodPost,
			},
		},
		"/api/v1/auth/validate/pin": {
			Method: []string{
				AuthValidationFilterMethodPost,
			},
		},
		"/api/v1/crypto/encrypt": {
			Method: []string{
				AuthValidationFilterMethodPost,
			},
		},
	}
)
