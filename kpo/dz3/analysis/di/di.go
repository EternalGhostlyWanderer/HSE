// Package di — composition root сервиса проверки: единственное место, где известны конкретные типы.
// Пакет лежит вне internal, чтобы сквозной тест мог поднять сервис в одном процессе с остальными.
package di

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"dz3/analysis/internal/application"
	"dz3/analysis/internal/domain"
	"dz3/analysis/internal/infrastructure/archive"
	"dz3/analysis/internal/infrastructure/httpapi"
	"dz3/analysis/internal/infrastructure/memory"
	pgrepo "dz3/analysis/internal/infrastructure/postgres"
	"dz3/analysis/internal/infrastructure/storageclient"
	"dz3/platform/container"
	"dz3/platform/postgres"
	"dz3/platform/system"
)

// Config — настройки, которые main берёт из флагов и переменных окружения.
type Config struct {
	DB               string // memory или postgres
	DatabaseURL      string
	StorageURL       string
	StorageTimeout   time.Duration
	MaxArtifactBytes int64
}

// App — собранный сервис: обработчик HTTP и ресурсы, которые нужно закрыть.
type App struct {
	Handler http.Handler
	closers []func() error
}

// Close освобождает ресурсы (подключение к базе).
func (a *App) Close() error {
	var errs []error
	for _, closeFn := range a.closers {
		errs = append(errs, closeFn())
	}
	return errors.Join(errs...)
}

// Build собирает граф зависимостей сервиса.
func Build(ctx context.Context, cfg Config, log *slog.Logger) (*App, error) {
	app := &App{}
	c := container.New()

	switch cfg.DB {
	case "memory":
		container.Provide(c, func(*container.Container) (domain.SubmissionRepository, error) {
			return memory.NewSubmissionRepository(), nil
		})
		container.Provide(c, func(*container.Container) (httpapi.HealthCheck, error) {
			return nil, nil
		})
	case "postgres":
		container.Provide(c, func(*container.Container) (*sql.DB, error) {
			db, err := postgres.Open(ctx, cfg.DatabaseURL, 15)
			if err != nil {
				return nil, err
			}
			app.closers = append(app.closers, db.Close)
			return db, postgres.Migrate(ctx, db, pgrepo.Schema)
		})
		container.Provide(c, func(c *container.Container) (domain.SubmissionRepository, error) {
			return pgrepo.NewSubmissionRepository(container.MustResolve[*sql.DB](c)), nil
		})
		container.Provide(c, func(c *container.Container) (httpapi.HealthCheck, error) {
			return container.MustResolve[*sql.DB](c).PingContext, nil
		})
	default:
		return nil, fmt.Errorf("неизвестное хранилище %q: ожидается memory или postgres", cfg.DB)
	}

	container.Provide(c, func(*container.Container) (domain.Clock, error) {
		return system.Clock{}, nil
	})
	container.Provide(c, func(*container.Container) (domain.IDGenerator, error) {
		return system.IDGenerator{}, nil
	})
	container.Provide(c, func(c *container.Container) (*domain.SubmissionFactory, error) {
		return domain.NewSubmissionFactory(
			container.MustResolve[domain.SubmissionRepository](c),
			container.MustResolve[domain.Clock](c),
			container.MustResolve[domain.IDGenerator](c),
		), nil
	})
	container.Provide(c, func(*container.Container) (*domain.BuildChecker, error) {
		return domain.NewDefaultBuildChecker(), nil
	})
	container.Provide(c, func(*container.Container) (application.ArtifactSource, error) {
		return storageclient.NewClient(cfg.StorageURL, cfg.StorageTimeout, cfg.MaxArtifactBytes), nil
	})
	container.Provide(c, func(*container.Container) (application.Unpacker, error) {
		return archive.NewUnpacker(archive.DefaultLimits()), nil
	})
	container.Provide(c, func(c *container.Container) (application.SubmissionService, error) {
		return application.NewSubmissionUseCase(
			container.MustResolve[domain.SubmissionRepository](c),
			container.MustResolve[*domain.SubmissionFactory](c),
			container.MustResolve[*domain.BuildChecker](c),
			container.MustResolve[application.ArtifactSource](c),
			container.MustResolve[application.Unpacker](c),
		), nil
	})
	container.Provide(c, func(c *container.Container) (application.ReportService, error) {
		return application.NewReportUseCase(container.MustResolve[domain.SubmissionRepository](c)), nil
	})
	container.Provide(c, func(c *container.Container) (http.Handler, error) {
		handler := httpapi.NewHandler(
			container.MustResolve[application.SubmissionService](c),
			container.MustResolve[application.ReportService](c),
			log,
		)
		return handler.Routes(container.MustResolve[httpapi.HealthCheck](c)), nil
	})

	handler, err := container.Resolve[http.Handler](c)
	if err != nil {
		_ = app.Close()
		return nil, err
	}
	app.Handler = handler
	return app, nil
}
