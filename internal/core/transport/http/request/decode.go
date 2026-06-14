package core_http_request

import (
	"encoding/json"
	"fmt"
	"github.com/go-playground/validator/v10"
	"net/http"
)

var requestValidator = validator.New()

func DecodeAndValidateRequest(r *http.Request, dest any) error {
	if err := json.NewDecoder(r.Body).Decode(&dest); err != nil {
		fmt.Println("Произошла ошибка")
		return fmt.Errorf("decode json: %w", err)
	}

	if err := requestValidator.Struct(dest); err != nil {
		return fmt.Errorf("request validatiod: %w", err)
	}

	return nil
}
