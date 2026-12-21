package moneysrc

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"strings"
	"testing"
)

const paySrc = `package pay

type Amount int64
type Price float64
type Box[T any] struct{ V T }

type Transfer struct {
	Amount float64
	Fee    float64
	Note   string
}

func (Transfer) Describe() string { return "" }

type Wrapper struct {
	Transfer
	Extra float64
}

type PtrWrapper struct{ *Transfer }

type Alias = Transfer

type AliasWrapper struct{ Alias }

var Total float64
`

const lookalikeSrc = `package lookalike

type Decimal struct{}

func (Decimal) InexactFloat64() float64 { return 0 }
`

const tracerSrc = `package p

import (
	"math"
	m2 "math"

	dec "github.com/shopspring/decimal"
	. "github.com/shopspring/decimal"

	"example.com/lookalike"
	"example.com/pay"
)

func use(...any) {}

var pkgFloat float64

func direct(d dec.Decimal, r rune) {
	use(d.InexactFloat64())               // plain call
	use(-d.InexactFloat64())              // unary minus
	use(+(d.InexactFloat64()))            // unary plus, parens
	use(d.InexactFloat64() * 2)           // left operand
	use(3 - d.InexactFloat64())           // right operand
	use(float32(d.InexactFloat64()))      // float conversion
	use(math.Abs(d.InexactFloat64()))     // math.Abs
	use(m2.Abs(d.InexactFloat64()))       // aliased math
	use(Decimal.InexactFloat64(d))        // method expression, dot import
	use(int64(d.InexactFloat64()))        // integer conversion ends the float
	use(math.Max(d.InexactFloat64(), 1))  // only Abs passes through
	use(math.Sqrt(d.InexactFloat64()))    // only Abs passes through
	use(math.Round(d.InexactFloat64()))   // rounding is not pass-through
	use(d.InexactFloat64() > 1)           // comparison
	use(!(d.InexactFloat64() > 1))        // logical not
	use(d.IntPart())                      // not a to-float method
	use(lookalike.Decimal{}.InexactFloat64()) // same method name, other package
	use(2.5)                              // constant
	use(string(r))                        // non-numeric conversion
}

func tuple(d dec.Decimal) {
	f, _ := d.Float64()
	g, exact := d.Float64()
	var h, ok = d.Float64()
	use(f, g, exact, h, ok)
}

func reuse(d dec.Decimal) {
	x := 1.0
	x, y := d.Float64()
	use(x, y)
}

func reassign(d dec.Decimal) {
	x := 1.0
	x = d.InexactFloat64()
	y := 2.0
	y = 3.0
	use(x, y)
}

func traced(d dec.Decimal) {
	a := d.InexactFloat64()
	b := a * 100
	var c float64 = -b
	use(a, b, c)
}

func rounding(d dec.Decimal, n float64) {
	a := d.InexactFloat64() * 100
	a = math.Round(a)
	b := math.Round(n)
	b = d.InexactFloat64()
	c, _ := d.Float64()
	c = (math.Floor(c))
	use(a, b, c)
}

func roundedMoney(p pay.Price, cond bool, d dec.Decimal) {
	a := float64(p)
	a = math.Round(a)
	b := float64(p)
	if cond {
		b = math.Round(b)
	}
	f := d.InexactFloat64()
	f = math.Round(f)
	g := d.InexactFloat64()
	switch {
	case cond:
		g = math.Round(g)
		use(a, b, f, g)
	}
	use(g)
}

func namedLit(d dec.Decimal) {
	_ = func() (f float64) {
		f = d.InexactFloat64()
		use(f)
		return
	}
}

func whole(p float64, k int64, d dec.Decimal) {
	a := float64(k)
	b := a
	if p > 0 {
		b = p
	}
	c, _ := d.Float64()
	e := math.Round(p)
	cyc := float64(k)
	cyc = -cyc
	var none float64
	use(
		2.0, 2.5, float64(k), -float64(k), +(float64(int32(k))), float32(float64(k)),
		math.Round(p), math.Abs(float64(k)), m2.Floor(p), a, e, cyc,
		p, float64(p), math.Abs(p), math.Max(p, 1), b, c, none, p*2, !(p > 0), k,
	)
}

func commaOK(m map[string]float64, v any, ch chan float64) {
	a, ok := m["k"]
	b, ok2 := v.(float64)
	c, ok3 := <-ch
	var e, f float64
	use(a, ok, b, ok2, c, ok3, e, f)
}

func cycle(p float64, d dec.Decimal) {
	a := p
	b := a
	a = b
	use(a, b)

	c := p
	e := c
	c = e
	c = d.InexactFloat64()
	use(c, e)
}

func unknown(p float64, d dec.Decimal) (res float64) {
	p = d.InexactFloat64()
	res = d.InexactFloat64()
	pkgFloat = d.InexactFloat64()
	var arr [1]float64
	arr[0] = d.InexactFloat64()
	use(p, res, pkgFloat, arr[0])
	return res
}

func opAssign(d dec.Decimal) {
	sum := 0.0
	sum += d.InexactFloat64()
	scaled := 1.0
	scaled *= 100
	cnt := 0
	cnt++
	cnt <<= 1
	cnt--
	use(sum, scaled, sum*2, cnt)
}

func order(d dec.Decimal) {
	x := 1.0
	use(x) // the assignment below comes after this use
	x = d.InexactFloat64()
	use(x)
	y := x
	x = 2.0
	use(y)
}

func closure(d dec.Decimal) func() {
	outer := d.InexactFloat64()
	var late float64
	set := func() { late = d.InexactFloat64() }
	set()
	use(outer, late)
	return func() {
		inner := d.InexactFloat64()
		use(outer, inner)
	}
}

func money(a pay.Amount, pr pay.Price, t pay.Transfer, pt *pay.Transfer, w pay.Wrapper,
	pw pay.PtrWrapper, al pay.Alias, aw pay.AliasWrapper, bx pay.Box[float64], pwr *pay.Wrapper, cnt float64, n int, err error) {
	use(a)              // configured type
	use(float64(a))     // through a float conversion
	use(int32(a))       // integer conversion keeps a configured value
	use(float64(a) * 1.5)
	use(pr)
	use(&pr)            // pointer to a configured type
	use(pay.Price(cnt)) // conversion to a configured type
	use(t.Amount)       // configured field
	use(pt.Amount)      // through a pointer
	use(w.Amount)       // promoted
	use(pw.Amount)      // promoted through an embedded pointer
	use(al.Amount)      // receiver is an alias
	use(aw.Amount)      // promoted through an embedded alias
	use(pwr.Amount)     // promoted, receiver is a pointer
	use(bx)             // generic instance of a configured type
	use(t.Fee)          // field not configured
	use(w.Extra)        // field of a type that is not configured
	use(t.Note)
	use(t.Describe)     // method value
	use(pay.Total)      // package variable
	use(cnt)            // float of unknown origin
	use(n)
	use(err)            // a predeclared named type
}

func unconverted(pr pay.Price, t pay.Transfer, a, other pay.Amount, n int64) {
	fee := t.Amount
	scaled := pr * 2
	sum := a + other
	use(pr * 2)       // an arithmetic result, though it is a Price
	use(-pr)          // sign
	use(fee)          // through a local
	use(scaled)       // a local of a configured type matches by type
	use(float32(fee)) // a float conversion
	use(m2.Abs(fee))  // math.Abs
	use(int64(fee))   // an integer conversion
	use(float64(pr))  // a float conversion that only renames the type
	use(-(pr * 2))    // a signed arithmetic result
	use(a + other)    // integer arithmetic is exact: still money
	use(int64(a) * n) // through integer arithmetic
	use(sum)          // a local holding integer arithmetic
}

func ratio(d, e dec.Decimal, a, b pay.Amount, pr pay.Price, amount, total float64, n float64) {
	share := a / b
	growth := pr
	growth /= pr
	use(a / b)                                   // a ratio, though Go types it as an Amount
	use(float64(a) / float64(b))                 // through conversions
	use(d.InexactFloat64() / e.InexactFloat64()) // two decimal floats
	use(share)                                   // a local of type Amount is money by its type
	use(amount / total)                          // two names
	use(a / 2)                                   // money by a plain number
	use(float64(pr) / n)                         // by a value of unknown origin
	use(n / float64(pr))                         // anything by money is no money
	use(growth)                                  // growth := pr still reaches it
}

func arith(rate float32, amount float64, n int64) {
	r := float64(rate)
	use(rate)            // matches the arithmetic pattern only
	use(float64(rate))   // a widening: looked through for Arith only
	use(r)               // through a widening local
	use(amount)          // matches both: Named's
	use(float32(amount)) // Named stops at the conversion
	use(n)               // matches neither
}

const feeConst = 2.0

func names(t pay.Transfer, amount float64, priceLabel string, fee int, rate float64, feeFn func() float64) {
	local := amount
	use(amount)        // numeric identifier
	use(t.Fee)         // selector
	use(fee)           // integers count
	use(amount * rate) // through arithmetic
	use(local)         // through a local
	use(pay.Total)     // qualified identifier
	use(priceLabel)    // not numeric
	use(rate)          // name does not match
	use(feeFn)         // not numeric
	use(feeFn())       // a call is not a name
	use(feeConst)      // constants are exact
}
`

const moneyPattern = `(?i)amount|price|fee|total`

func tracerFixture(t *testing.T) *checked {
	t.Helper()
	return check(t, tracerSrc, map[string]string{
		"example.com/pay":       paySrc,
		"example.com/lookalike": lookalikeSrc,
	})
}

func configuredMatcher(t *testing.T) *Matcher {
	t.Helper()
	m, err := NewMatcher(Config{
		Types:  []string{"example.com/pay.Amount", "example.com/pay.Price", "example.com/pay.Box"},
		Fields: []string{"example.com/pay.Transfer.Amount"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func namesMatcher(t *testing.T) *Matcher {
	t.Helper()
	m, err := NewMatcher(Config{Names: regexp.MustCompile(moneyPattern)})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// expect runs query over the use(...) arguments under node and compares.
func expect(t *testing.T, c *checked, label string, node ast.Node, query func(ast.Expr) bool, want []bool) {
	t.Helper()
	args := uses(node)
	if len(args) != len(want) {
		t.Fatalf("%s: %d use() arguments, want %d", label, len(args), len(want))
	}
	for i, arg := range args {
		if got := query(arg); got != want[i] {
			t.Errorf("%s: arg %d %s = %v, want %v", label, i, types.ExprString(arg), got, want[i])
		}
	}
}

func TestFromDecimal(t *testing.T) {
	c := tracerFixture(t)
	tests := []struct {
		fn   string
		want []bool
	}{
		{"direct", []bool{true, true, true, true, true, true, true, true, true,
			false, false, false, false, false, false, false, false, false, false}},
		{"tuple", []bool{true, true, false, true, false}},
		{"reuse", []bool{true, false}},
		{"rounding", []bool{false, true, false}},
		{"reassign", []bool{true, false}},
		{"traced", []bool{true, true, true}},
		{"commaOK", []bool{false, false, false, false, false, false, false, false}},
		// e := c comes before c = d.InexactFloat64(), so only c is traced.
		{"cycle", []bool{false, false, true, false}},
		// Params, named results, package variables and elements are not
		// traced.
		{"unknown", []bool{false, false, false, false}},
		// sum += d.InexactFloat64() assigns sum + d.InexactFloat64().
		{"opAssign", []bool{true, false, true, false}},
		// Only the assignments written before a use reach it.
		{"order", []bool{false, true, true}},
	}
	for _, tt := range tests {
		fd := c.fn(t, tt.fn)
		tr := NewTracer(c.info, nil, fd.Body)
		expect(t, c, tt.fn, fd.Body, tr.FromDecimal, tt.want)
	}
}

func TestDecimalUnchanged(t *testing.T) {
	c := tracerFixture(t)
	tests := []struct {
		fn   string
		want []bool
	}{
		// Like FromDecimal, except that arithmetic (d*2, 3-d) stops the trace.
		{"direct", []bool{true, true, true, false, false, true, true, true, true,
			false, false, false, false, false, false, false, false, false, false}},
		{"tuple", []bool{true, true, false, true, false}},
		// b := a * 100 is a scaling, which is followed, and c := -b too.
		{"traced", []bool{true, true, true}},
		{"cycle", []bool{false, false, true, false}},
		// sum += d.InexactFloat64() is arithmetic: the sum is a new value.
		{"opAssign", []bool{false, false, false, false}},
	}
	for _, tt := range tests {
		fd := c.fn(t, tt.fn)
		tr := NewTracer(c.info, nil, fd.Body)
		query := func(e ast.Expr) bool {
			m, ok := tr.DecimalUnchanged(e)
			if ok && (m.Signal != Decimal || m.Expr == nil) {
				t.Errorf("%s: DecimalUnchanged(%s) = %+v", tt.fn, types.ExprString(e), m)
			}
			return ok
		}
		expect(t, c, tt.fn, fd.Body, query, tt.want)
	}
}

func TestFromDecimal_ClosureIsItsOwnScope(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "closure")
	var lits []*ast.FuncLit
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			lits = append(lits, lit)
		}
		return true
	})
	if len(lits) != 2 {
		t.Fatalf("found %d func literals, want 2", len(lits))
	}
	outerArgs := uses(fd.Body)[:2] // outer, late
	innerLit := lits[1]

	outer := NewTracer(c.info, nil, fd.Body)
	// late is assigned only inside the setter closure, which the outer
	// tracer does not enter.
	for i, want := range []bool{true, false} {
		if got := outer.FromDecimal(outerArgs[i]); got != want {
			t.Errorf("outer tracer, %s = %v, want %v", types.ExprString(outerArgs[i]), got, want)
		}
	}
	// The outer tracer never recorded the closure's own local.
	innerArgs := uses(innerLit.Body)
	if outer.FromDecimal(innerArgs[1]) {
		t.Error("outer tracer traced a variable declared inside a closure")
	}

	// Inside the closure, the captured outer local has unknown origin.
	inner := NewTracer(c.info, nil, innerLit.Body)
	expect(t, c, "closure", innerLit.Body, inner.FromDecimal, []bool{false, true})
}

func TestMoney_Configured(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "money")
	tr := NewTracer(c.info, configuredMatcher(t), fd.Body)
	expect(t, c, "money", fd.Body, tr.Money, []bool{
		true, true, true, true, true, true, true, true,
		true, true, true, true, true, true, true,
		false, false, false, false, false, false, false, false,
	})

	// Without configuration, none of it is money.
	bare := NewTracer(c.info, nil, fd.Body)
	expect(t, c, "money/unconfigured", fd.Body, bare.Money, make([]bool, 23))

	// Money includes decimal-derived values.
	dd := c.fn(t, "traced")
	expect(t, c, "traced", dd.Body, NewTracer(c.info, configuredMatcher(t), dd.Body).Money, []bool{true, true, true})
}

// A rounding on every path to the use ends a decimal float and a fraction
// to truncate, but rounded money is still money. A rounding in a branch the
// use is not in ends nothing.
func TestRoundedMoney(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "roundedMoney")
	tr := NewTracer(c.info, configuredMatcher(t), fd.Body)
	expect(t, c, "money", fd.Body, tr.Money, []bool{true, true, false, false, true})
	expect(t, c, "fraction", fd.Body, func(e ast.Expr) bool {
		_, ok := tr.FindFraction(e, Decimal|Configured)
		return ok
	}, []bool{false, true, false, false, true})
	expect(t, c, "whole", fd.Body, tr.Whole, []bool{true, false, true, true, false})
}

func TestFindFraction(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "money")
	tr := NewTracer(c.info, configuredMatcher(t), fd.Body)
	fraction := func(e ast.Expr) bool {
		_, ok := tr.FindFraction(e, Decimal|Configured|Named)
		return ok
	}
	// Like Money, except that int32(a) stops the trace and only a float
	// source counts: the integer Amount, a pointer and a struct do not.
	expect(t, c, "money", fd.Body, fraction, []bool{
		false, false, false, false, true, false, true, true,
		true, true, true, true, true, true, false,
		false, false, false, false, false, false, false, false,
	})

	// Named is dropped without a pattern, and followed with one.
	nd := c.fn(t, "names")
	bare := NewTracer(c.info, nil, nd.Body)
	expect(t, c, "names/off", nd.Body, func(e ast.Expr) bool {
		_, ok := bare.FindFraction(e, Named)
		return ok
	}, make([]bool, 11))
	named := NewTracer(c.info, namesMatcher(t), nd.Body)
	// fee is an integer.
	expect(t, c, "names", nd.Body, func(e ast.Expr) bool {
		_, ok := named.FindFraction(e, Named)
		return ok
	}, []bool{true, true, false, true, true, true, false, false, false, false, false})
}

func TestFindUnconverted(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "money")
	tr := NewTracer(c.info, configuredMatcher(t), fd.Body)
	unconverted := func(e ast.Expr) bool {
		_, ok := tr.FindUnconverted(e, Configured)
		return ok
	}
	// Like Money, except that float64(a) * 1.5 stops the trace; float64(a)
	// of an integer is exact and does not.
	expect(t, c, "money", fd.Body, unconverted, []bool{
		true, true, true, false, true, true, true, true,
		true, true, true, true, true, true, true,
		false, false, false, false, false, false, false, false,
	})

	ud := c.fn(t, "unconverted")
	utr := NewTracer(c.info, configuredMatcher(t), ud.Body)
	expect(t, c, "unconverted", ud.Body, func(e ast.Expr) bool {
		_, ok := utr.FindUnconverted(e, Configured)
		return ok
	}, []bool{false, true, true, true, false, true, true, true, false, true, true, true})

	// Named is dropped without a pattern, and followed with one.
	nd := c.fn(t, "names")
	bare := NewTracer(c.info, nil, nd.Body)
	expect(t, c, "names/off", nd.Body, func(e ast.Expr) bool {
		_, ok := bare.FindUnconverted(e, Named)
		return ok
	}, make([]bool, 11))
	named := NewTracer(c.info, namesMatcher(t), nd.Body)
	expect(t, c, "names", nd.Body, func(e ast.Expr) bool {
		_, ok := named.FindUnconverted(e, Named)
		return ok
	}, []bool{true, true, true, false, true, true, false, false, false, false, false})
}

// Money divided by money is a ratio, not money; divided by anything else it
// still is.
func TestMoney_Ratio(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "ratio")
	m, err := NewMatcher(Config{
		Types: []string{"example.com/pay.Amount", "example.com/pay.Price"},
		Names: regexp.MustCompile(moneyPattern),
	})
	if err != nil {
		t.Fatal(err)
	}
	tr := NewTracer(c.info, m, fd.Body)
	expect(t, c, "ratio", fd.Body, tr.Money, []bool{
		false, false, false, true, false,
		true, true, false, true,
	})
	expect(t, c, "ratio/Ratio", fd.Body, tr.Ratio, []bool{
		true, true, true, false, true,
		false, false, true, false,
	})
	// Without the pattern, amount / total is no ratio, and neither is money.
	bare := NewTracer(c.info, configuredMatcher(t), fd.Body)
	expect(t, c, "ratio/unnamed", fd.Body, bare.Ratio, []bool{
		true, true, true, false, false,
		false, false, true, false,
	})
}

// An arithmetic-only name is found only for Arith, and a trace for it looks
// through float conversions; a name both patterns match is Named's.
func TestFindUnconverted_Arith(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "arith")
	m, err := NewMatcher(Config{Names: regexp.MustCompile(`amount`), ArithNames: regexp.MustCompile(`rate|amount`)})
	if err != nil {
		t.Fatal(err)
	}
	tr := NewTracer(c.info, m, fd.Body)
	query := func(s Signal) func(ast.Expr) bool {
		return func(e ast.Expr) bool { _, ok := tr.FindUnconverted(e, s); return ok }
	}
	expect(t, c, "arith/Arith", fd.Body, query(Arith), []bool{true, true, true, false, false, false})
	expect(t, c, "arith/Named", fd.Body, query(Named), []bool{false, false, false, true, false, false})
	expect(t, c, "arith/both", fd.Body, query(Named|Arith), []bool{true, true, true, true, false, false})

	// Without the main pattern, amount is arithmetic-only too; without the
	// arithmetic pattern, Arith finds nothing.
	only, err := NewMatcher(Config{ArithNames: regexp.MustCompile(`rate|amount`)})
	if err != nil {
		t.Fatal(err)
	}
	tr = NewTracer(c.info, only, fd.Body)
	expect(t, c, "arith/only", fd.Body, query(Named|Arith), []bool{true, true, true, true, true, false})
	tr = NewTracer(c.info, namesMatcher(t), fd.Body)
	expect(t, c, "arith/off", fd.Body, query(Arith), make([]bool, 6))
}

func TestMoney_Names(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "names")
	tr := NewTracer(c.info, namesMatcher(t), fd.Body)
	expect(t, c, "names", fd.Body, tr.Money, []bool{
		true, true, true, true, true, true,
		false, false, false, false, false,
	})

	// The pattern is the only thing that makes these money.
	bare := NewTracer(c.info, nil, fd.Body)
	expect(t, c, "names/off", fd.Body, bare.Money, make([]bool, 11))
}

func TestFind_ReportsTheSource(t *testing.T) {
	c := tracerFixture(t)
	tests := []struct {
		fn      string
		m       *Matcher
		arg     int
		signals Signal
		want    Match
	}{
		{"direct", nil, 0, Decimal, Match{Signal: Decimal, Name: "InexactFloat64"}},
		{"tuple", nil, 0, Decimal, Match{Signal: Decimal, Name: "Float64"}},
		{"money", configuredMatcher(t), 0, Configured, Match{Signal: Configured, Name: "example.com/pay.Amount"}},
		{"money", configuredMatcher(t), 10, Configured, Match{Signal: Configured, Name: "example.com/pay.Transfer.Amount"}},
		{"money", configuredMatcher(t), 14, Configured, Match{Signal: Configured, Name: "example.com/pay.Box"}},
		{"names", namesMatcher(t), 1, Named, Match{Signal: Named, Name: "Fee"}},
		{"names", namesMatcher(t), 4, Named, Match{Signal: Named, Name: "amount"}},
	}
	for _, tt := range tests {
		fd := c.fn(t, tt.fn)
		arg := uses(fd.Body)[tt.arg]
		got, ok := NewTracer(c.info, tt.m, fd.Body).Find(arg, tt.signals)
		if !ok || got.Signal != tt.want.Signal || got.Name != tt.want.Name || got.Expr == nil {
			t.Errorf("Find(%s, %d) = %+v, %v; want %+v", types.ExprString(arg), tt.signals, got, ok, tt.want)
		}
	}
}

func TestFind_SignalsAreSeparate(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "money")
	args := uses(fd.Body)
	full, err := NewMatcher(Config{
		Types: []string{"example.com/pay.Amount"},
		Names: regexp.MustCompile(moneyPattern),
	})
	if err != nil {
		t.Fatal(err)
	}
	tr := NewTracer(c.info, full, fd.Body)

	// A configured-type value is not a decimal value.
	if tr.FromDecimal(args[0]) {
		t.Error("FromDecimal matched a configured type")
	}
	// t.Amount matches the name pattern but not the configured fields.
	if _, ok := tr.Find(args[7], Configured); ok {
		t.Error("Find(Configured) matched by name")
	}
	if m, ok := tr.Find(args[7], Named); !ok || m.Name != "Amount" {
		t.Errorf("Find(Named) = %+v, %v; want Amount", m, ok)
	}
	// Named is a no-op without a pattern.
	bare := NewTracer(c.info, nil, fd.Body)
	if _, ok := bare.Find(args[7], Named); ok {
		t.Error("Find(Named) matched without a pattern")
	}
}

func TestFromDecimal_DepthLimit(t *testing.T) {
	// A chain x0 := d.InexactFloat64(); x1 := x0; ... is followed up to
	// maxDepth hops and treated as unknown past it.
	var b strings.Builder
	b.WriteString("package p\n\nimport \"github.com/shopspring/decimal\"\n\nfunc use(...any) {}\n\nfunc chain(d decimal.Decimal) {\n")
	b.WriteString("\tx0 := d.InexactFloat64()\n")
	for i := 1; i <= maxDepth; i++ {
		fmt.Fprintf(&b, "\tx%d := x%d\n", i, i-1)
	}
	fmt.Fprintf(&b, "\tuse(x%d, x%d)\n}\n", maxDepth-1, maxDepth)
	c := check(t, b.String(), nil)
	fd := c.fn(t, "chain")
	expect(t, c, "chain", fd.Body, NewTracer(c.info, nil, fd.Body).FromDecimal, []bool{true, false})
}

func TestAssignments(t *testing.T) {
	c := tracerFixture(t)
	tests := []struct {
		fn   string
		arg  int
		want []string
	}{
		{"reassign", 0, []string{"1.0", "d.InexactFloat64()"}},
		{"traced", 1, []string{"a * 100"}},
		{"traced", 2, []string{"-b"}}, // var declaration with a value
		{"tuple", 0, nil},             // only a result of a multi-value call
		{"unknown", 0, nil},           // a parameter
		{"unknown", 2, nil},           // a package variable
		{"unknown", 3, nil},           // not an identifier
		{"commaOK", 6, nil},           // declared without a value
		{"opAssign", 0, []string{"0.0", "sum + d.InexactFloat64()"}},
		{"opAssign", 3, []string{"0", "cnt + 1", "cnt << 1", "cnt - 1"}}, // cnt++ assigns cnt + 1
		{"order", 0, []string{"1.0"}},
		{"rounding", 0, []string{"math.Round(a)"}}, // rounded last: earlier ones are dropped
		{"rounding", 1, []string{"math.Round(n)", "d.InexactFloat64()"}},
		{"rounding", 2, []string{"(math.Floor(c))"}}, // a tuple before the rounding is dropped too
		{"order", 1, []string{"1.0", "d.InexactFloat64()"}},
	}
	for _, tt := range tests {
		fd := c.fn(t, tt.fn)
		arg := uses(fd.Body)[tt.arg]
		var got []string
		for _, e := range NewTracer(c.info, nil, fd.Body).Assignments(arg) {
			got = append(got, types.ExprString(e))
		}
		if strings.Join(got, "|") != strings.Join(tt.want, "|") {
			t.Errorf("%s: Assignments(%s) = %q, want %q", tt.fn, types.ExprString(arg), got, tt.want)
		}
	}
}

func TestTypeOf_OpAssign(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "opAssign")
	tr := NewTracer(c.info, nil, fd.Body)
	args := uses(fd.Body)
	for i, want := range map[int]string{0: "float64", 3: "int"} {
		as := tr.Assignments(args[i])
		synth := as[len(as)-1]
		if got := tr.TypeOf(synth); got == nil || got.String() != want {
			t.Errorf("TypeOf(%s) = %v, want %s", types.ExprString(synth), got, want)
		}
		if c.info.TypeOf(synth) != nil {
			t.Errorf("the made-up %s leaked into types.Info", types.ExprString(synth))
		}
		if _, ok := tr.Node(synth).(ast.Stmt); !ok {
			t.Errorf("Node(%s) = %T, want the statement it stands for", types.ExprString(synth), tr.Node(synth))
		}
	}
	// A real expression is typed by types.Info, and written where it is.
	if tr.Node(args[2]) != args[2] {
		t.Errorf("Node(%s) is not the expression itself", types.ExprString(args[2]))
	}
	if got := tr.TypeOf(args[2]); got == nil || got.String() != "float64" {
		t.Errorf("TypeOf(%s) = %v, want float64", types.ExprString(args[2]), got)
	}
}

func TestNewFuncTracer_NamedResults(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "unknown")
	// Through the body alone, the named result res is not a local.
	expect(t, c, "unknown body", fd.Body, NewTracer(c.info, nil, fd.Body).FromDecimal,
		[]bool{false, false, false, false})
	// With the function, it is traced like one; the parameter p is still
	// unknown.
	expect(t, c, "unknown func", fd.Body, NewFuncTracer(c.info, nil, fd).FromDecimal,
		[]bool{false, true, false, false})

	var lit *ast.FuncLit
	ast.Inspect(c.fn(t, "namedLit"), func(n ast.Node) bool {
		if l, ok := n.(*ast.FuncLit); ok {
			lit = l
		}
		return true
	})
	expect(t, c, "namedLit", lit.Body, NewFuncTracer(c.info, nil, lit).FromDecimal, []bool{true})
}

func TestNewFuncTracer_NotAFunction(t *testing.T) {
	tr := NewFuncTracer(&types.Info{}, nil, &ast.GenDecl{})
	if tr.FromDecimal(&ast.Ident{Name: "x"}) {
		t.Error("a tracer without a function traced something")
	}
}

func TestWhole(t *testing.T) {
	c := tracerFixture(t)
	fd := c.fn(t, "whole")
	tr := NewTracer(c.info, nil, fd.Body)
	expect(t, c, "whole", fd.Body, tr.Whole, []bool{
		true, false, true, true, true, true,
		true, true, true, true, true, false,
		false, false, false, false, false, false, false, false, false, true,
	})
}

func TestWhole_DepthLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("package p\n\nfunc use(...any) {}\n\nfunc chain(k int64) {\n")
	b.WriteString("\tx0 := float64(k)\n")
	for i := 1; i <= maxDepth; i++ {
		fmt.Fprintf(&b, "\tx%d := x%d\n", i, i-1)
	}
	fmt.Fprintf(&b, "\tuse(x%d, x%d)\n}\n", maxDepth/2-1, maxDepth)
	c := check(t, b.String(), nil)
	fd := c.fn(t, "chain")
	expect(t, c, "chain", fd.Body, NewTracer(c.info, nil, fd.Body).Whole, []bool{true, false})
}

func TestNewTracer_NilBody(t *testing.T) {
	tr := NewTracer(&types.Info{}, nil, nil)
	if tr.FromDecimal(&ast.Ident{Name: "x"}) {
		t.Error("a tracer without a body traced something")
	}
}
