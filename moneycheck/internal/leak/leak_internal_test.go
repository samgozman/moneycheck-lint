package leak

import (
	"fmt"
	"go/ast"
	"go/types"
	"testing"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

const leakSrc = `package p

import "math"

func use(...any) {}

func args(p, q float64, f32 float32, k int64, k32 int32, ch chan float64) {
	x := p * q
	y := p
	a := p
	b := a
	a = b
	s := 0.0
	s += p
	w := float64(k) / 100
	use(
		p,                    // a plain parameter
		1.5*2,                // constant arithmetic
		p*q,                  // arithmetic
		(p + q),              // in parentheses
		float64(f32),         // widening
		float64(p*q),         // a conversion keeps the arithmetic
		float64(k),           // an integer conversion
		x,                    // a local assigned arithmetic
		y,                    // a local assigned a plain value
		a,                    // locals assigned from each other
		s,                    // an op-assignment is arithmetic
		w,                    // a local assigned an exact quotient
		math.Max(p, q),       // a call result
		<-ch,                 // a receive
		float64(k)/100,       // an integer over a power of ten
		(float64(k))/1e2,     // the same, in parentheses
		math.Round(p*100)/100, // a rounded value over a power of ten
		float64(k)*0.01,      // multiplied, not divided
		p/100,                // a float with a fraction
		float64(k)/3,         // not a power of ten
		float64(k)/1e23,      // a power of ten float64 cannot hold
		math.Max(p, 1)/100,   // not a rounding call
		float64(p)/100,       // a float conversion of a float
		float64(k)/100+p,     // more arithmetic around it
	)
	use(float32(k32) / 100) // the float32 constructor's argument
}

const (
	tenth32 float32 = 0.1
	half32  float32 = 0.5
	tenth64 float64 = 0.1
	fifth64 float64 = 0.2
	price64 float64 = 1.5
	count   int64   = 250
	untyped         = 0.1
)

func consts(p float64, k int64, r float64) {
	sign := -float64(k)
	rounded := math.Round(p * 100)
	tuple, _ := math.Frexp(p)
	use(
		1.0/3,                   // untyped: converted once
		float64(7/2),            // untyped integer division
		untyped*100,             // an untyped constant
		price64*2,               // typed, but exact
		-price64,                // a negative typed constant
		float64(count*2)/100,    // typed integer arithmetic is exact
		float64(half32),         // a float32 constant exact in float64
		math.MaxInt8/100,        // a constant from another package
		float64(tenth32),        // float32 noise widened
		tenth64+fifth64,         // rounded typed arithmetic
		-(tenth64 + fifth64),    // the same, signed
		math.Abs(p*r),           // math.Abs keeps the error
		-(p * r),                // so does a sign
		-float64(k)/100,         // a signed whole number over 100
		sign/100,                // through a local
		rounded/100,             // a rounded local
		tuple/100,               // a tuple result is not known to be whole
	)
	use(float32(tenth64), float32(tenth32+tenth32)) // the float32 constructor's argument
}
`

func TestClassify_Constants(t *testing.T) {
	c := check(t, leakSrc, nil)
	fd := c.fn(t, "consts")
	tr := moneysrc.NewTracer(c.info, nil, fd.Body)
	want := []Kind{
		Clean, Clean, Clean, Clean, Clean, Clean, Clean, Clean,
		Widening, Arithmetic, Arithmetic, Arithmetic, Arithmetic,
		Clean, Clean, Clean, Arithmetic,
		Clean, Clean,
	}
	args := uses(fd.Body)
	if len(args) != len(want) {
		t.Fatalf("%d use() arguments, want %d", len(args), len(want))
	}
	for i, arg := range args {
		if got, culprit := Classify(c.info, tr, arg); got != want[i] || (culprit != nil) != (got != Clean) {
			t.Errorf("arg %d: Classify(%s) = %d, want %d", i, types.ExprString(arg), got, want[i])
		}
	}
}

func TestClassify(t *testing.T) {
	c := check(t, leakSrc, nil)
	fd := c.fn(t, "args")
	tr := moneysrc.NewTracer(c.info, nil, fd.Body)
	want := []Kind{
		Clean, Clean, Arithmetic, Arithmetic, Widening, Arithmetic, Clean,
		Arithmetic, Clean, Clean, Arithmetic, Clean, Clean, Clean,
		Clean, Clean, Clean,
		Arithmetic, Arithmetic, Arithmetic, Arithmetic, Arithmetic, Arithmetic, Arithmetic,
		Arithmetic,
	}
	args := uses(fd.Body)
	if len(args) != len(want) {
		t.Fatalf("%d use() arguments, want %d", len(args), len(want))
	}
	for i, arg := range args {
		if got, culprit := Classify(c.info, tr, arg); got != want[i] || (culprit != nil) != (got != Clean) {
			t.Errorf("arg %d: Classify(%s) = %d, want %d", i, types.ExprString(arg), got, want[i])
		}
	}
}

const findSrc = `package p

import (
	"fmt"
	"strconv"

	"github.com/shopspring/decimal"
)

func use(...any) {}

func calls(p, q float64, f32 float32, label string) {
	s := strconv.FormatFloat(p*q, 'f', -1, 64)
	t := label
	t = t
	u := label
	u = fmt.Sprint(float64(f32))
	use(
		decimal.NewFromFloat(p*q),
		decimal.NewFromFloat(p),
		decimal.RequireFromString(strconv.FormatFloat(p/100, 'f', -1, 64)),
		decimal.RequireFromString(strconv.FormatFloat(p, 'f', -1, 64)),
		decimal.RequireFromString(s),
		decimal.RequireFromString(t),
		decimal.RequireFromString(u),
		decimal.RequireFromString(label),
		decimal.NewFromInt(1),
		strconv.FormatFloat(p*q, 'f', -1, 64),
	)
}
`

func TestFind(t *testing.T) {
	c := check(t, findSrc, nil)
	fd := c.fn(t, "calls")
	tr := moneysrc.NewTracer(c.info, nil, fd.Body)
	want := []string{
		"NewFromFloat  1 p * q",
		"",
		"RequireFromString FormatFloat 1 p / 100",
		"",                                      // a plain float formatted
		"RequireFromString FormatFloat 1 p * q", // through a local
		"",                                      // a local of unknown origin, also assigned itself
		"RequireFromString Sprint 2 float64(f32)", // the later assignment of the local
		"", // a string of unknown origin
		"", // no float constructor
		"", // no decimal at all
	}
	args := uses(fd.Body)
	if len(args) != len(want) {
		t.Fatalf("%d use() arguments, want %d", len(args), len(want))
	}
	for i, arg := range args {
		got := ""
		if f, ok := Find(c.info, tr, arg.(*ast.CallExpr)); ok {
			via := ""
			if f.Via != nil {
				via = f.Via.Name()
			}
			got = fmt.Sprintf("%s %s %d %s", f.Fn.Name(), via, f.Kind, types.ExprString(f.Culprit))
		}
		if got != want[i] {
			t.Errorf("Find(%s) = %q, want %q", types.ExprString(arg), got, want[i])
		}
	}
}
