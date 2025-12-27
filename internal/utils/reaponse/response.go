package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type JsonResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

const (
	StatusOK    = "Ok"
	StatusError = "Error"
)

func WriteJson(r http.ResponseWriter, status int, data any) error {
	r.Header().Set("Content-Type", "application/json")
	r.WriteHeader(status)
	return json.NewEncoder(r).Encode(data)
}

func GenerateErrorResponse(r http.ResponseWriter, status int, message string) error {
	response := map[string]string{
		"error": message,
	}
	return WriteJson(r, status, response)
}

func GenerateErrorMessage(err error) JsonResponse {
	return JsonResponse{
		Status: StatusError,
		Error:  err.Error(),
	}
}

func ValidationError(errs validator.ValidationErrors) JsonResponse {

	var errMesg []string

	for _, err := range errs {

		switch err.ActualTag() {
		case "required":
			errMesg = append(errMesg, fmt.Sprintf("field %s is required", err.Field()))
		default:
			errMesg = append(errMesg, fmt.Sprintf("field %s is invalid", err.Field()))
		}
	}

	return JsonResponse{
		Status: StatusError,
		Error:  strings.Join(errMesg, ", "),
	}
}
