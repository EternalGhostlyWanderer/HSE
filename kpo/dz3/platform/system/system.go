// Package system — адаптеры к «системе»: часы, генератор id, переменные окружения.
// Порты Clock и IDGenerator объявлены в каждом сервисе свои; эти типы подходят ко всем,
// потому что в Go интерфейс реализуется неявно (как концепт в C++20, а не наследование).
package system

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"time"
)

// Clock — системные часы в UTC. Время обрезается до микросекунд, как его хранит PostgreSQL,
// иначе сдача до и после сохранения отличалась бы наносекундами.
type Clock struct{}

// Now возвращает текущее время.
func (Clock) Now() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}

// IDGenerator выдаёт случайные id с префиксом (art_…, sub_…): по префиксу сразу видно, чей это id.
type IDGenerator struct{}

// NewID возвращает новый id вида «prefix_16 hex-символов».
func (IDGenerator) NewID(prefix string) string {
	buf := make([]byte, 8)
	// Ошибка возможна только при сломанном источнике случайности ОС.
	_, _ = rand.Read(buf)
	return prefix + "_" + hex.EncodeToString(buf)
}

// Getenv возвращает переменную окружения или значение по умолчанию: флаги берут умолчания
// из окружения, поэтому docker compose настраивает сервисы без аргументов командной строки.
func Getenv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

// GetenvInt — Getenv для целых чисел; нечисловое значение заменяется умолчанием.
func GetenvInt(key string, fallback int) int {
	value, err := strconv.Atoi(Getenv(key, ""))
	if err != nil {
		return fallback
	}
	return value
}

// GetenvDuration — Getenv для длительностей вида «10s»; ошибочное значение заменяется умолчанием.
func GetenvDuration(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(Getenv(key, ""))
	if err != nil {
		return fallback
	}
	return value
}
