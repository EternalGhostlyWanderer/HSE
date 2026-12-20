package application

import (
	"context"
	"dz4/internal/domain"
)

type OrderView struct {
	ID          domain.OrderID `json:"id"`
	User        domain.UserID  `json:"user_id"`
	Amount      domain.Rubles  `json:"amount"`
	Description string         `json:"description"`
	Status      domain.Status  `json:"status"`
	Message     string         `json:"message,omitempty"`
	Reason      string         `json:"failure_reason,omitempty"`
}

// WithPaymentHint формирует подсказку для клиента из результата последней попытки.
func (v OrderView) WithPaymentHint() OrderView {
	switch v.Reason {
	case "INSUFFICIENT_FUNDS":
		v.Message = "Не удалось оплатить заказ. Пополни счёт и повтори оплату."
	case "ACCOUNT_NOT_FOUND":
		v.Message = "Создай счёт, пополни его и повтори оплату."
	}
	return v
}

type Orders interface {
	Create(context.Context, domain.Order) (OrderView, error)
	Retry(context.Context, domain.UserID, domain.OrderID) (OrderView, error)
	Find(context.Context, domain.UserID, domain.OrderID) ([]OrderView, error)
}
type Accounts interface {
	Open(context.Context, domain.UserID) error
	Deposit(context.Context, domain.UserID, domain.Rubles) (domain.Rubles, error)
	Balance(context.Context, domain.UserID) (domain.Rubles, error)
}
type Event struct {
	ID      string         `json:"message_id"`
	Attempt string         `json:"attempt_id"`
	Order   domain.OrderID `json:"order_id"`
	User    domain.UserID  `json:"user_id"`
	Amount  domain.Rubles  `json:"amount"`
	Result  domain.Status  `json:"order_status,omitempty"`
	Reason  string         `json:"failure_reason,omitempty"`
}
