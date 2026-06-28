package response

import (
	"encoding/json"
	"net/http"
)

type Body struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

type APIResponse[T any] struct {
	Success bool              `json:"success"`
	Message string            `json:"message,omitempty"`
	Data    T                 `json:"data,omitempty"`
	Error   *APIError         `json:"error,omitempty"`
	Meta    map[string]any    `json:"meta,omitempty"`
	Links   map[string]string `json:"links,omitempty"`
}

type APIError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type ErrorShape func(code, message string, details map[string]any) *APIError

func OK[T any](data T, message ...string) APIResponse[T] {
	return APIResponse[T]{
		Success: true,
		Message: first(message, "ok"),
		Data:    data,
	}
}

func WithMeta[T any](res APIResponse[T], meta map[string]any) APIResponse[T] {
	res.Meta = meta
	return res
}

func Fail[T any](code, message string, status int, details map[string]any, shape ...ErrorShape) (int, APIResponse[T]) {
	build := DefaultError
	if len(shape) > 0 && shape[0] != nil {
		build = shape[0]
	}
	if status == 0 {
		status = http.StatusInternalServerError
	}
	return status, APIResponse[T]{
		Success: false,
		Error:   build(code, message, details),
	}
}

func DefaultError(code, message string, details map[string]any) *APIError {
	return &APIError{Code: code, Message: message, Details: details}
}

func JSON(w http.ResponseWriter, statusCode int, body Body) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}

func Success(w http.ResponseWriter, statusCode int, message string, data any) {
	JSON(w, statusCode, Body{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(w http.ResponseWriter, statusCode int, message string, err any) {
	JSON(w, statusCode, Body{
		Success: false,
		Message: message,
		Error:   err,
	})
}

func first(values []string, fallback string) string {
	if len(values) == 0 || values[0] == "" {
		return fallback
	}
	return values[0]
}
