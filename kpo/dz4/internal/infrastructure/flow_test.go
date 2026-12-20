package infrastructure

import (
	"context"
	"database/sql"
	a "dz4/internal/application"
	d "dz4/internal/domain"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// Временная схема изолирует каждый запуск, включая повторные тесты на одной БД.
func testStore(t *testing.T, role string) *Store {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("нужен TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, e := sql.Open("postgres", dsn)
	if e != nil {
		t.Fatal(e)
	}
	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = db.Exec("CREATE SCHEMA " + name); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Exec("DROP SCHEMA " + name + " CASCADE"); db.Close() })
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	s, e := Init(ctx, dsn+sep+"search_path="+name, role)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.db.Close() })
	return s
}
func TestConcurrentChargesAndDuplicates(t *testing.T) {
	s := testStore(t, "payments")
	ctx := context.Background()
	if e := s.Open(ctx, 1); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := s.Deposit(ctx, 1, "1.00"); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	for i, amount := range []d.Rubles{"7.00", "6.00"} {
		id := uuid.NewString()
		v := a.Event{ID: id, Attempt: id, Order: d.OrderID(uuid.NewString()), User: 1, Amount: amount}

		for j := 0; j < 2; j++ {
			if e := s.receive(ctx, v, int64(i*2+j)); e != nil {
				t.Fatal(e)
			}
		}
	}
	for range 2 {
		if e := s.process(ctx); e != nil {
			t.Fatal(e)
		}
	}
	b, e := s.Balance(ctx, 1)
	if b != "3.00" || e != nil {
		t.Fatal(b, e)
	}
}
func TestKafkaHTTPFlow(t *testing.T) {
	broker := os.Getenv("TEST_KAFKA_BROKER")
	if broker == "" {
		t.Skip("нужен выделенный тестовый брокер")
	}
	orders := testStore(t, "orders")
	pay := testStore(t, "payments")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mux := http.NewServeMux()
	accountRoutes(mux, pay)
	orderRoutes(mux, orders)
	call := func(method, path, body string, want int) []byte {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-User-Id", "42")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	call("POST", "/api/accounts", "", 201)
	call("POST", "/api/accounts", "", 409)
	call("POST", "/api/accounts/deposit", `{"amount":300.25}`, 200)
	var v a.OrderView
	raw := call("POST", "/api/orders", `{"amount":600.49,"description":"Худи"}`, 201)
	if e := json.Unmarshal(raw, &v); e != nil || v.Status != d.New || v.Amount != "600.49" {
		t.Fatal(string(raw), e)
	}
	path := "/api/orders/" + string(v.ID)
	wait := func(status d.Status) {
		t.Helper()
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			var got a.OrderView
			json.Unmarshal(call("GET", path, "", 200), &got)
			if got.Status == status {
				return
			}
			time.Sleep(150 * time.Millisecond)
		}
		t.Fatal("не получен статус", status)
	}
	orders.workers(ctx, "orders", broker)
	pay.workers(ctx, "payments", broker)
	wait(d.Cancelled)
	var old string
	if e := orders.db.QueryRow("SELECT message_id FROM outbox WHERE order_id=$1", v.ID).Scan(&old); e != nil {
		t.Fatal(e)
	}
	call("POST", "/api/accounts/deposit", `{"amount":300.25}`, 200)
	call("POST", path+"/retry-payment", "", 202)
	if e := orders.apply(ctx, a.Event{Order: v.ID, Attempt: old, Result: d.Cancelled}); e != nil {
		t.Fatal(e)
	}
	wait(d.Finished)
	call("POST", path+"/retry-payment", "", 409)
	call("GET", "/api/orders", "", 200)
	var balance struct{ Balance d.Rubles }
	if err := json.Unmarshal(call("GET", "/api/accounts/balance", "", 200), &balance); err != nil {
		t.Fatal(err)
	}
	if balance.Balance != "0.01" {
		t.Fatal(balance)
	}
	var count int
	if e := pay.db.QueryRow("SELECT COUNT(*) FROM operations WHERE order_id=$1 AND success", v.ID).Scan(&count); e != nil || count != 1 {
		t.Fatal(fmt.Sprint(count, e))
	}
}
