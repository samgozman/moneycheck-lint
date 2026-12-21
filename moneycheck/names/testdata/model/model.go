// Package model declares fields whose names match the fixtures' pattern,
// (?i)(amount|price), and some that do not. Nothing here is configured as a
// money type or field.
package model

// DefaultPrice is a constant: exact, so never money by itself.
const DefaultPrice = 9.99

// Cents is a money type the typesignored fixture configures; the names
// rule ignores it.
type Cents int64

// Order has fields with matching names of every numeric kind, a matching
// string field, and fields that do not match.
type Order struct {
	Amount      float64
	Price       float64
	AmountCents int64
	AmountText  string
	Weight      float64
	Rate        float64
}

// TotalAmount is a method with a matching name: a call is not a name.
func (o Order) TotalAmount() float64 { return o.Amount }

// Wrapped promotes Order's fields.
type Wrapped struct {
	Order
}
