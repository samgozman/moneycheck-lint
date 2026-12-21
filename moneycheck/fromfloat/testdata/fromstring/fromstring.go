// Package fromstring formats float arithmetic into the string a decimal is
// parsed from. strconv.FormatFloat(0.7/100, 'f', -1, 64) is
// "0.006999999999999999": the binary error reaches the decimal as through
// NewFromFloat.
package fromstring

import (
	"fmt"
	"strconv"

	"github.com/shopspring/decimal"
	dec "github.com/shopspring/decimal"
)

func Flagged(rate, qty float64, r32 float32) {
	_, _ = decimal.NewFromString(strconv.FormatFloat(rate/100, 'f', -1, 64))               // want `decimal\.NewFromString gets float arithmetic through strconv\.FormatFloat: the error is already in the float; do the maths in decimal \(fromfloat\)`
	_ = decimal.RequireFromString(strconv.FormatFloat(rate*qty, 'f', 2, 64))               // want `decimal\.RequireFromString gets float arithmetic through strconv\.FormatFloat`
	_ = decimal.RequireFromString(string(strconv.AppendFloat(nil, rate/100, 'f', -1, 64))) // want `through strconv\.AppendFloat`
	_ = decimal.RequireFromString(fmt.Sprint(rate / 100))                                  // want `through fmt\.Sprint:`
	_ = decimal.RequireFromString(fmt.Sprintf("%.2f", rate*qty))                           // want `through fmt\.Sprintf:`
	_ = decimal.RequireFromString(fmt.Sprintf("%v", r32*2))                                // want `through fmt\.Sprintf:`
	_ = dec.RequireFromString((strconv.FormatFloat(-(rate / 100), 'g', -1, 64)))           // want `decimal\.RequireFromString gets float arithmetic`

	// A float32 widened to float64 and formatted at 64 bits.
	_ = decimal.RequireFromString(strconv.FormatFloat(float64(r32), 'f', -1, 64)) // want `decimal\.RequireFromString gets a float32 widened to float64 through strconv\.FormatFloat, which adds binary noise; format the float32 itself or use decimal maths \(fromfloat\)`
	_ = decimal.RequireFromString(fmt.Sprint(float64(r32)))                       // want `float32 widened to float64 through fmt\.Sprint`

	// Through a local, and the arithmetic in the float's own local.
	s := strconv.FormatFloat(rate/100, 'f', -1, 64)
	_ = decimal.RequireFromString(s) // want `through strconv\.FormatFloat`
	share := rate / 100
	_ = decimal.RequireFromString(strconv.FormatFloat(share, 'f', -1, 64)) // want `through strconv\.FormatFloat`
}
