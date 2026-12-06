// Package e2e_test — сквозной тест: storage, analysis и gateway поднимаются в одном процессе
// на настоящих HTTP-серверах и общаются так же, как в docker compose. Хранилище — в памяти.
package e2e_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	analysis "dz3/analysis/di"
	gateway "dz3/gateway/di"
	storage "dz3/storage/di"
)

var discardLog = slog.New(slog.NewTextHandler(io.Discard, nil))

type system struct {
	storage  *httptest.Server
	analysis *httptest.Server
	gateway  *httptest.Server
	dataDir  string
}

func startSystem(t *testing.T) *system {
	t.Helper()
	ctx := context.Background()
	dataDir := t.TempDir()
	storageApp, err := storage.Build(ctx, storage.Config{DB: "memory", DataDir: dataDir, MaxUploadBytes: 1 << 20}, discardLog)
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	storageServer := httptest.NewServer(storageApp.Handler)

	analysisApp, err := analysis.Build(ctx, analysis.Config{
		DB: "memory", StorageURL: storageServer.URL, StorageTimeout: 5 * time.Second, MaxArtifactBytes: 1 << 20,
	}, discardLog)
	if err != nil {
		t.Fatalf("analysis: %v", err)
	}
	analysisServer := httptest.NewServer(analysisApp.Handler)

	gatewayHandler, err := gateway.Build(gateway.Config{
		StorageURL: storageServer.URL, AnalysisURL: analysisServer.URL,
		StorageTimeout: 5 * time.Second, AnalysisTimeout: 5 * time.Second, MaxUploadBytes: 1 << 20,
	}, discardLog)
	if err != nil {
		t.Fatalf("gateway: %v", err)
	}
	gatewayServer := httptest.NewServer(gatewayHandler)

	t.Cleanup(func() {
		gatewayServer.Close()
		analysisServer.Close()
		storageServer.Close()
		_ = analysisApp.Close()
		_ = storageApp.Close()
	})
	return &system{storage: storageServer, analysis: analysisServer, gateway: gatewayServer, dataDir: dataDir}
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, content := range files {
		w, _ := writer.Create(name)
		_, _ = w.Write([]byte(content))
	}
	_ = writer.Close()
	return buf.Bytes()
}

type submissionResponse struct {
	ID      string `json:"id"`
	Attempt int    `json:"attempt"`
	Report  struct {
		Success  bool   `json:"success"`
		Language string `json:"language"`
	} `json:"report"`
	Error struct {
		Code    string `json:"code"`
		Service string `json:"service"`
	} `json:"error"`
}

func (s *system) submit(t *testing.T, student, fileName string, content []byte) (int, submissionResponse) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.WriteField("student_id", student)
	_ = writer.WriteField("assignment_id", "dz-3")
	part, _ := writer.CreateFormFile("file", fileName)
	_, _ = part.Write(content)
	_ = writer.Close()
	resp, err := http.Post(s.gateway.URL+"/submissions", writer.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body submissionResponse
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

func (s *system) storedFiles(t *testing.T) int {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(s.dataDir, "*.bin"))
	if err != nil {
		t.Fatal(err)
	}
	return len(matches)
}

func TestEndToEnd(t *testing.T) {
	sys := startSystem(t)
	goProject := zipOf(t, map[string]string{
		"dz3/go.mod":    "module dz3\n\ngo 1.21\n",
		"dz3/main.go":   "package main\n\nfunc main() {}\n",
		"dz3/README.md": "# ДЗ 3",
	})

	steps := []struct {
		name        string
		student     string
		file        string
		content     []byte
		wantStatus  int
		wantSuccess bool
		wantAttempt int
	}{
		{name: "собираемый Go-проект", student: "aaivanova", file: "dz3.zip", content: goProject, wantStatus: 201, wantSuccess: true, wantAttempt: 1},
		{name: "пустой файл", student: "bbpetrov", file: "empty.txt", content: nil, wantStatus: 201, wantSuccess: false, wantAttempt: 1},
		{name: "архив из одного README", student: "bbpetrov@edu.hse.ru", file: "dz.zip", content: zipOf(t, map[string]string{"README.md": "сделаю потом"}), wantStatus: 201, wantSuccess: false, wantAttempt: 2},
		{name: "битый zip", student: "vvsidorov", file: "ДЗ_финал_финал2_точнофинал.zip", content: []byte("PK\x03\x04обрыв"), wantStatus: 201, wantSuccess: false, wantAttempt: 1},
		{name: "вторая попытка", student: "AAIvanova@edu.hse.ru", file: "dz3.zip", content: goProject, wantStatus: 201, wantSuccess: true, wantAttempt: 2},
	}
	var lastID string
	for _, step := range steps {
		status, body := sys.submit(t, step.student, step.file, step.content)
		if status != step.wantStatus || body.Report.Success != step.wantSuccess || body.Attempt != step.wantAttempt {
			t.Fatalf("%s: статус %d, успех %v, попытка %d; ожидались %d, %v, %d", step.name,
				status, body.Report.Success, body.Attempt, step.wantStatus, step.wantSuccess, step.wantAttempt)
		}
		lastID = body.ID
	}
	if n := sys.storedFiles(t); n != 5 {
		t.Errorf("в хранилище %d файлов, ожидалось 5", n)
	}

	// Неверный логин: analysis отказывает, шлюз удаляет уже сохранённый файл.
	status, body := sys.submit(t, "Анна Иванова", "dz3.zip", goProject)
	if status != 400 || body.Error.Code != "invalid_student_id" || body.Error.Service != "analysis" {
		t.Errorf("неверный логин: статус %d, ошибка %+v", status, body.Error)
	}
	if n := sys.storedFiles(t); n != 5 {
		t.Errorf("после отказа в хранилище %d файлов, ожидалось 5 — компенсация не сработала", n)
	}

	resp, err := http.Get(sys.gateway.URL + "/assignments/dz-3/reports")
	if err != nil {
		t.Fatal(err)
	}
	var summary struct {
		Total          int `json:"total"`
		Passed         int `json:"passed"`
		StudentsPassed int `json:"students_passed"`
		Students       []struct {
			StudentID string `json:"student_id"`
			Attempts  int    `json:"attempts"`
		} `json:"students"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&summary)
	resp.Body.Close()
	if summary.Total != 5 || summary.Passed != 2 || summary.StudentsPassed != 1 || len(summary.Students) != 3 {
		t.Errorf("сводка %+v: ожидалось 5 сдач, 2 зелёных, 1 студент с зачтённой сдачей из 3", summary)
	}

	resp, _ = http.Get(sys.gateway.URL + "/submissions/" + lastID + "/file")
	downloaded, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !bytes.Equal(downloaded, goProject) {
		t.Error("скачанный через шлюз файл не совпал с отправленным")
	}
	resp, _ = http.Get(sys.gateway.URL + "/submissions/" + lastID + "/card")
	card, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(card), "Собирается") {
		t.Error("на карточке зелёного билда нет «Собирается»")
	}
}

func TestAnalysisDown(t *testing.T) {
	sys := startSystem(t)
	sys.analysis.Close()

	status, body := sys.submit(t, "aaivanova", "main.py", []byte("print(1)"))
	if status != 503 || body.Error.Code != "analysis_unavailable" || body.Error.Service != "analysis" {
		t.Errorf("статус %d, ошибка %+v; ожидалось 503 analysis_unavailable", status, body.Error)
	}
	if n := sys.storedFiles(t); n != 0 {
		t.Errorf("в хранилище остался %d файл несостоявшейся сдачи, ожидалось 0", n)
	}

	resp, _ := http.Get(sys.gateway.URL + "/health")
	var health struct {
		Status   string            `json:"status"`
		Services map[string]string `json:"services"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health.Status != "degraded" || health.Services["storage"] != "ok" || health.Services["analysis"] == "ok" {
		t.Errorf("состояние %+v: ожидалось degraded, storage ok, analysis недоступен", health)
	}
}

func TestStorageDown(t *testing.T) {
	sys := startSystem(t)
	sys.storage.Close()

	status, body := sys.submit(t, "aaivanova", "main.py", []byte("print(1)"))
	if status != 503 || body.Error.Code != "storage_unavailable" || body.Error.Service != "storage" {
		t.Errorf("статус %d, ошибка %+v; ожидалось 503 storage_unavailable", status, body.Error)
	}
	resp, _ := http.Get(sys.gateway.URL + "/assignments/dz-3/reports")
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("сводка не зависит от storage, но вернула %d", resp.StatusCode)
	}
}
