// Package httpapi — входной HTTP-адаптер шлюза: единая точка входа для студентов и преподавателей.
package httpapi

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"dz3/gateway/internal/application"
	"dz3/gateway/internal/infrastructure/web"
	"dz3/platform/httpx"
)

const (
	service = "gateway"
	// formOverhead — запас сверх лимита файла на поля формы и заголовки multipart.
	formOverhead = 1 << 20
	// formMemory — сколько формы держать в памяти; остальное multipart сам сбрасывает во временные файлы.
	formMemory = 8 << 20
)

var errFileMissing = errors.New("в форме нет файла")

// Handler переводит HTTP в вызовы сценариев, а ошибки — в JSON или HTML-страницу.
type Handler struct {
	submissions    application.SubmissionService
	reports        application.ReportService
	health         application.HealthService
	pages          *web.Renderer
	openAPI        []byte
	maxUploadBytes int64
	log            *slog.Logger
}

// NewHandler создаёт адаптер.
func NewHandler(submissions application.SubmissionService, reports application.ReportService,
	health application.HealthService, pages *web.Renderer, openAPI []byte, maxUploadBytes int64, log *slog.Logger) *Handler {
	return &Handler{submissions: submissions, reports: reports, health: health, pages: pages,
		openAPI: openAPI, maxUploadBytes: maxUploadBytes, log: log}
}

// Routes возвращает маршруты шлюза, обёрнутые в стандартные декораторы.
func (h *Handler) Routes() http.Handler {
	router := httpx.NewRouter(service)
	router.Handle("GET /", h.index)
	router.Handle("POST /submissions", h.submit)
	router.Handle("GET /submissions/{id}", h.getSubmission)
	router.Handle("GET /submissions/{id}/file", h.downloadFile)
	router.Handle("GET /submissions/{id}/card", h.card)
	router.Handle("GET /submissions/{id}/badge.svg", h.badge)
	router.Handle("GET /assignments/{id}/reports", h.assignmentReports)
	router.Handle("GET /assignments/{id}/board", h.board)
	router.Handle("GET /health", h.healthCheck)
	router.Handle("GET /docs", h.docs)
	router.Handle("GET /openapi.yaml", h.openAPISpec)
	return httpx.Standard(router, h.log)
}

// submissionView — сдача плюс ссылки на её представления: клиенту не нужно собирать URL самому.
type submissionView struct {
	application.SubmissionDTO
	Links linksView `json:"links"`
}

type linksView struct {
	Self  string `json:"self"`
	Card  string `json:"card"`
	Badge string `json:"badge"`
	File  string `json:"file"`
	Board string `json:"board"`
}

func newSubmissionView(s application.SubmissionDTO) submissionView {
	base := "/submissions/" + s.ID
	return submissionView{SubmissionDTO: s, Links: linksView{
		Self:  base,
		Card:  base + "/card",
		Badge: base + "/badge.svg",
		File:  base + "/file",
		Board: "/assignments/" + s.AssignmentID + "/board",
	}}
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/docs", http.StatusFound)
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes+formOverhead)
	if err := r.ParseMultipartForm(formMemory); err != nil {
		h.fail(w, r, err)
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	file, header, err := r.FormFile("file")
	if err != nil {
		h.fail(w, r, errFileMissing)
		return
	}
	defer file.Close()
	submission, err := h.submissions.Submit(r.Context(), application.SubmitForm{
		StudentID:    r.FormValue("student_id"),
		AssignmentID: r.FormValue("assignment_id"),
		FileName:     header.Filename,
		Content:      file,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/submissions/"+submission.ID)
	httpx.WriteJSON(w, http.StatusCreated, newSubmissionView(submission))
}

func (h *Handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	submission, err := h.submissions.Get(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newSubmissionView(submission))
}

func (h *Handler) downloadFile(w http.ResponseWriter, r *http.Request) {
	file, err := h.submissions.DownloadFile(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	defer file.Content.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	if file.Size >= 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))
	}
	if _, err := io.Copy(w, file.Content); err != nil {
		h.log.Warn("файл отдан не полностью", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
	}
}

func (h *Handler) assignmentReports(w http.ResponseWriter, r *http.Request) {
	summary, err := h.reports.GetAssignmentReports(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

func (h *Handler) card(w http.ResponseWriter, r *http.Request) {
	submission, err := h.submissions.Get(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.failPage(w, r, err)
		return
	}
	h.render(w, r, "text/html; charset=utf-8", func(out io.Writer) error { return h.pages.Card(out, submission) })
}

func (h *Handler) badge(w http.ResponseWriter, r *http.Request) {
	submission, err := h.submissions.Get(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	h.render(w, r, "image/svg+xml; charset=utf-8", func(out io.Writer) error { return h.pages.Badge(out, submission) })
}

func (h *Handler) board(w http.ResponseWriter, r *http.Request) {
	summary, err := h.reports.GetAssignmentReports(r.Context(), httpx.Param(r, "id"))
	if err != nil {
		h.failPage(w, r, err)
		return
	}
	h.render(w, r, "text/html; charset=utf-8", func(out io.Writer) error { return h.pages.Board(out, summary) })
}

func (h *Handler) healthCheck(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, h.health.Check(r.Context()))
}

func (h *Handler) docs(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "text/html; charset=utf-8", h.pages.Docs)
}

func (h *Handler) openAPISpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(h.openAPI)
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, contentType string, draw func(io.Writer) error) {
	w.Header().Set("Content-Type", contentType)
	if err := draw(w); err != nil {
		h.log.Error("ошибка шаблона", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
	}
}

// fail пишет ошибку в JSON.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	httpx.WriteError(w, h.toAPIError(r, err))
}

// failPage показывает ту же ошибку человеку в браузере.
func (h *Handler) failPage(w http.ResponseWriter, r *http.Request, err error) {
	apiErr := h.toAPIError(r, err)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(apiErr.Status)
	if renderErr := h.pages.Error(w, apiErr); renderErr != nil {
		h.log.Error("ошибка шаблона", "error", renderErr, "request_id", httpx.RequestIDFrom(r.Context()))
	}
}

// toAPIError переводит ошибку в единый формат. Ошибки соседей уже в нём и проходят как есть:
// клиент видит и текст, и какой сервис не справился.
func (h *Handler) toAPIError(r *http.Request, err error) *httpx.APIError {
	var apiErr *httpx.APIError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &apiErr):
		return apiErr
	case errors.As(err, &tooLarge):
		return newError(http.StatusRequestEntityTooLarge, "file_too_large",
			fmt.Sprintf("Файл больше %d МБ", h.maxUploadBytes>>20),
			"Уберите из архива сборочные папки (bin/, obj/, node_modules/) и отправьте снова")
	case errors.Is(err, application.ErrMissingField):
		return newError(http.StatusBadRequest, "missing_field", "Не заполнено поле формы: "+err.Error(),
			"Отправьте multipart/form-data с полями student_id, assignment_id и file")
	case errors.Is(err, errFileMissing), errors.Is(err, http.ErrNotMultipart), errors.Is(err, http.ErrMissingBoundary):
		return newError(http.StatusBadRequest, "file_missing", "В запросе нет файла с работой",
			"Отправьте multipart/form-data с полями student_id, assignment_id и file")
	default:
		h.log.Error("ошибка обработки запроса", "error", err, "request_id", httpx.RequestIDFrom(r.Context()))
		return newError(http.StatusInternalServerError, "internal", "Внутренняя ошибка шлюза",
			"Повторите попытку; если ошибка не проходит, подробности есть в логах gateway")
	}
}

func newError(status int, code, message, hint string) *httpx.APIError {
	apiErr := httpx.NewError(status, code, message, hint)
	apiErr.Service = service
	return apiErr
}
