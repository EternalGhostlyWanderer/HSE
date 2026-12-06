// Package httpapi — входной HTTP-адаптер сервиса проверки.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"dz3/analysis/internal/application"
	"dz3/analysis/internal/domain"
	"dz3/platform/httpx"
)

const service = "analysis"

// HealthCheck — проверка зависимостей для GET /health; nil — проверять нечего.
type HealthCheck func(ctx context.Context) error

// Handler переводит HTTP-запросы в вызовы сценариев и ошибки — в единый формат.
type Handler struct {
	submissions application.SubmissionService
	reports     application.ReportService
	log         *slog.Logger
}

// NewHandler создаёт адаптер.
func NewHandler(submissions application.SubmissionService, reports application.ReportService, log *slog.Logger) *Handler {
	return &Handler{submissions: submissions, reports: reports, log: log}
}

// Routes возвращает маршруты сервиса, обёрнутые в стандартные декораторы.
func (h *Handler) Routes(health HealthCheck) http.Handler {
	router := httpx.NewRouter(service)
	router.Handle("POST /submissions", h.submit)
	router.Handle("GET /submissions/{id}", h.getSubmission)
	router.Handle("GET /assignments/{id}/reports", h.summarize)
	router.Handle("GET /health", httpx.Health(service, health))
	return httpx.Standard(router, h.log)
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	var cmd application.SubmitCommand
	if err := httpx.DecodeJSON(r, &cmd); err != nil {
		h.fail(w, r, err)
		return
	}
	submission, err := h.submissions.Submit(r.Context(), cmd)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/submissions/"+submission.ID)
	httpx.WriteJSON(w, http.StatusCreated, submission)
}

func (h *Handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	submission, err := h.submissions.Get(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, submission)
}

func (h *Handler) summarize(w http.ResponseWriter, r *http.Request) {
	summary, err := h.reports.SummarizeAssignment(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

// fail переводит ошибку в ответ. Ошибки соседнего сервиса (хранилище недоступно) уже в едином
// формате — они уходят как есть, с service=storage, чтобы клиент видел, кто именно упал.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *httpx.APIError
	switch {
	case errors.As(err, &apiErr):
	case errors.Is(err, domain.ErrInvalidStudentID):
		apiErr = newError(http.StatusBadRequest, "invalid_student_id", err.Error(),
			"Укажите логин ВШЭ (aaivanova — инициалы имени и отчества и фамилия латиницей) или почту aaivanova@edu.hse.ru")
	case errors.Is(err, domain.ErrInvalidAssignmentID):
		apiErr = newError(http.StatusBadRequest, "invalid_assignment_id", err.Error(),
			"Код задания — латиница, цифры, «-», «_», «.», до 32 символов, например dz-3")
	case errors.Is(err, domain.ErrInvalidArtifactRef):
		apiErr = newError(http.StatusBadRequest, "invalid_artifact", err.Error(),
			"Передайте artifact_id файла, сохранённого в хранилище")
	case errors.Is(err, domain.ErrSubmissionNotFound):
		apiErr = newError(http.StatusNotFound, "submission_not_found", err.Error(), "Проверьте id сдачи")
	case errors.Is(err, domain.ErrAttemptTaken):
		apiErr = newError(http.StatusConflict, "attempt_conflict",
			"Эта работа уже сдаётся в соседнем запросе: "+err.Error(), "Повторите отправку через пару секунд")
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
