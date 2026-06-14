package users_transport_http

import (
	"encoding/json"
	"fmt"
	core_logger "github.com/bitBillet/todo-go/internal/core/logger"
	core_http_request "github.com/bitBillet/todo-go/internal/core/transport/http/request"
	"net/http"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+"`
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
	log.Debug("create user handler")
	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		
	}
	// У чувака в видике передается r. Body, но ide ругается на такую запись
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		fmt.Println("Произошла ошибка")
	}

	rw.WriteHeader(http.StatusOK)
}
