package users_transport_http

import (
	core_http_server "github.com/bitBillet/todo-go/internal/core/transport/http/server"
	"net/http"
)

type UsersHttpHandler struct {
	usersService UsersService
}

type UsersService interface {
}

func NewUsersHttpHandler(usersService UsersService) *UsersHttpHandler {
	return &UsersHttpHandler{
		usersService: usersService,
	}
}

func (h *UsersHttpHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
	}
}
