package application

import (
	"dz4/internal/domain"
	"encoding/json"
	"fmt"
)

type eventFields Event

func (e Event) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		eventFields
		Currency string `json:"currency"`
	}{eventFields(e), "RUB"})
}

// У старых событий нет currency, а amount содержит целое число копеек.
func (e *Event) UnmarshalJSON(raw []byte) error {
	var wire struct {
		eventFields
		Currency string          `json:"currency"`
		Amount   json.RawMessage `json:"amount"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return err
	}
	value := Event(wire.eventFields)
	switch wire.Currency {
	case "RUB":
		if err := json.Unmarshal(wire.Amount, &value.Amount); err != nil {
			return err
		}
	case "":
		var cents int64
		if err := json.Unmarshal(wire.Amount, &cents); err != nil || cents <= 0 {
			return domain.ErrInput
		}
		value.Amount = domain.Rubles(fmt.Sprintf("%d.%02d", cents/100, cents%100))
	default:
		return domain.ErrInput
	}
	if !value.Amount.Positive() {
		return domain.ErrInput
	}
	*e = value
	return nil
}
