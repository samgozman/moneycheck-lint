// Package model declares the money types and fields the configured fixture
// names in its settings.
package model

// Amount is configured as a money type: minorunitsfixtures/model.Amount.
type Amount float64

// Cents is configured as a money type, but it is an integer.
type Cents int64

// Transfer.Total and Transfer.Count are configured as money fields.
type Transfer struct {
	Total float64
	Count int64
	Note  float64
}

// Wrapped promotes Transfer's fields.
type Wrapped struct {
	Transfer
}
