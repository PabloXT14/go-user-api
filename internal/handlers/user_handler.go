package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/pabloxt14/go-user-api/internal/models"
	"github.com/pabloxt14/go-user-api/internal/repositories"
)

type UserHandler struct {
	repository *repositories.UserRepository
}

func NewUserHandler(repository *repositories.UserRepository) *UserHandler {
	return &UserHandler{
		repository: repository,
	}
}

// DTO utilizado para receber os dados do usuário.
type userRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

// Estrutura padrão das respostas de erro.
type Response struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// Função utilitária para escrever uma resposta JSON.
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(resp)

	if err != nil {
		slog.Error("failed marshall json data ", "error", err)

		writeJSON(w, http.StatusInternalServerError, Response{Error: "Error encoding JSON"})

		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write response to client", "error", err)

		return
	}
}

// Decodifica o corpo JSON da requisição.
func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // Limita o tamanho do corpo da requisição para 1MB

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Garante que não haja campos desconhecidos no JSON

	if err := decoder.Decode(destination); err != nil {
		slog.Error("failed to decode json data ", "error", err)
		return err
	}

	// Impede que a requisição contenha múltiplos objetos JSON.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain only one JSON object")
	}

	return nil
}

// Valida os dados enviados pelo cliente.
func validateUser(user userRequest) string {
	user.FirstName = strings.TrimSpace(user.FirstName)
	user.LastName = strings.TrimSpace(user.LastName)
	user.Biography = strings.TrimSpace(user.Biography)

	firstNameLength := utf8.RuneCountInString(user.FirstName)
	lastNameLength := utf8.RuneCountInString(user.LastName)
	biographyLength := utf8.RuneCountInString(user.Biography)

	if firstNameLength < 2 || firstNameLength > 20 {
		return "First name must be between 2 and 20 characters"
	}

	if lastNameLength < 2 || lastNameLength > 20 {
		return "Last name must be between 2 and 20 characters"
	}

	if biographyLength < 0 || biographyLength > 450 {
		return "Biography must be between 0 and 450 characters"
	}

	return ""
}

// Converte o DTO em um modelo User.
func toUser(request userRequest) models.User {
	return models.User{
		FirstName: strings.TrimSpace(request.FirstName),
		LastName:  strings.TrimSpace(request.LastName),
		Biography: strings.TrimSpace(request.Biography),
	}
}

// USER HANDLER METHODS

// POST /api/users
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request userRequest

	if err := decodeJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{Error: "Invalid JSON request body"})
		return
	}

	if validationError := validateUser(request); validationError != "" {
		writeJSON(w, http.StatusBadRequest, Response{Error: validationError})
		return
	}

	user := h.repository.Add(toUser(request))

	writeJSON(w, http.StatusCreated, Response{Data: user})
}

// GET /api/users
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users := h.repository.GetAll()

	writeJSON(w, http.StatusOK, Response{Data: users})
}

// GET /api/users/{id}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))

	if err != nil {
		writeJSON(w, http.StatusBadRequest, Response{Error: "Invalid user ID"})
		return
	}

	user, exists := h.repository.GetByID(id)

	if !exists {
		writeJSON(w, http.StatusNotFound, Response{Error: "User not found"})
		return
	}

	writeJSON(w, http.StatusOK, Response{Data: user})
}

// PUT /api/users/{id}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))

	if err != nil {
		writeJSON(w, http.StatusBadRequest, Response{Error: "Invalid user ID"})
		return
	}

	var request userRequest

	if err := decodeJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, Response{Error: "Invalid JSON request body"})
		return
	}

	if validationError := validateUser(request); validationError != "" {
		writeJSON(w, http.StatusBadRequest, Response{Error: validationError})
		return
	}

	user := toUser(request)
	user.ID = id

	updatedUser, exists := h.repository.Update(id, user)

	if !exists {
		writeJSON(w, http.StatusNotFound, Response{Error: "User not found"})
		return
	}

	writeJSON(w, http.StatusOK, Response{Data: updatedUser})
}

// DELETE /api/users/{id}
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))

	if err != nil {
		writeJSON(w, http.StatusBadRequest, Response{Error: "Invalid user ID"})
		return
	}

	_, exists := h.repository.Delete(id)

	if !exists {
		writeJSON(w, http.StatusNotFound, Response{Error: "User not found"})
		return
	}

	writeJSON(w, http.StatusNoContent, Response{})
}
