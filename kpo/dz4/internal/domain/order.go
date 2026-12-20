package domain

import (
	"errors"
	"strings"
)

type UserID int64
type OrderID string
type Status string

const (
	New       Status = "NEW"
	Finished  Status = "FINISHED"
	Cancelled Status = "CANCELLED"
)

var ErrInput = errors.New("некорректные данные")
var ErrMissing = errors.New("заказ или счёт не найден")
var ErrConflict = errors.New("операция недоступна в текущем состоянии")

type Order struct {
	id          OrderID
	user        UserID
	amount      Rubles
	description string
}

func NewOrder(id OrderID, u UserID, a Rubles, d string) (Order, error) {
	if id == "" || u <= 0 || !a.Positive() || strings.TrimSpace(d) == "" {
		return Order{}, ErrInput
	}
	return Order{id, u, a, d}, nil
}
func (o Order) ID() OrderID         { return o.id }
func (o Order) User() UserID        { return o.user }
func (o Order) Amount() Rubles      { return o.amount }
func (o Order) Description() string { return o.description }
