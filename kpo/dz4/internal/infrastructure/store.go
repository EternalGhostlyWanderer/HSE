package infrastructure

import (
	"context"
	"database/sql"
	a "dz4/internal/application"
	d "dz4/internal/domain"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

//go:embed *.sql
var schema embed.FS

var errPaymentData = errors.New("нарушена целостность данных оплаты")
var errPaymentDelayed = errors.New("заказ сохранён в NEW, оплата задерживается. Проверьте статус позже, не создавайте заказ повторно")

type Store struct{ db *sql.DB }

func Init(ctx context.Context, dsn, role string) (*Store, error) {
	db, e := sql.Open("postgres", dsn)
	if e != nil {
		return nil, e
	}
	for _, name := range []string{"common", role, "rubles"} {
		b, e := schema.ReadFile(name + ".sql")
		if e == nil {
			_, e = db.ExecContext(ctx, string(b))
		}
		if e != nil {
			db.Close()
			return nil, fmt.Errorf("схема %s: %w", name, e)
		}
	}
	return &Store{db}, nil
}
func (s *Store) transaction(ctx context.Context, f func(*sql.Tx) error) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = f(tx); e != nil {
		return e
	}
	return tx.Commit()
}
func enqueue(ctx context.Context, t *sql.Tx, v a.Event) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = t.ExecContext(ctx, "INSERT INTO outbox(message_id,order_id,payload) VALUES($1,$2,$3)", v.ID, v.Order, string(b))
	return e
}
func request(ctx context.Context, t *sql.Tx, v a.OrderView, id string) error {
	return enqueue(ctx, t, a.Event{ID: id, Attempt: id, Order: v.ID, User: v.User, Amount: v.Amount})
}
func (s *Store) Create(ctx context.Context, o d.Order) (a.OrderView, error) {
	v := a.OrderView{ID: o.ID(), User: o.User(), Amount: o.Amount(), Description: o.Description(), Status: d.New}
	e := s.transaction(ctx, func(t *sql.Tx) error {
		attempt := uuid.NewString()
		_, e := t.ExecContext(ctx, "INSERT INTO orders(id,user_id,amount,description,status,current_attempt) VALUES($1,$2,$3,$4,'NEW',$5)", v.ID, v.User, v.Amount, v.Description, attempt)
		if e != nil {
			return e
		}
		return request(ctx, t, v, attempt)
	})
	return v, e
}
func missing(e error) error {
	if errors.Is(e, sql.ErrNoRows) {
		return d.ErrMissing
	}
	return e
}
func (s *Store) Retry(ctx context.Context, u d.UserID, id d.OrderID) (v a.OrderView, e error) {
	e = s.transaction(ctx, func(t *sql.Tx) error {
		e := t.QueryRowContext(ctx, "SELECT id,user_id,amount,description,status FROM orders WHERE id=$1 AND user_id=$2 FOR UPDATE", id, u).Scan(&v.ID, &v.User, &v.Amount, &v.Description, &v.Status)
		if e != nil {
			return missing(e)
		}
		if v.Status != d.Cancelled {
			return d.ErrConflict
		}
		v.Status = d.New
		attempt := uuid.NewString()
		if _, e = t.ExecContext(ctx, "UPDATE orders SET status='NEW',current_attempt=$2 WHERE id=$1", id, attempt); e != nil {
			return e
		}
		return request(ctx, t, v, attempt)
	})
	return
}
func (s *Store) Find(ctx context.Context, u d.UserID, id d.OrderID) ([]a.OrderView, error) {
	q := `SELECT o.id,o.user_id,o.amount,o.description,o.status,
                 COALESCE(b.failure_reason,''), b.message_id IS NOT NULL,
                 o.status='NEW' AND COALESCE(b.created_at < now() - interval '1 minute',false)
          FROM orders o LEFT JOIN outbox b ON b.order_id=o.id AND b.message_id=o.current_attempt
          WHERE o.user_id=$1`
	args := []any{u}
	if id != "" {
		q += " AND o.id=$2"
		args = append(args, id)
	}
	rows, e := s.db.QueryContext(ctx, q+" ORDER BY o.id", args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	vs := []a.OrderView{}
	for rows.Next() {
		var v a.OrderView
		var found, delayed bool
		if e = rows.Scan(&v.ID, &v.User, &v.Amount, &v.Description, &v.Status, &v.Reason, &found, &delayed); e != nil {
			return nil, e
		}
		if !found || (v.Status == d.Cancelled) != (v.Reason != "") {
			return nil, fmt.Errorf("заказ %s: %w", v.ID, errPaymentData)
		}
		if delayed {
			if id != "" {
				return nil, errPaymentDelayed
			}
			v.Message = errPaymentDelayed.Error()
		}
		vs = append(vs, v.WithPaymentHint())
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	if id != "" && len(vs) == 0 {
		return nil, d.ErrMissing
	}
	return vs, nil
}
func (s *Store) Open(ctx context.Context, u d.UserID) error {
	r, e := s.db.ExecContext(ctx, "INSERT INTO accounts(user_id) VALUES($1) ON CONFLICT DO NOTHING", u)
	if e == nil {
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return d.ErrConflict
		}
	}
	return e
}
func (s *Store) Balance(ctx context.Context, u d.UserID) (d.Rubles, error) {
	var b d.Rubles
	e := s.db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE user_id=$1", u).Scan(&b)
	return b, missing(e)
}
func (s *Store) Deposit(ctx context.Context, u d.UserID, amount d.Rubles) (b d.Rubles, e error) {
	if !amount.Positive() {
		return "", d.ErrInput
	}
	e = s.transaction(ctx, func(t *sql.Tx) error {
		e := t.QueryRowContext(ctx, "UPDATE accounts SET balance=balance+$1 WHERE user_id=$2 RETURNING balance", amount, u).Scan(&b)
		if e != nil {
			return missing(e)
		}
		_, e = t.ExecContext(ctx, "INSERT INTO operations(user_id,kind,amount,success) VALUES($1,'DEPOSIT',$2,true)", u, amount)
		return e
	})
	return
}
