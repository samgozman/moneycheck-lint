// Package ratio divides money by money. The quotient is a dimensionless
// ratio (a share, a percentage, a count of instalments), not money, so it
// may enter float. Money divided by a plain number is still money.
package ratio

func Ratios(amountPaid, amountDue int64, priceNow, priceThen float64) {
	// A share of two integer amounts, rounded up, then made a percentage.
	_ = float32((amountPaid*100+amountDue-1)/amountDue) / 100
	_ = float32(amountPaid / amountDue)
	_ = float64(amountPaid) / float64(amountDue)
	_ = priceNow / priceThen
	_ = (priceNow / priceThen) * 100

	// Through a local, and an op-assignment.
	share := amountPaid / amountDue
	_ = float32(share)
	growth := priceNow
	growth /= priceThen
	// The tracer follows every earlier assignment, so growth := priceNow
	// still reaches this use.
	_ = growth * 100 // want `by name: priceNow`
}

func StillMoney(amountPaid int64, qty int64, priceNow float64) {
	// Divided by a plain number, or a number divided by money: still money.
	_ = float32(amountPaid / qty)   // want `float32\(amountPaid / qty\) takes money \(by name: amountPaid\)`
	_ = priceNow / 3                // want `float arithmetic on money \(by name: priceNow\)`
	_ = float64(amountPaid/qty) * 2 // want `float arithmetic on money \(by name: amountPaid\)`
}
