package infrastructure

import (
	a "dz4/internal/application"
	"dz4/internal/domain"
	"encoding/json"
	"testing"
)

func TestRubles(t *testing.T) {
	for input, want := range map[string]string{"300": "300.00", "0.1": "0.10", "0.01": "0.01", "12345678901234567.89": "12345678901234567.89"} {
		var amount domain.Rubles
		if err := json.Unmarshal([]byte(input), &amount); err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(amount)
		if err != nil || string(raw) != want {
			t.Fatal(input, string(raw), err)
		}
	}
	for _, input := range []string{"1.001", "-1", "1e3", "100000000000000000", "null", `"1.25"`} {
		var amount domain.Rubles
		if json.Unmarshal([]byte(input), &amount) == nil {
			t.Fatal(input)
		}
	}
	for _, input := range []string{`{"amount":12345}`, `{"currency":"RUB","amount":123.45}`} {
		var event a.Event
		if err := json.Unmarshal([]byte(input), &event); err != nil || event.Amount != "123.45" {
			t.Fatal(input, event, err)
		}
	}
}

func TestRublesMigration(t *testing.T) {
	for _, role := range []string{"orders", "payments"} {
		s := testStore(t, role)
		var query string
		if role == "orders" {
			execTestSQL(t, s, `ALTER TABLE orders ALTER COLUMN amount TYPE bigint;
                INSERT INTO orders VALUES(gen_random_uuid(),42,12345,'book','NEW',gen_random_uuid());
                INSERT INTO outbox(message_id,order_id,payload) SELECT current_attempt,id,'{"amount":12345}' FROM orders;`)
			query = "SELECT amount::text, payload->>'amount', payload->>'currency' FROM orders CROSS JOIN outbox"
		} else {
			execTestSQL(t, s, `ALTER TABLE accounts ALTER COLUMN balance TYPE bigint;
                ALTER TABLE operations ALTER COLUMN amount TYPE bigint;
                INSERT INTO accounts VALUES(42,12345);
                INSERT INTO operations(user_id,kind,amount,success) VALUES(42,'DEPOSIT',12345,true);
                INSERT INTO inbox(message_id,position,payload) VALUES(gen_random_uuid(),1,'{"amount":12345}');`)
			query = "SELECT balance::text, amount::text, payload->>'currency' FROM accounts CROSS JOIN operations CROSS JOIN inbox"
		}
		sql, err := schema.ReadFile("rubles.sql")
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			execTestSQL(t, s, string(sql))
		}
		var x, y, currency string
		if err := s.db.QueryRow(query).Scan(&x, &y, &currency); err != nil || x != "123.45" || y != x || currency != "RUB" {
			t.Fatal(role, x, y, currency, err)
		}
	}
}
