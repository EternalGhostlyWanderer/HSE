package infrastructure

import (
	"context"
	"database/sql/driver"
	a "dz4/internal/application"
	d "dz4/internal/domain"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

type endpoint func(context.Context, d.UserID, *http.Request) (any, error)

func unavailable(err error) bool {
	var network net.Error
	var pg *pq.Error
	if errors.As(err, &pg) {
		return pg.Code.Class() == "08" || pg.Code == "57P01" || pg.Code == "57P02" || pg.Code == "57P03" || pg.Code == "53300"
	}
	return errors.As(err, &network) || errors.Is(err, driver.ErrBadConn) || errors.Is(err, io.EOF)
}

func handle(m *http.ServeMux, path string, code int, f endpoint) {
	m.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		u, e := strconv.ParseInt(r.Header.Get("X-User-Id"), 10, 64)
		var v any
		status := code
		if e != nil || u <= 0 {
			e = d.ErrInput
		} else {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			v, e = f(ctx, d.UserID(u), r)
			if e != nil && ctx.Err() != nil {
				e = ctx.Err()
			}
		}
		if e != nil {
			switch {
			case errors.Is(e, d.ErrInput):
				status = 400
			case errors.Is(e, d.ErrMissing):
				status = 404
			case errors.Is(e, d.ErrConflict):
				status = 409
			case errors.Is(e, errPaymentDelayed):
				status = http.StatusServiceUnavailable
				w.Header().Set("Retry-After", "5")
			default:
				log.Printf("%s: %v", path, e)
				switch {
				case errors.Is(e, errPaymentData):
					status = 500
					e = errPaymentData
				case unavailable(e):
					status = 503
					e = errors.New("нет связи с базой данных. Перед повтором операции проверьте её результат")
				default:
					status = 500
					e = errors.New("внутренняя ошибка. Перед повтором операции проверьте её результат")
				}
			}
			v = map[string]string{"error": e.Error()}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	})
}
func decodeBody(r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst) == nil && dec.Decode(new(any)) == io.EOF
}

func idOf(r *http.Request) (d.OrderID, error) {
	id, e := uuid.Parse(r.PathValue("id"))
	if e != nil {
		return "", d.ErrInput
	}
	return d.OrderID(id.String()), nil
}
func orderRoutes(m *http.ServeMux, s a.Orders) {
	handle(m, "POST /api/orders", 201, func(c context.Context, u d.UserID, r *http.Request) (any, error) {
		var b struct {
			Amount      d.Rubles
			Description string
		}
		if !decodeBody(r, &b) {
			return nil, d.ErrInput
		}
		o, e := d.NewOrder(d.OrderID(uuid.NewString()), u, b.Amount, b.Description)
		if e != nil {
			return nil, e
		}
		return s.Create(c, o)
	})
	handle(m, "GET /api/orders", 200, func(c context.Context, u d.UserID, r *http.Request) (any, error) { return s.Find(c, u, "") })
	handle(m, "GET /api/orders/{id}", 200, func(c context.Context, u d.UserID, r *http.Request) (any, error) {
		id, e := idOf(r)
		if e != nil {
			return nil, e
		}
		v, e := s.Find(c, u, id)
		if e != nil {
			return nil, e
		}
		if len(v) != 1 {
			return nil, errPaymentData
		}
		return v[0], nil
	})
	handle(m, "POST /api/orders/{id}/retry-payment", 202, func(c context.Context, u d.UserID, r *http.Request) (any, error) {
		id, e := idOf(r)
		if e != nil {
			return nil, e
		}
		return s.Retry(c, u, id)
	})
}
func accountRoutes(m *http.ServeMux, s a.Accounts) {
	handle(m, "POST /api/accounts", 201, func(c context.Context, u d.UserID, r *http.Request) (any, error) {
		return map[string]d.Rubles{"balance": "0.00"}, s.Open(c, u)
	})
	handle(m, "POST /api/accounts/deposit", 200, func(c context.Context, u d.UserID, r *http.Request) (any, error) {
		var b struct{ Amount d.Rubles }
		if !decodeBody(r, &b) || !b.Amount.Positive() {
			return nil, d.ErrInput
		}
		v, e := s.Deposit(c, u, b.Amount)
		return map[string]d.Rubles{"balance": v}, e
	})
	handle(m, "GET /api/accounts/balance", 200, func(c context.Context, u d.UserID, r *http.Request) (any, error) {
		v, e := s.Balance(c, u)
		return map[string]d.Rubles{"balance": v}, e
	})
}
