// Package named is checked with a names pattern (the names rule on), so a
// numeric identifier or field whose name matches counts as money.
package named

type Order struct {
	Amount float64
	Weight float64
}

func Named(amount, sec float64, o Order, po *Order, amountCents int64) {
	_ = int64(amount * 100)    // want `int64\(amount \* 100\) truncates`
	_ = int64(o.Amount * 100)  // want `int64\(o\.Amount \* 100\) truncates`
	_ = int64(po.Amount * 100) // want `int64\(po\.Amount \* 100\) truncates`

	// Through a local whose own name does not match.
	v := o.Amount
	_ = int64(v * 100) // want `int64\(v \* 100\) truncates`

	// Names that do not match.
	_ = int(sec * 1000)
	_ = int64(o.Weight * 100)

	// An integer value with a matching name is exact.
	_ = int64(amountCents * 100)
	_ = int64(float64(amountCents) * 100)
	_ = int64(float64(int64(amount)) * 100)
}
