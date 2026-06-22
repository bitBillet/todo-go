package users_transport_http

import (
	core_logger "github.com/bitBillet/todo-go/internal/core/logger"
	core_http_response "github.com/bitBillet/todo-go/internal/core/transport/http/response"
	"net/http"
)

func (h *UsersHttpHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHttpResponseHandler(log, rw)
}
