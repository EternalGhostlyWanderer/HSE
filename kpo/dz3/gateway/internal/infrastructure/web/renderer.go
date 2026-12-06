// Package web — визуализация: HTML-карточка билда, табло задания, SVG-бейдж, страница ошибки и Swagger UI.
// Шаблоны лежат в файлах и встраиваются в бинарник через embed.
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"time"

	"dz3/gateway/internal/application"
	"dz3/platform/httpx"
)

//go:embed templates
var templatesFS embed.FS

// Renderer рисует страницы по шаблонам.
type Renderer struct {
	pages *template.Template
}

// NewRenderer разбирает шаблоны; ошибка здесь — ошибка сборки, сервис без неё не стартует.
func NewRenderer() (*Renderer, error) {
	pages, err := template.New("pages").Funcs(template.FuncMap{
		"verdictIcon": verdictIcon,
		"formatTime":  formatTime,
		"formatSize":  formatSize,
		"shortSHA":    shortSHA,
	}).ParseFS(templatesFS, "templates/*")
	if err != nil {
		return nil, fmt.Errorf("шаблоны страниц: %w", err)
	}
	return &Renderer{pages: pages}, nil
}

// Card — карточка билда одной сдачи.
func (r *Renderer) Card(w io.Writer, submission application.SubmissionDTO) error {
	return r.pages.ExecuteTemplate(w, "card.html", submission)
}

// Board — табло задания: последняя попытка каждого студента.
func (r *Renderer) Board(w io.Writer, summary application.AssignmentSummaryDTO) error {
	return r.pages.ExecuteTemplate(w, "board.html", summary)
}

// Badge — SVG-бейдж «ВышBuild | passed», как у GitHub Actions.
func (r *Renderer) Badge(w io.Writer, submission application.SubmissionDTO) error {
	return r.pages.ExecuteTemplate(w, "badge.svg", submission)
}

// Error — страница ошибки для тех же сбоев, что в JSON: текст и подсказка.
func (r *Renderer) Error(w io.Writer, apiErr *httpx.APIError) error {
	return r.pages.ExecuteTemplate(w, "error.html", apiErr)
}

// Docs — Swagger UI поверх /openapi.yaml.
func (r *Renderer) Docs(w io.Writer) error {
	return r.pages.ExecuteTemplate(w, "docs.html", nil)
}

func verdictIcon(verdict string) string {
	switch verdict {
	case "passed":
		return "✔"
	case "warning":
		return "⚠"
	default:
		return "✖"
	}
}

func formatTime(t time.Time) string {
	return t.UTC().Format("02.01.2006 15:04 UTC")
}

func formatSize(size int64) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%.2f МБ", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.2f КБ", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%d Б", size)
	}
}

func shortSHA(sum string) string {
	if len(sum) > 12 {
		return sum[:12]
	}
	return sum
}
