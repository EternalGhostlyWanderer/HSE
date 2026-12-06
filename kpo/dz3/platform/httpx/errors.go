// Package httpx — общий HTTP-код сервисов: формат ошибки, маршрутизатор, middleware, клиент, запуск сервера.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// APIError — ошибка в едином для всех сервисов формате: код для программ, текст и подсказка для человека,
// Service — какой сервис не справился (для 503 это упавший сосед, а не тот, кто ответил).
type APIError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
	Service string `json:"service,omitempty"`
}

func (e *APIError) Error() string {
	return e.Message
}

type errorBody struct {
	Error *APIError `json:"error"`
}

// NewError собирает APIError; удобно в таблицах соответствия «доменная ошибка → HTTP».
func NewError(status int, code, message, hint string) *APIError {
	return &APIError{Status: status, Code: code, Message: message, Hint: hint}
}

// WriteJSON пишет ответ с отступами: JSON читают люди в Postman и Swagger.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(v)
}

// WriteError пишет ошибку; если это не APIError, наружу уходит 500 без внутренних подробностей.
func WriteError(w http.ResponseWriter, err error) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		apiErr = NewError(http.StatusInternalServerError, "internal", "Внутренняя ошибка сервиса",
			"Повторите попытку; если ошибка не проходит, подробности есть в логах сервиса")
	}
	WriteJSON(w, apiErr.Status, errorBody{Error: apiErr})
}

// DecodeJSON читает тело запроса строго: неизвестные поля и мусор после JSON — ошибка 400.
func DecodeJSON(r *http.Request, v any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return NewError(http.StatusBadRequest, "invalid_json",
			fmt.Sprintf("Тело запроса — не JSON нужного вида: %v", err),
			"Сверьте поля запроса со Swagger")
	}
	if decoder.More() {
		return NewError(http.StatusBadRequest, "invalid_json", "После JSON в теле запроса есть лишние данные",
			"Отправьте ровно один JSON-объект")
	}
	return nil
}
