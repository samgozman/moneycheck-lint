// Package fromstringbenign formats floats that carry no binary error of
// their own, or strings the rule cannot read as one float.
package fromstringbenign

import (
	"fmt"
	"strconv"

	"github.com/shopspring/decimal"
)

type Rate float64

func (r Rate) String() string { return "" }

func Benign(rate, qty float64, r32 float32, n int64, label string, args []any, cents int64, own Rate) {
	// A plain float of unknown origin, like NewFromFloat(rate).
	_ = decimal.RequireFromString(strconv.FormatFloat(rate, 'f', -1, 64))
	_ = decimal.RequireFromString(fmt.Sprint(rate))
	_ = decimal.RequireFromString(fmt.Sprintf("%.2f", rate))

	// A float32 formatted as a float32: at bitSize 32, or by fmt itself.
	_ = decimal.RequireFromString(strconv.FormatFloat(float64(r32), 'f', -1, 32))
	_ = decimal.RequireFromString(string(strconv.AppendFloat(nil, float64(r32), 'f', -1, 32)))
	_ = decimal.RequireFromString(fmt.Sprint(r32))

	// The exact quotient, as NewFromFloat(float64(cents) / 100) is.
	_ = decimal.RequireFromString(strconv.FormatFloat(float64(cents)/100, 'f', -1, 64))

	// Not one float formatted as a number.
	_ = decimal.RequireFromString(strconv.FormatInt(n*100, 10))
	_ = decimal.RequireFromString(fmt.Sprintf("%d", n*100))
	_ = decimal.RequireFromString(fmt.Sprintf("%.2f%s", rate*qty, label))
	_ = decimal.RequireFromString(fmt.Sprintf(label, rate*qty))
	_ = decimal.RequireFromString(fmt.Sprintf("%s", fmt.Sprint(rate*qty)))
	_ = decimal.RequireFromString(fmt.Sprint(rate*qty, "0"))
	_ = decimal.RequireFromString(fmt.Sprint(args...))
	_ = decimal.RequireFromString(fmt.Sprint(n * 100))
	_ = decimal.RequireFromString(fmt.Sprintln(rate * qty))
	_ = decimal.RequireFromString(fmt.Sprint(own * 2)) // formatted by its String method
	_ = decimal.RequireFromString(label)
	_ = decimal.RequireFromString(string([]byte(label)))
	_ = decimal.RequireFromString(strconv.Quote(label))

	// Through a local of unknown origin.
	s := label
	s = s
	_ = decimal.RequireFromString(s)

	// Not a decimal constructor.
	_ = strconv.FormatFloat(rate/100, 'f', -1, 64)
	_, _ = strconv.ParseFloat(strconv.FormatFloat(rate/100, 'f', -1, 64), 64)
}
