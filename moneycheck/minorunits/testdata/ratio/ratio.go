// Package ratio truncates a scaled ratio of two money values. The ratio is a
// share, not money, so truncating it to whole percent or basis points is no
// minor-units bug. Money divided by a plain number is still money.
package ratio

import (
	"github.com/shopspring/decimal"

	"minorunitsfixtures/model"
)

func Ratios(paid, due decimal.Decimal, a, b model.Amount, tr model.Transfer) {
	_ = int64(paid.InexactFloat64() / due.InexactFloat64() * 100)
	_ = int64(a / b * 10000)
	_ = int64(float64(a) / tr.Total * 100)
}

func StillMoney(paid decimal.Decimal, a model.Amount, n float64) {
	_ = int64(paid.InexactFloat64() / 3 * 100) // want `truncates`
	_ = int64(a / 2 * 100)                     // want `truncates`
	_ = int64(float64(a) / n * 100)            // want `truncates`
}
