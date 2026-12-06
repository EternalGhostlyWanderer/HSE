package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dz3/platform/system"
	"dz3/storage/internal/application"
	"dz3/storage/internal/infrastructure/disk"
	"dz3/storage/internal/infrastructure/httpapi"
	"dz3/storage/internal/infrastructure/memory"
)

type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Service string `json:"service"`
	} `json:"error"`
}

func newServer(t *testing.T, maxUpload int64, health httpapi.HealthCheck) *httptest.Server {
	t.Helper()
	blobs, err := disk.NewBlobStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	useCase := application.NewArtifactUseCase(memory.NewArtifactRepository(), blobs, system.Clock{}, system.IDGenerator{})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := httptest.NewServer(httpapi.NewHandler(useCase, maxUpload, log).Routes(health))
	t.Cleanup(server.Close)
	return server
}

func multipartBody(t *testing.T, field, fileName, content string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.WriteField("comment", "поле до файла должно пропускаться")
	part, err := writer.CreateFormFile(field, fileName)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(content))
	_ = writer.Close()
	return &buf, writer.FormDataContentType()
}

func decodeError(t *testing.T, resp *http.Response) apiError {
	t.Helper()
	var body apiError
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("тело ошибки не JSON: %v", err)
	}
	return body
}

func TestArtifactLifecycle(t *testing.T) {
	server := newServer(t, 1<<20, nil)
	body, contentType := multipartBody(t, "file", "ДЗ финал.zip", "PK-data")

	resp, err := http.Post(server.URL+"/artifacts", contentType, body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("загрузка: статус %d, ожидался 201", resp.StatusCode)
	}
	var created application.ArtifactDTO
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	if created.Name != "ДЗ финал.zip" || created.Size != 7 || created.ID == "" {
		t.Fatalf("неожиданные метаданные: %+v", created)
	}

	resp, _ = http.Get(server.URL + "/artifacts/" + created.ID)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("метаданные: статус %d, ожидался 200", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Get(server.URL + "/artifacts/" + created.ID + "/content")
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(data) != "PK-data" {
		t.Errorf("содержимое %q, ожидалось PK-data", data)
	}
	_, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	if err != nil || params["filename"] != "ДЗ финал.zip" {
		t.Errorf("имя файла в заголовке %q (%v), ожидалось «ДЗ финал.zip»", params["filename"], err)
	}
	if resp.Header.Get("X-Checksum-SHA256") != created.SHA256 {
		t.Errorf("контрольная сумма в заголовке не совпала с метаданными")
	}

	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/artifacts/"+created.ID, nil)
	resp, _ = http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("удаление: статус %d, ожидался 204", resp.StatusCode)
	}

	resp, _ = http.Get(server.URL + "/artifacts/" + created.ID)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("после удаления: статус %d, ожидался 404", resp.StatusCode)
	}
	if got := decodeError(t, resp); got.Error.Code != "artifact_not_found" || got.Error.Service != "storage" {
		t.Errorf("ошибка %+v, ожидался artifact_not_found от storage", got.Error)
	}
	resp.Body.Close()
}

func TestUploadErrors(t *testing.T) {
	server := newServer(t, 512, nil)
	noFile, noFileType := multipartBody(t, "attachment", "a.zip", "x")
	tooLarge, tooLargeType := multipartBody(t, "file", "a.zip", strings.Repeat("x", 1000))
	badName, badNameType := multipartBody(t, "file", "..", "x")
	tests := []struct {
		name        string
		body        io.Reader
		contentType string
		wantStatus  int
		wantCode    string
	}{
		{name: "не multipart", body: strings.NewReader("{}"), contentType: "application/json", wantStatus: 400, wantCode: "file_missing"},
		{name: "нет поля file", body: noFile, contentType: noFileType, wantStatus: 400, wantCode: "file_missing"},
		{name: "слишком большой", body: tooLarge, contentType: tooLargeType, wantStatus: 413, wantCode: "file_too_large"},
		{name: "плохое имя", body: badName, contentType: badNameType, wantStatus: 400, wantCode: "invalid_file_name"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := http.Post(server.URL+"/artifacts", tc.contentType, tc.body)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Errorf("статус %d, ожидался %d", resp.StatusCode, tc.wantStatus)
			}
			if got := decodeError(t, resp); got.Error.Code != tc.wantCode {
				t.Errorf("код %q, ожидался %q", got.Error.Code, tc.wantCode)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	ok := newServer(t, 1, nil)
	resp, _ := http.Get(ok.URL + "/health")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("здоровый сервис: статус %d, ожидался 200", resp.StatusCode)
	}

	broken := newServer(t, 1, func(context.Context) error { return errors.New("база недоступна") })
	resp, _ = http.Get(broken.URL + "/health")
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("сервис без базы: статус %d, ожидался 503", resp.StatusCode)
	}
}
