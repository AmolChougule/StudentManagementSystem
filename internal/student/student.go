package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/AmolChougule/StudentManagmentSystem/internal/types"
	response "github.com/AmolChougule/StudentManagmentSystem/internal/utils/reaponse"
	"github.com/go-playground/validator/v10"
)

func New() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Parsing the request body")

		var student types.Student

		error := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(error, io.EOF) {
			// response.WriteJson(w, http.StatusBadRequest, response.GenerateErrorMessage(error))
			response.WriteJson(w, http.StatusBadRequest, response.GenerateErrorMessage(fmt.Errorf("empty body")))
			return
		}

		if error != nil {
			slog.Error("Failed to parse request body", "error", error)
			response.WriteJson(w, http.StatusBadRequest, response.GenerateErrorMessage(error))
			return
		}

		slog.Info("Received Student", "student", student)

		// Request Validation can be added here

		if err := validator.New().Struct(student); err != nil {
			slog.Error("Validation failed for student", "error", err)

			var ValidationErrors = err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(ValidationErrors))
			return
		}

		// Business logic to create student can be added here

		// For now, just return a success response
		response.WriteJson(w, http.StatusCreated, map[string]string{"message": "Student created successfully"})
	}
}
