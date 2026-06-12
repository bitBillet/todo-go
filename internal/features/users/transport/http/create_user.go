package users_transport_http

import (
	core_logger "github.com/bitBillet/todo-go/internal/core/logger"
	"net/http"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

type CreateUserResponse struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	FullName    string `json:"full_name"`
	PhoneNumber string `json:"phone_number"`
}

// POST /users

func (h *UsersHttpHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	log.Debug("create handler")
	//var request CreateUserRequest
	// У чувака в видике передается r. Body, но ide ругается на такую запись
	//if err := json.NewEncoder(rw).Decode(&request); err != nil {
	//
	//}
}
