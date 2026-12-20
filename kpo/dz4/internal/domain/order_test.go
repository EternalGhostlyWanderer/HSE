package domain

import (
	"errors"
	"testing"
)

func TestOrderValidation(t *testing.T) {
	for _, c := range []struct {
		id OrderID
		u  UserID
		a  Rubles
		d  string
	}{{"", 1, "1.00", "x"}, {"test", 0, "1.00", "x"}, {"test", 1, "0.00", "x"}, {"test", 1, "1.00", " "}} {
		if _, e := NewOrder(c.id, c.u, c.a, c.d); !errors.Is(e, ErrInput) {
			t.Fatal(c, e)
		}
	}
	o, e := NewOrder("test", 1, "10.00", "Книга")
	if e != nil || o.Amount() != "10.00" || o.User() != 1 {
		t.Fatal(o, e)
	}
}
