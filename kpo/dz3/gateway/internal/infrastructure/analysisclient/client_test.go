package analysisclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dz3/gateway/internal/application"
	"dz3/gateway/internal/infrastructure/analysisclient"
	"dz3/platform/httpx"
)

func TestAnalysisClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/submissions":
			var req application.SubmitRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			httpx.WriteJSON(w, 201, application.SubmissionDTO{ID: "sub_1", StudentID: req.StudentID})
		case r.URL.Path == "/submissions/sub_1":
			httpx.WriteJSON(w, 200, application.SubmissionDTO{ID: "sub_1"})
		case r.URL.Path == "/assignments/dz-3/reports":
			httpx.WriteJSON(w, 200, application.AssignmentSummaryDTO{AssignmentID: "dz-3", Total: 2})
		case r.URL.Path == "/health":
			w.WriteHeader(200)
		default:
			httpx.WriteError(w, httpx.NewError(404, "submission_not_found", "нет сдачи", ""))
		}
	}))
	defer server.Close()
	client := analysisclient.NewClient(server.URL, time.Second)
	ctx := context.Background()

	submission, err := client.Submit(ctx, application.SubmitRequest{StudentID: "aaivanova", ArtifactID: "art_1"})
	if err != nil || submission.ID != "sub_1" || submission.StudentID != "aaivanova" {
		t.Errorf("Submit вернул %+v, %v", submission, err)
	}
	if got, err := client.GetSubmission(ctx, "sub_1"); err != nil || got.ID != "sub_1" {
		t.Errorf("GetSubmission вернул %+v, %v", got, err)
	}
	if summary, err := client.GetAssignmentReports(ctx, "dz-3"); err != nil || summary.Total != 2 {
		t.Errorf("GetAssignmentReports вернул %+v, %v", summary, err)
	}
	if err := client.Ping(ctx); err != nil {
		t.Errorf("Ping: %v", err)
	}
	_, err = client.GetSubmission(ctx, "sub_404")
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Service != "analysis" {
		t.Errorf("ошибка %v, ожидалась 404 от analysis", err)
	}
}
