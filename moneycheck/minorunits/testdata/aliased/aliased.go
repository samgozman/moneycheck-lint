// Package aliased imports the decimal library and math under other names.
package aliased

import (
	m "math"

	dec "github.com/shopspring/decimal"
)

func Aliased(price dec.Decimal) {
	_ = int64(price.InexactFloat64() * 100)            // want `int64\(price\.InexactFloat64\(\) \* 100\) truncates`
	_ = int64(dec.Decimal.InexactFloat64(price) * 100) // want `truncates`
	_ = int64(m.Abs(price.InexactFloat64()) * 100)     // want `truncates`

	_ = int64(m.Round(price.InexactFloat64() * 100))
}
