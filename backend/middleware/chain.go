package middleware

import "net/http"

func Chain(handler http.Handler) http.Handler {
	handler = LoggingMiddleware(handler)
	handler = CORSMiddleware(handler)
	handler = ErrorHandlingMiddleware(handler)
	return handler
}
