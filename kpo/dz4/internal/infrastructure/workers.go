package infrastructure

import (
	"context"
	"database/sql"
	a "dz4/internal/application"
	d "dz4/internal/domain"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

const requested = "payment.requested"
const result = "payment.result"

func (s *Store) receive(ctx context.Context, v a.Event, position int64) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, e := s.db.ExecContext(ctx, "INSERT INTO inbox(message_id,position,payload) VALUES($1,$2,$3) ON CONFLICT(message_id) DO NOTHING", v.ID, position, string(payload))
	return e
}
func (s *Store) process(ctx context.Context) error {
	return s.transaction(ctx, func(t *sql.Tx) error {
		var raw []byte
		e := t.QueryRowContext(ctx, "SELECT payload FROM inbox WHERE NOT processed ORDER BY position LIMIT 1 FOR UPDATE").Scan(&raw)
		if e != nil {
			return e
		}
		var v a.Event
		if e = json.Unmarshal(raw, &v); e != nil {
			return e
		}
		// Попытки одного заказа защищены уникальным индексом успешных списаний.
		var done bool
		e = t.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM operations WHERE attempt_id=$1 OR (order_id=$2 AND success))", v.Attempt, v.Order).Scan(&done)
		if e != nil {
			return e
		}
		if !done {
			r, e := t.ExecContext(ctx, "UPDATE accounts SET balance=balance-$1 WHERE user_id=$2 AND balance >= $1", v.Amount, v.User)
			if e != nil {
				return e
			}
			n, e := r.RowsAffected()
			if e != nil {
				return e
			}
			success := n == 1
			v.Result = d.Finished
			if !success {
				v.Result = d.Cancelled
				var exists bool
				if e = t.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts WHERE user_id=$1)", v.User).Scan(&exists); e != nil {
					return e
				}
				v.Reason = "INSUFFICIENT_FUNDS"
				if !exists {
					v.Reason = "ACCOUNT_NOT_FOUND"
				}
			}
			_, e = t.ExecContext(ctx, "INSERT INTO operations(user_id,kind,amount,order_id,attempt_id,success,reason) VALUES($1,'PAYMENT',$2,$3,$4,$5,NULLIF($6,''))", v.User, v.Amount, v.Order, v.Attempt, success, v.Reason)
			if e != nil {
				return e
			}
			reply := v
			reply.ID = uuid.NewString()
			if e = enqueue(ctx, t, reply); e != nil {
				return e
			}
		}
		_, e = t.ExecContext(ctx, "UPDATE inbox SET processed=true WHERE message_id=$1", v.ID)
		return e
	})
}
func (s *Store) apply(ctx context.Context, v a.Event) error {
	return s.transaction(ctx, func(t *sql.Tx) error {
		var status d.Status
		var latest string
		if e := t.QueryRowContext(ctx, "SELECT status,current_attempt FROM orders WHERE id=$1 FOR UPDATE", v.Order).Scan(&status, &latest); e != nil {
			return e
		}
		if status != d.New {
			return nil
		}
		if latest != v.Attempt {
			return nil
		}
		if (v.Result != d.Finished && v.Result != d.Cancelled) || (v.Result == d.Cancelled) != (v.Reason != "") {
			return errPaymentData
		}
		if _, e := t.ExecContext(ctx, "UPDATE orders SET status=$1 WHERE id=$2", v.Result, v.Order); e != nil {
			return e
		}
		return t.QueryRowContext(ctx, "UPDATE outbox SET failure_reason=NULLIF($1,'') WHERE message_id=$2 AND order_id=$3 RETURNING message_id", v.Reason, v.Attempt, v.Order).Scan(&latest)
	})
}
func pause(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(300 * time.Millisecond):
	}
}
func loop(ctx context.Context, task string, step func() error) {
	for ctx.Err() == nil {
		if e := step(); e != nil {
			if !errors.Is(e, sql.ErrNoRows) && ctx.Err() == nil {
				log.Printf("%s: %v", task, e)
			}
			pause(ctx)
		}
	}
}
func (s *Store) workers(ctx context.Context, role, broker string) {
	in, out := result, requested
	if role == "payments" {
		in, out = requested, result
		go loop(ctx, "inbox", func() error { return s.process(ctx) })
	}
	writer := &kafka.Writer{Addr: kafka.TCP(broker), Topic: out, RequiredAcks: kafka.RequireAll}
	go func() {
		defer writer.Close()
		loop(ctx, "outbox", func() error {
			var id string
			var raw []byte
			e := s.db.QueryRowContext(ctx, "SELECT message_id,payload FROM outbox WHERE published_at IS NULL ORDER BY seq LIMIT 1").Scan(&id, &raw)
			if e != nil {
				return e
			}
			if e = writer.WriteMessages(ctx, kafka.Message{Key: []byte(id), Value: raw}); e != nil {
				return e
			}
			_, e = s.db.ExecContext(ctx, "UPDATE outbox SET published_at=now() WHERE message_id=$1", id)
			return e
		})
	}()
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, Topic: in, GroupID: "vyshmarket-" + role, MaxWait: time.Second})
	go func() {
		defer reader.Close()
		for ctx.Err() == nil {
			msg, e := reader.FetchMessage(ctx)
			if e != nil {
				if ctx.Err() == nil {
					log.Printf("чтение %s: %v", in, e)
				}
				pause(ctx)
				continue
			}
			// При ошибке повторяем именно текущее сообщение. Коммит следующего пропустил бы его.
			for ctx.Err() == nil {
				var v a.Event
				e = json.Unmarshal(msg.Value, &v)
				if e == nil {
					if role == "payments" {
						e = s.receive(ctx, v, msg.Offset)
					} else {
						e = s.apply(ctx, v)
					}
				}
				if e == nil {
					e = reader.CommitMessages(ctx, msg)
				}
				if e == nil {
					break
				}
				log.Print(fmt.Errorf("обработка offset %d: %w", msg.Offset, e))
				pause(ctx)
			}
		}
	}()
}
