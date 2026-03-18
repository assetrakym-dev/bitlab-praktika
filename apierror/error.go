package apierror

import (
	"encoding/json"
	"net/http"
)

// APIError — стандартная структура ошибки API.
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return e.Message
}

// New создаёт новую APIError с произвольным кодом и сообщением.
func New(code int, message string) *APIError {
	return &APIError{Code: code, Message: message}
}

// Предопределённые ошибки.
var (
	ErrNotFound = &APIError{Code: 404, Message: "ресурс не найден"}
	ErrInternal = &APIError{Code: 500, Message: "внутренняя ошибка сервера"}
)

// Write записывает APIError как JSON-ответ в http.ResponseWriter.
func Write(w http.ResponseWriter, err *APIError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(err.Code)
	json.NewEncoder(w).Encode(map[string]any{"error": err})
}
