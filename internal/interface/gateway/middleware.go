package gateway

import (
	"net/http"
	"time"

	"github.com/insaneadinesia/gobang/logger"
	"github.com/suncade/gogenesis/internal/container"
)

func SetupMiddleware(handler http.Handler, container *container.Container) http.Handler {
	// CORS middleware
	handler = CORSMiddleware(handler)

	// Logging middleware
	handler = HTTPLoggingMiddleware(handler, container)

	// Recovery middleware (basic)
	handler = RecoveryMiddleware(handler)

	return handler
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func HTTPLoggingMiddleware(next http.Handler, container *container.Container) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		cfg := container.Config
		ctxLogger := logger.Context{
			ServiceName:    cfg.AppName,
			ServiceVersion: cfg.AppVersion,
			ServicePort:    cfg.AppHTTPPort,
			ReqMethod:      r.Method,
			ReqURI:         r.URL.String(),
			ReqHeader:      r.Header,
		}

		ctx := logger.InjectCtx(r.Context(), ctxLogger)

		// Create response writer wrapper to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r.WithContext(ctx))

		duration := time.Since(start)
		ctxLogger.RespCode = rw.statusCode
		ctxLogger.RespTime = duration.String()

		ctx = logger.InjectCtx(ctx, ctxLogger)
		logger.Log.TDR(ctx)
	})
}

func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
