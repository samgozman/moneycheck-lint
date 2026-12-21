// Package ratio divides money by money. The quotient is a ratio, not money,
// even where Go types it as money (a / b of two Amounts is an Amount), so it
// may enter float. Money divided by a plain number is still money.
package ratio

import "moneytypesfixtures/model"

func Ratios(a, b model.Amount, p, q model.Price, tr model.Transfer) {
	_ = float32(a / b)
	_ = float32((a*100+b-1)/b) / 100
	_ = p / q
	_ = tr.Amount / float64(p)
	r := p
	r /= q
}

func StillMoney(a model.Amount, p model.Price) {
	_ = float32(a / 3) // want `takes money`
	_ = p / 3          // want `float arithmetic on money`
}
