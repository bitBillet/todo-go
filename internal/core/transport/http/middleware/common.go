package core_http_middleware

import (
	"context"
	core_logger "github.com/bitBillet/todo-go/internal/core/logger"
	core_http_response "github.com/bitBillet/todo-go/internal/core/transport/http/response"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"net/http"
	"time"
)

const requestIdHeader = "X-Request-Id"

func RequestId() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestIdHeader)

			if requestId == "" {
				requestId = uuid.NewString()
			}

			r.Header.Set(requestIdHeader, requestId)
			rw.Header().Set(requestIdHeader, requestId)

			next.ServeHTTP(rw, r)
		})
	}
}

func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestIdHeader)

			l := log.With(
				zap.String("request_id", requestId),
				zap.String("url", r.URL.String()),
			)

			ctx := context.WithValue(r.Context(), "LOGGER", l)

			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewHttpResponseHandler(logger, rw)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResponse(
						p,
						"during handle http request got unexpected panic",
					)
				}
			}()

			next.ServeHTTP(rw, r)
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			w := core_http_response.NewResponseWriter(rw)
			beforeTime := time.Now()
			log.Debug(
				">>> incoming http request",
				zap.String("time", beforeTime.String()),
			)

			next.ServeHTTP(rw, r)

			log.Debug(
				"<<< done HTTP request",
				zap.Int("status_code", w.GetStatusCodeOrPanic()),
				zap.Duration("latency", time.Now().Sub(beforeTime)),
			)
		})
	}
}
