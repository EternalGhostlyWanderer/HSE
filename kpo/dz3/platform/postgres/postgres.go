// Package postgres — подключение к PostgreSQL; единственное место в проекте, где импортируется драйвер.
package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// Драйвер регистрируется под именем «postgres» и дальше используется через database/sql.
	_ "github.com/lib/pq"
)

// Open подключается к базе и ждёт её готовности: контейнер PostgreSQL может стартовать дольше сервиса.
func Open(ctx context.Context, dsn string, attempts int) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("открытие базы: %w", err)
	}
	for i := 1; ; i++ {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err = db.PingContext(pingCtx)
		cancel()
		if err == nil {
			return db, nil
		}
		if i >= attempts {
			break
		}
		select {
		case <-ctx.Done():
			_ = db.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	_ = db.Close()
	return nil, fmt.Errorf("база недоступна после %d попыток: %w", attempts, err)
}

// Migrate выполняет схему сервиса. Схема — CREATE … IF NOT EXISTS, поэтому повторный запуск безопасен,
// а каждый сервис сам владеет своими таблицами.
func Migrate(ctx context.Context, db *sql.DB, schema string) error {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("применение схемы: %w", err)
	}
	return nil
}
