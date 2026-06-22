package users_transport_http

import (
	"context"
	"github.com/bitBillet/todo-go/internal/core/domain"
	core_http_server "github.com/bitBillet/todo-go/internal/core/transport/http/server"
	"net/http"
)

type UsersHttpHandler struct {
	usersService UsersService
}

type UsersService interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)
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
