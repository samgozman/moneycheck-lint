// Package conformance is a compile-time contract test against the real
// github.com/shopspring/decimal. It is a separate module so the library stays
// out of the main module and the offline test stub. CI builds it and Dependabot
// bumps the library, so a breaking signature change fails here: the cue to
// update the stub and the analyzers' library table.
package conformance

import "github.com/shopspring/decimal"

// fromfloat reads the float argument of each float constructor (index 0), and
// tofloat/minorunits treat a decimal built from a float as the start of a
// float round trip. These assignments stop compiling if the real library
// changes a constructor's shape or the argument position; keep them in sync
// with internal/decimalstub.
var (
	_ func(float64) decimal.Decimal        = decimal.NewFromFloat
	_ func(float32) decimal.Decimal        = decimal.NewFromFloat32
	_ func(float64, int32) decimal.Decimal = decimal.NewFromFloatWithExponent
)

// fromfloat also reads the string argument (index 0) of the string
// constructors, for a float formatted into it. Keep them in sync with
// internal/decimalstub.
var (
	_ func(string) (decimal.Decimal, error) = decimal.NewFromString
	_ func(string) decimal.Decimal          = decimal.RequireFromString
)

// tofloat and minorunits trace a float back to Float64 (result 0 of two, so
// `f, _ := d.Float64()` and `f, ok := d.Float64()` both resolve) and
// InexactFloat64. These method expressions stop compiling if the real library
// changes either result list or the value receiver; keep them in sync with
// internal/decimalstub.
var (
	_ func(decimal.Decimal) (float64, bool) = decimal.Decimal.Float64
	_ func(decimal.Decimal) float64         = decimal.Decimal.InexactFloat64
)

// No rule matches these; the fixtures use them to build and handle decimals
// around the matched calls, so the stub declares them too. Keep them in sync
// with internal/decimalstub.
var (
	_ func(int64, int32) decimal.Decimal                     = decimal.New
	_ func(int64) decimal.Decimal                            = decimal.NewFromInt
	_ func(decimal.Decimal, decimal.Decimal) decimal.Decimal = decimal.Decimal.Add
	_ func(decimal.Decimal, decimal.Decimal) decimal.Decimal = decimal.Decimal.Sub
	_ func(decimal.Decimal, decimal.Decimal) decimal.Decimal = decimal.Decimal.Mul
	_ func(decimal.Decimal, decimal.Decimal) decimal.Decimal = decimal.Decimal.Div
	_ func(decimal.Decimal, int32) decimal.Decimal           = decimal.Decimal.Round
	_ func(decimal.Decimal) int64                            = decimal.Decimal.IntPart
	_ func(decimal.Decimal) string                           = decimal.Decimal.String
)
