package middleware

import (
	"github.com/go-kratos/kratos/v2/transport/http" // nolint
	"github.com/gorilla/handlers"                   // nolint
)

var (
	allowOrigin  = []string{"*"}
	allowHeaders = []string{"X-Real-Ip", "X-Token", "X-Language-Code", "X-Country-Code", "X-Preferred-Language-Code", "X-Platform"}
	allowMethods = []string{"GET", "POST", "PUT", "HEAD", "OPTIONS", "DELETE"}
)

func CORS() http.FilterFunc {
	return handlers.CORS(
		handlers.AllowedOrigins(allowOrigin), // nolint
		handlers.AllowedHeaders(allowHeaders),
		handlers.AllowedMethods(allowMethods),
		handlers.OptionStatusCode(204),
	)
}
