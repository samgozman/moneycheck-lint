// Package decimal is a stand-in for github.com/shopspring/decimal that exists
// only so fixtures type-check. It declares the real library's signatures for
// the symbols the analyzers match (and a few the fixtures use around them);
// the bodies are placeholders and compute nothing useful. Keep it in sync with
// conformance/conformance.go, which pins these signatures to the real library.
package decimal

// Decimal mirrors the real type's shape: an unexported coefficient and
// exponent, so it stays a struct value type like the real one.
type Decimal struct {
	value *int64
	exp   int32
}

// New returns value * 10^exp.
func New(value int64, exp int32) Decimal { return Decimal{value: &value, exp: exp} }

// NewFromInt returns value as a Decimal.
func NewFromInt(value int64) Decimal { return New(value, 0) }

// NewFromString parses a decimal string.
func NewFromString(value string) (Decimal, error) { return Decimal{}, nil }

// RequireFromString parses a decimal string and panics on error in the real
// library.
func RequireFromString(value string) Decimal { return Decimal{} }

// NewFromFloat converts a float64 using its shortest round-trip form.
func NewFromFloat(value float64) Decimal { return Decimal{} }

// NewFromFloat32 converts a float32 using its shortest round-trip form.
func NewFromFloat32(value float32) Decimal { return Decimal{} }

// NewFromFloatWithExponent converts a float64 rounded to 10^exp.
func NewFromFloatWithExponent(value float64, exp int32) Decimal { return Decimal{} }

// Float64 returns the nearest float64 and whether it is exact.
func (d Decimal) Float64() (f float64, exact bool) { return 0, false }

// InexactFloat64 returns the nearest float64.
func (d Decimal) InexactFloat64() float64 { return 0 }

// Add returns d + d2.
func (d Decimal) Add(d2 Decimal) Decimal { return d }

// Sub returns d - d2.
func (d Decimal) Sub(d2 Decimal) Decimal { return d }

// Mul returns d * d2.
func (d Decimal) Mul(d2 Decimal) Decimal { return d }

// Div returns d / d2.
func (d Decimal) Div(d2 Decimal) Decimal { return d }

// Round rounds d to places decimal places.
func (d Decimal) Round(places int32) Decimal { return d }

// IntPart returns the integer part of d.
func (d Decimal) IntPart() int64 { return 0 }

// String returns d in decimal notation.
func (d Decimal) String() string { return "" }
