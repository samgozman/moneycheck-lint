package floatexpr

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"
)

func TestIsFloatIsInteger(t *testing.T) {
	money := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Price", nil), types.Typ[types.Float64], nil)
	count := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Count", nil), types.Typ[types.Int32], nil)
	tests := []struct {
		name         string
		typ          types.Type
		float, integ bool
	}{
		{"float64", types.Typ[types.Float64], true, false},
		{"float32", types.Typ[types.Float32], true, false},
		{"untyped float", types.Typ[types.UntypedFloat], true, false},
		{"named float", money, true, false},
		{"int", types.Typ[types.Int], false, true},
		{"uint8", types.Typ[types.Uint8], false, true},
		{"named int", count, false, true},
		{"string", types.Typ[types.String], false, false},
		{"complex", types.Typ[types.Complex128], false, false},
		{"struct", types.NewStruct(nil, nil), false, false},
		{"nil", nil, false, false},
	}
	for _, tt := range tests {
		if got := IsFloat(tt.typ); got != tt.float {
			t.Errorf("IsFloat(%s) = %v, want %v", tt.name, got, tt.float)
		}
		if got := IsInteger(tt.typ); got != tt.integ {
			t.Errorf("IsInteger(%s) = %v, want %v", tt.name, got, tt.integ)
		}
	}
}

func TestIsArith(t *testing.T) {
	for _, op := range []token.Token{token.ADD, token.SUB, token.MUL, token.QUO} {
		if !IsArith(op) {
			t.Errorf("IsArith(%s) = false", op)
		}
	}
	for _, op := range []token.Token{token.REM, token.LSS, token.EQL, token.AND, token.LAND, token.SHL, token.ADD_ASSIGN} {
		if IsArith(op) {
			t.Errorf("IsArith(%s) = true", op)
		}
	}
}

const mymathSrc = `package mymath

func Round(x float64) float64 { return x }
`

const exprSrc = `package p

import (
	"math"
	m "math"
	. "math"

	"example.com/mymath"
)

func use(...any) {}

const hundred = 100

var v = 100

func powers(x float64) {
	use(10, 100, 1e2, 1000.0, hundred, float64(100), 1e20, int64(1000000))
	use(0, 1, 50, 10.5, -100, 110, 1e-2, 0.1, "100", true, v, x)
}

func scaled(x, y float64) {
	use(x*100, 100*x, (x * 1e2), x*hundred)
	use(x*50, x+100, x/100, x*y, x, x*10.5)
}

func rounding(x float64, g func(float64) float64) {
	use(math.Round(x*100), m.Floor((x * 1e2)), Ceil(x*10), math.RoundToEven(100*x), math.Trunc(x*1000))
	use(math.Abs(x*100), mymath.Round(x*100), math.Round(x), math.Max(x*100, 1), g(x*100), x*100, (math.Round(x*100)))
}

type Price float64

func retyped(p Price, x float64, f32 float32, n int64) {
	use(float64(p), Price(x), float64(x), (float64)(p))
	use(float32(p), float64(f32), float64(n), Price(n), math.Abs(x), int64(n), use)
}
`

func exprFixture(t *testing.T) *checked {
	t.Helper()
	return check(t, exprSrc, map[string]string{"example.com/mymath": mymathSrc})
}

func TestPowerOfTen(t *testing.T) {
	c := exprFixture(t)
	args := uses(c.fn(t, "powers"))
	wantN := []int{1, 2, 2, 3, 2, 2, 20, 6}
	for i, arg := range args {
		n, ok := PowerOfTen(c.info, arg)
		if i < len(wantN) {
			if !ok || n != wantN[i] {
				t.Errorf("PowerOfTen(%s) = %d, %v; want %d, true", types.ExprString(arg), n, ok, wantN[i])
			}
		} else if ok {
			t.Errorf("PowerOfTen(%s) = %d, true; want false", types.ExprString(arg), n)
		}
	}
	if len(args) != len(wantN)+12 {
		t.Fatalf("got %d arguments", len(args))
	}
}

func TestScaled(t *testing.T) {
	c := exprFixture(t)
	args := uses(c.fn(t, "scaled"))
	if len(args) != 10 {
		t.Fatalf("got %d arguments", len(args))
	}
	for i, arg := range args {
		x, ok := Scaled(c.info, arg)
		if i < 4 {
			if id, isID := x.(*ast.Ident); !ok || !isID || id.Name != "x" {
				t.Errorf("Scaled(%s) = %v, %v; want x, true", types.ExprString(arg), x, ok)
			}
		} else if ok {
			t.Errorf("Scaled(%s) = %v, true; want false", types.ExprString(arg), x)
		}
	}
}

func TestIsRoundedAndRoundedScale(t *testing.T) {
	c := exprFixture(t)
	args := uses(c.fn(t, "rounding"))
	tests := []struct {
		math    string // MathFunc
		rounded bool   // IsRounded
		scale   bool   // RoundedScale
	}{
		{"Round", true, true},
		{"Floor", true, true}, // aliased import, parenthesised argument
		{"Ceil", true, true},  // dot import
		{"RoundToEven", true, true},
		{"Trunc", true, true},
		{"Abs", false, false},
		{"", false, false},     // a Round outside the standard library
		{"Round", true, false}, // nothing to scale
		{"Max", false, false},
		{"", false, false}, // a func value
		{"", false, false}, // not a call
		{"Round", true, true},
	}
	if len(args) != len(tests) {
		t.Fatalf("got %d arguments, want %d", len(args), len(tests))
	}
	for i, tt := range tests {
		arg := args[i]
		if call, ok := ast.Unparen(arg).(*ast.CallExpr); ok {
			if got := MathFunc(c.info, call); got != tt.math {
				t.Errorf("MathFunc(%s) = %q, want %q", types.ExprString(arg), got, tt.math)
			}
			if got := IsRounded(c.info, call); got != tt.rounded {
				t.Errorf("IsRounded(%s) = %v, want %v", types.ExprString(arg), got, tt.rounded)
			}
		}
		scaled, ok := RoundedScale(c.info, arg)
		if ok != tt.scale {
			t.Errorf("RoundedScale(%s) = %v, want %v", types.ExprString(arg), ok, tt.scale)
		}
		if ok {
			if _, isScaled := Scaled(c.info, scaled); !isScaled || scaled != ast.Unparen(scaled) {
				t.Errorf("RoundedScale(%s) returned %s, want the bare scaling", types.ExprString(arg), types.ExprString(scaled))
			}
		}
	}
}

func TestRetyped(t *testing.T) {
	c := exprFixture(t)
	args := uses(c.fn(t, "retyped"))
	if len(args) != 11 {
		t.Fatalf("got %d arguments", len(args))
	}
	for i, arg := range args {
		call, ok := arg.(*ast.CallExpr)
		if !ok {
			continue // use itself, a function value
		}
		if got, want := Retyped(c.info, call), i < 4; got != want {
			t.Errorf("Retyped(%s) = %v, want %v", types.ExprString(arg), got, want)
		}
	}
}

const genericSrc = `package g

type Float interface{ ~float32 | ~float64 }

type Nested interface{ Float }

type Empty interface{}

func use(...any) {}

func typeParams[
	A ~float64,
	B Float,
	C ~float32,
	D Nested,
	E ~int | ~int64 | ~uint8,
	F ~int | ~float64,
	G ~[]byte | ~float64,
	H interface{ Empty; ~float64 },
	I any,
](a A, b B, c C, d D, e E, f F, g G, h H, i I) {
	use(a, b, c, d, e, f, g, h, i)
	use(float64(a), float32(a), float64(b), float32(c), float64(d))
}
`

func TestTypeParams(t *testing.T) {
	c := check(t, genericSrc, nil)
	fd := c.fn(t, "typeParams")
	args := uses(fd)
	tests := []struct {
		float, integ bool
		kind         types.BasicKind // 0: no single kind
	}{
		{true, false, types.Float64}, // ~float64
		{true, false, 0},             // ~float32 | ~float64
		{true, false, types.Float32}, // ~float32
		{true, false, 0},             // through an embedded constraint
		{false, true, 0},             // integers only
		{false, false, 0},            // integers and floats
		{false, false, 0},            // a term that is not a basic type
		{false, false, 0},            // an embedded interface without terms
		{false, false, 0},            // any
	}
	for i, tt := range tests {
		typ := c.info.TypeOf(args[i])
		if got := IsFloat(typ); got != tt.float {
			t.Errorf("IsFloat(%s) = %v, want %v", typ, got, tt.float)
		}
		if got := IsInteger(typ); got != tt.integ {
			t.Errorf("IsInteger(%s) = %v, want %v", typ, got, tt.integ)
		}
		if got, ok := Kind(typ); got != tt.kind || ok != (tt.kind != 0) {
			t.Errorf("Kind(%s) = %v, %v, want %v", typ, got, ok, tt.kind)
		}
	}
	// A conversion between a type parameter and the one kind all its types
	// share only renames the type.
	for i, want := range []bool{true, false, false, true, false} {
		call := args[len(tests)+i].(*ast.CallExpr)
		if got := Retyped(c.info, call); got != want {
			t.Errorf("Retyped(%s) = %v, want %v", types.ExprString(call), got, want)
		}
	}
}

func TestExact(t *testing.T) {
	c := exprFixture(t)
	args := uses(c.fn(t, "retyped"))
	// The renames, then float32(p) and float64(f32) change the value, while
	// float64(n) and Price(n) of an integer do not; the rest are no float
	// conversions.
	want := []bool{true, true, true, true, false, false, true, true, false, false, false}
	for i, arg := range args {
		call, ok := arg.(*ast.CallExpr)
		if !ok {
			continue // use itself, a function value
		}
		if got := Exact(c.info, call); got != want[i] {
			t.Errorf("Exact(%s) = %v, want %v", types.ExprString(arg), got, want[i])
		}
	}
}
