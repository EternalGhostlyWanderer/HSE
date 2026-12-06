// Package di — composition root сервиса хранения: единственное место, где известны конкретные типы.
// Пакет лежит вне internal, чтобы сквозной тест мог поднять сервис в одном процессе с остальными.
package di

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"dz3/platform/container"
	"dz3/platform/postgres"
	"dz3/platform/system"
	"dz3/storage/internal/application"
	"dz3/storage/internal/domain"
	"dz3/storage/internal/infrastructure/disk"
	"dz3/storage/internal/infrastructure/httpapi"
	"dz3/storage/internal/infrastructure/memory"
	pgrepo "dz3/storage/internal/infrastructure/postgres"
)

// Config — настройки, которые main берёт из флагов и переменных окружения.
type Config struct {
	DB             string // memory или postgres
	DatabaseURL    string
	DataDir        string
	MaxUploadBytes int64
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
		container.Provide(c, func(*container.Container) (domain.ArtifactRepository, error) {
			return memory.NewArtifactRepository(), nil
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
		container.Provide(c, func(c *container.Container) (domain.ArtifactRepository, error) {
			return pgrepo.NewArtifactRepository(container.MustResolve[*sql.DB](c)), nil
		})
		container.Provide(c, func(c *container.Container) (httpapi.HealthCheck, error) {
			return container.MustResolve[*sql.DB](c).PingContext, nil
		})
	default:
		return nil, fmt.Errorf("неизвестное хранилище %q: ожидается memory или postgres", cfg.DB)
	}

	container.Provide(c, func(*container.Container) (domain.BlobStore, error) {
		return disk.NewBlobStore(cfg.DataDir)
	})
	container.Provide(c, func(*container.Container) (application.Clock, error) {
		return system.Clock{}, nil
	})
	container.Provide(c, func(*container.Container) (application.IDGenerator, error) {
		return system.IDGenerator{}, nil
	})
	container.Provide(c, func(c *container.Container) (application.ArtifactService, error) {
		return application.NewArtifactUseCase(
			container.MustResolve[domain.ArtifactRepository](c),
			container.MustResolve[domain.BlobStore](c),
			container.MustResolve[application.Clock](c),
			container.MustResolve[application.IDGenerator](c),
		), nil
	})
	container.Provide(c, func(c *container.Container) (http.Handler, error) {
		handler := httpapi.NewHandler(container.MustResolve[application.ArtifactService](c), cfg.MaxUploadBytes, log)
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
