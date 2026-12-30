package domain

import "fmt"

// Money is an integer amount of minor units (cents) plus a currency. The brief
// assumes a single display currency (USD), but keeping currency explicit avoids
// bare ints flowing around as "money".
type Money struct {
	Cents    int64
	Currency string
}

// USD builds a USD Money value.
func USD(cents int64) Money { return Money{Cents: cents, Currency: "USD"} }

// String renders the amount as e.g. "100.00 USD".
func (m Money) String() string {
	return fmt.Sprintf("%.2f %s", float64(m.Cents)/100, m.Currency)
}
