package domain

import "strings"

// Rubles хранит точную десятичную запись для NUMERIC(19,2).
// Арифметику выполняет PostgreSQL. В JSON передаём число без кавычек.
type Rubles string

func (r *Rubles) UnmarshalJSON(raw []byte) error {
	whole, fraction, dot := strings.Cut(string(raw), ".")
	if len(whole) == 0 || len(whole) > 17 || len(fraction) > 2 || (dot && fraction == "") {
		return ErrInput
	}
	for _, digit := range whole + fraction {
		if digit < '0' || digit > '9' {
			return ErrInput
		}
	}
	*r = Rubles(whole + "." + fraction + strings.Repeat("0", 2-len(fraction)))
	return nil
}

func (r Rubles) MarshalJSON() ([]byte, error) {
	var value Rubles
	if err := value.UnmarshalJSON([]byte(r)); err != nil {
		return nil, err
	}
	return []byte(value), nil
}

func (r Rubles) Positive() bool {
	var value Rubles
	return value.UnmarshalJSON([]byte(r)) == nil && value != "0.00"
}
