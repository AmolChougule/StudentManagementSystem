package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/AmolChougule/StudentManagmentSystem/internal/storage"
	"github.com/AmolChougule/StudentManagmentSystem/internal/types"
	response "github.com/AmolChougule/StudentManagmentSystem/internal/utils/reaponse"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {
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
		lastId, err := storage.CreateStudent(student.Name, student.Age, student.Email)
		if err != nil {
			slog.Error("Failed to create student", "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GenerateErrorMessage(err))
			return
		}

		slog.Info("Student created successfully", "student", student)

		// For now, just return a success response
		response.WriteJson(w, http.StatusCreated, map[string]int{"Id": int(lastId)})
	}
}

func GetByID(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Implementation for retrieving a student by ID can be added here
		idStr := r.PathValue("id") //idStr := r.URL.Query().Get("id") //
		slog.Info("Fetching student with ID", "id", idStr)

		// Business logic to get student by ID can be added here
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			slog.Error("Failed to parse ID", "error", err)
			response.WriteJson(w, http.StatusBadRequest, response.GenerateErrorMessage(err))
			return
		}
		slog.Info("Parsed ID", "id", id)

		student, err := storage.GetStudentByID(id) // Convert id to int64 as needed
		if err != nil {
			slog.Error("Failed to get student", "error", err)
			response.WriteJson(w, http.StatusInternalServerError, response.GenerateErrorMessage(err))
			return
		}

		slog.Info("Student retrieved successfully", "id", id)

		// For now, just return a success response
		response.WriteJson(w, http.StatusOK, student)
	}
}
