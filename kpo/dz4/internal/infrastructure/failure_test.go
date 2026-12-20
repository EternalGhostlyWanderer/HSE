package infrastructure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	a "dz4/internal/application"
	d "dz4/internal/domain"
	"github.com/google/uuid"
)

func checkHTTP(t *testing.T, m *http.ServeMux, method, path, body string, want int) []byte {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-User-Id", "42")
	w := httptest.NewRecorder()
	m.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: %d %s, ожидался %d", method, path, w.Code, w.Body.String(), want)
	}
	if want >= 500 {
		var problem struct{ Error string }
		if json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Error == "" || strings.Contains(problem.Error, "pq:") {
			t.Fatalf("некорректный ответ: %s", w.Body.String())
		}
	}
	return w.Body.Bytes()
}

func execTestSQL(t *testing.T, s *Store, q string) {
	t.Helper()
	if _, err := s.db.Exec(q); err != nil {
		t.Fatal(err)
	}
}

func TestOrderFailure(t *testing.T) {
	s := testStore(t, "orders")
	m := http.NewServeMux()
	orderRoutes(m, s)
	const body = `{"amount":7,"description":"Book"}`

	// Сбой второй записи обязан откатить первую.
	execTestSQL(t, s, "ALTER TABLE outbox ADD CONSTRAINT block_event CHECK(false)")
	checkHTTP(t, m, "POST", "/api/orders", body, 500)
	if got := checkHTTP(t, m, "GET", "/api/orders", "", 200); strings.TrimSpace(string(got)) != "[]" {
		t.Fatal(string(got))
	}
	execTestSQL(t, s, "ALTER TABLE outbox DROP CONSTRAINT block_event")

	var v a.OrderView
	if err := json.Unmarshal(checkHTTP(t, m, "POST", "/api/orders", body, 201), &v); err != nil {
		t.Fatal(err)
	}
	path := "/api/orders/" + string(v.ID)
	checkHTTP(t, m, "GET", path, "", 200)
	checkHTTP(t, m, "GET", "/api/orders/"+uuid.NewString(), "", 404)
	execTestSQL(t, s, "UPDATE outbox SET created_at=now()-interval '2 minutes'")
	checkHTTP(t, m, "GET", path, "", 503)
	var attempt string
	if err := s.db.QueryRow("SELECT current_attempt FROM orders").Scan(&attempt); err != nil {
		t.Fatal(err)
	}
	if err := s.apply(context.Background(), a.Event{Order: v.ID, Attempt: attempt, Result: d.Cancelled, Reason: "INSUFFICIENT_FUNDS"}); err != nil {
		t.Fatal(err)
	}
	checkHTTP(t, m, "GET", path, "", 200)
	checkHTTP(t, m, "POST", path+"/retry-payment", "", 202)
	if _, err := s.db.Exec("DELETE FROM outbox WHERE message_id IN (SELECT current_attempt FROM orders)"); err == nil {
		t.Fatal("удалилась актуальная попытка")
	}
	// Имитируем повреждённую базу только внутри временной схемы.
	execTestSQL(t, s, "ALTER TABLE orders DROP CONSTRAINT order_attempt_fk; DELETE FROM outbox WHERE message_id IN (SELECT current_attempt FROM orders)")
	checkHTTP(t, m, "GET", path, "", 500)
	checkHTTP(t, m, "GET", "/api/orders", "", 500)
}

func TestPaymentRollback(t *testing.T) {
	s := testStore(t, "payments")
	ctx := context.Background()
	m := http.NewServeMux()
	accountRoutes(m, s)
	checkHTTP(t, m, "POST", "/api/accounts", "", 201)
	execTestSQL(t, s, "ALTER TABLE operations ADD CONSTRAINT block_op CHECK(false)")
	checkHTTP(t, m, "POST", "/api/accounts/deposit", `{"amount":10}`, 500)
	balance := func(want d.Rubles) {
		t.Helper()
		if got, err := s.Balance(ctx, 42); err != nil || got != want {
			t.Fatalf("баланс %s, ожидался %s: %v", got, want, err)
		}
	}
	balance("0.00")
	execTestSQL(t, s, "ALTER TABLE operations DROP CONSTRAINT block_op")
	checkHTTP(t, m, "POST", "/api/accounts/deposit", `{"amount":10}`, 200)
	id := uuid.NewString()
	v := a.Event{ID: id, Attempt: id, Order: d.OrderID(uuid.NewString()), User: 42, Amount: "3.00"}

	if err := s.receive(ctx, v, 0); err != nil {
		t.Fatal(err)
	}
	execTestSQL(t, s, "ALTER TABLE outbox ADD CONSTRAINT block_event CHECK(false)")
	if err := s.process(ctx); err == nil {
		t.Fatal("не обнаружен сбой записи результата")
	}
	balance("10.00")
	execTestSQL(t, s, "ALTER TABLE outbox DROP CONSTRAINT block_event")
	if err := s.process(ctx); err != nil {
		t.Fatal(err)
	}
	balance("7.00")
	// Другой message_id и другая попытка по уже оплаченному заказу.
	v.ID = uuid.NewString()
	v.Attempt = v.ID

	if err := s.receive(ctx, v, 1); err != nil {
		t.Fatal(err)
	}
	if err := s.process(ctx); err != nil {
		t.Fatal(err)
	}
	balance("7.00")
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM outbox").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
