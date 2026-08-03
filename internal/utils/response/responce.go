package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

const (
	StatusOk    = "ok"
	StatusError = "error"
)

func WriteJSON(w http.ResponseWriter, status int, data interface{}) error {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func GeneralError(err error) Response {

	return Response{
		Status: StatusError,
		Error:  err.Error(),
	}
}

func ValidationError(err validator.ValidationErrors) Response {
	var errMsge []string
	for _, e := range err {
		switch e.ActualTag() {
		case "required":
			errMsge = append(errMsge, fmt.Sprintf("field: %s is required", e.Field()))
		default:
			errMsge = append(errMsge, fmt.Sprintf("field: %s is invalid", e.Field()))
		}
	}
	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsge, ", "),
	}
}
