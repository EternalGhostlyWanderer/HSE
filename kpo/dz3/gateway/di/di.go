// Package di — composition root шлюза: единственное место, где известны конкретные типы.
// Пакет лежит вне internal, чтобы сквозной тест мог поднять шлюз в одном процессе с сервисами.
package di

import (
	"log/slog"
	"net/http"
	"time"

	"dz3/api"
	"dz3/gateway/internal/application"
	"dz3/gateway/internal/infrastructure/analysisclient"
	"dz3/gateway/internal/infrastructure/httpapi"
	"dz3/gateway/internal/infrastructure/storageclient"
	"dz3/gateway/internal/infrastructure/web"
	"dz3/platform/container"
)

// Config — настройки, которые main берёт из флагов и переменных окружения.
type Config struct {
	StorageURL      string
	AnalysisURL     string
	StorageTimeout  time.Duration
	AnalysisTimeout time.Duration
	MaxUploadBytes  int64
}

// Build собирает граф зависимостей шлюза. Своих ресурсов у шлюза нет, закрывать нечего.
func Build(cfg Config, log *slog.Logger) (http.Handler, error) {
	c := container.New()
	container.Provide(c, func(*container.Container) (application.ArtifactStorage, error) {
		return storageclient.NewClient(cfg.StorageURL, cfg.StorageTimeout), nil
	})
	container.Provide(c, func(*container.Container) (application.BuildService, error) {
		return analysisclient.NewClient(cfg.AnalysisURL, cfg.AnalysisTimeout), nil
	})
	container.Provide(c, func(c *container.Container) (application.SubmissionService, error) {
		return application.NewSubmissionUseCase(
			container.MustResolve[application.ArtifactStorage](c),
			container.MustResolve[application.BuildService](c),
			log,
		), nil
	})
	container.Provide(c, func(c *container.Container) (application.ReportService, error) {
		return application.NewReportUseCase(container.MustResolve[application.BuildService](c)), nil
	})
	container.Provide(c, func(c *container.Container) (application.HealthService, error) {
		return application.NewHealthUseCase(
			container.MustResolve[application.ArtifactStorage](c),
			container.MustResolve[application.BuildService](c),
			2*time.Second,
		), nil
	})
	container.Provide(c, func(*container.Container) (*web.Renderer, error) {
		return web.NewRenderer()
	})
	container.Provide(c, func(c *container.Container) (http.Handler, error) {
		handler := httpapi.NewHandler(
			container.MustResolve[application.SubmissionService](c),
			container.MustResolve[application.ReportService](c),
			container.MustResolve[application.HealthService](c),
			container.MustResolve[*web.Renderer](c),
			api.OpenAPI,
			cfg.MaxUploadBytes,
			log,
		)
		return handler.Routes(), nil
	})
	return container.Resolve[http.Handler](c)
}
