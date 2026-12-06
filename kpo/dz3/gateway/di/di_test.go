package di_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dz3/gateway/di"
)

func TestBuildGatewayWithoutNeighbors(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler, err := di.Build(di.Config{
		StorageURL: "http://127.0.0.1:1", AnalysisURL: "http://127.0.0.1:1",
		StorageTimeout: time.Second, AnalysisTimeout: time.Second, MaxUploadBytes: 1 << 20,
	}, log)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	var health struct {
		Status   string            `json:"status"`
		Services map[string]string `json:"services"`
	}
	_ = json.NewDecoder(recorder.Body).Decode(&health)
	if recorder.Code != http.StatusOK || health.Status != "degraded" || health.Services["gateway"] != "ok" {
		t.Errorf("шлюз без соседей: статус %d, состояние %+v; ожидались 200 и degraded", recorder.Code, health)
	}
}
