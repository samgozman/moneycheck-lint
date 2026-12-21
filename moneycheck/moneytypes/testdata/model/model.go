// Package model declares the money types and fields the fixtures configure:
// moneytypesfixtures/model.Amount and model.Price, and the fields
// model.Transfer.Amount and model.Transfer.Fee.
package model

// Amount is money in integer minor units.
type Amount int64

// Price is money held in a float.
type Price float64

// Transfer has two configured money fields and one that is not.
type Transfer struct {
	Amount float64
	Fee    int64
	Rate   float64
}

// Wrapped promotes Transfer's fields.
type Wrapped struct {
	Transfer
}
