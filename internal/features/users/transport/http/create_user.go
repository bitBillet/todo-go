package users_transport_http

import (
	"encoding/json"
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

func (h *UsersHttpHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	var request CreateUserRequest
	// У чувака в видике передается r. Body, но ide ругается на такую запись
	if err := json.NewEncoder(rw).Decode(&request); err != nil {

	}
}
