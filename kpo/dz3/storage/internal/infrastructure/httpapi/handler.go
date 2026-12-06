// Package httpapi — входной HTTP-адаптер сервиса хранения.
package httpapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"

	"dz3/platform/httpx"
	"dz3/storage/internal/application"
	"dz3/storage/internal/domain"
)

const service = "storage"

var (
	errNotMultipart = errors.New("ожидается multipart/form-data")
	errNoFile       = errors.New("в запросе нет поля file")
)

// HealthCheck — проверка зависимостей для GET /health; nil — проверять нечего.
type HealthCheck func(ctx context.Context) error

// Handler переводит HTTP-запросы в вызовы сценариев и ошибки — в единый формат.
type Handler struct {
	artifacts      application.ArtifactService
	maxUploadBytes int64
	log            *slog.Logger
}

// NewHandler создаёт адаптер.
func NewHandler(artifacts application.ArtifactService, maxUploadBytes int64, log *slog.Logger) *Handler {
	return &Handler{artifacts: artifacts, maxUploadBytes: maxUploadBytes, log: log}
}

// Routes возвращает маршруты сервиса, обёрнутые в стандартные декораторы.
func (h *Handler) Routes(health HealthCheck) http.Handler {
	router := httpx.NewRouter(service)
	router.Handle("POST /artifacts", h.upload)
	router.Handle("GET /artifacts/{id}", h.get)
	router.Handle("GET /artifacts/{id}/content", h.content)
	router.Handle("DELETE /artifacts/{id}", h.delete)
	router.Handle("GET /health", httpx.Health(service, health))
	return httpx.Standard(router, h.log)
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes)
	part, err := filePart(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	defer part.Close()
	artifact, err := h.artifacts.Upload(r.Context(), part.FileName(), part)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/artifacts/"+artifact.ID)
	httpx.WriteJSON(w, http.StatusCreated, artifact)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	artifact, err := h.artifacts.Get(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, artifact)
}

func (h *Handler) content(w http.ResponseWriter, r *http.Request) {
	artifact, body, err := h.artifacts.Open(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	defer body.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(artifact.Size, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": artifact.Name}))
	w.Header().Set("X-Checksum-SHA256", artifact.SHA256)
	if _, err := io.Copy(w, body); err != nil {
		h.log.Warn("файл отдан не полностью", "artifact_id", artifact.ID, "error", err,
			"request_id", httpx.RequestIDFrom(r.Context()))
	}
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.artifacts.Delete(r.Context(), httpx.Param(r, "id")); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// filePart находит часть «file» и отдаёт её потоком: файл не буферизуется ни в памяти, ни на диске.
func filePart(r *http.Request) (*multipart.Part, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, errNotMultipart
	}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, errNoFile
		}
		if err != nil {
			return nil, err
		}
		if part.FormName() == "file" {
			return part, nil
		}
		_ = part.Close()
	}
}

// fail переводит ошибку сценария в ответ; неизвестные ошибки пишутся в лог и уходят наружу как 500.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	var apiErr *httpx.APIError
	switch {
	case errors.As(err, &tooLarge):
		apiErr = newError(http.StatusRequestEntityTooLarge, "file_too_large",
			fmt.Sprintf("Файл больше %d МБ", h.maxUploadBytes>>20),
			"Уберите из архива сборочные папки (bin/, obj/, node_modules/) и отправьте снова")
	case errors.Is(err, errNotMultipart), errors.Is(err, errNoFile):
		apiErr = newError(http.StatusBadRequest, "file_missing", "В запросе нет файла: "+err.Error(),
			"Отправьте multipart/form-data с полем file")
	case errors.Is(err, domain.ErrEmptyFileName), errors.Is(err, domain.ErrInvalidFileName),
		errors.Is(err, domain.ErrFileNameTooLong):
		apiErr = newError(http.StatusBadRequest, "invalid_file_name", "Недопустимое имя файла: "+err.Error(),
			"Назовите файл без слешей и служебных символов, например dz3.zip")
	case errors.Is(err, domain.ErrArtifactNotFound):
		apiErr = newError(http.StatusNotFound, "artifact_not_found", "Файл не найден: "+err.Error(),
			"Проверьте id артефакта")
	default:
		h.log.Error("ошибка обработки запроса", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteError(w, apiErr)
}

func newError(status int, code, message, hint string) *httpx.APIError {
	apiErr := httpx.NewError(status, code, message, hint)
	apiErr.Service = service
	return apiErr
}
