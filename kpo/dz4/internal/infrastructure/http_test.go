package infrastructure

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// При ошибке входных данных обработчик должен завершиться до вызова хранилища.
func TestInvalidRequests(t *testing.T) {
	mux := http.NewServeMux()
	accountRoutes(mux, nil)
	orderRoutes(mux, nil)
	for _, tc := range []struct{ method, path, user, body string }{
		{"GET", "/api/accounts/balance", "", ""},
		{"POST", "/api/accounts", "0", ""},
		{"POST", "/api/accounts/deposit", "1", `{"amount":-1}`},
		{"POST", "/api/accounts/deposit", "1", `{"amount":10} {}`},
		{"POST", "/api/orders", "1", `{"amount":10,"description":" "}`},
		{"GET", "/api/orders/bad", "1", ""},
		{"POST", "/api/orders/bad/retry-payment", "1", ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("X-User-Id", tc.user)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != 400 {
			t.Errorf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
}
