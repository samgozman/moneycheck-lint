package declib

import (
	"go/ast"
	"go/types"
	"testing"
)

// lookalikeSrc mirrors the library's names in another package; nothing in it
// may match.
const lookalikeSrc = `package lookalike

type Decimal struct{}

func NewFromFloat(f float64) Decimal       { return Decimal{} }
func NewFromString(s string) (Decimal, error) { return Decimal{}, nil }
func (Decimal) InexactFloat64() float64    { return 0 }
func (Decimal) Float64() (float64, bool)   { return 0, false }
`

// methodLibSrc is a library whose float boundary is made of pointer-receiver
// methods, the shape a second library entry would take.
const methodLibSrc = `package mlib

type Decimal struct{ x float64 }

func (d *Decimal) SetFloat64(f float64) (*Decimal, error) { d.x = f; return d, nil }
func (d *Decimal) Float64() (float64, error)              { return d.x, nil }

func FromFloats(xs ...float64) *Decimal { return nil }
func NewWithFloat(f float64) *Decimal   { return nil }

type Other struct{}

func (o *Other) SetFloat64(f float64) error { return nil }
func (o *Other) Float64() float64          { return 0 }
`

var methodLib = Library{
	Path:             "example.com/mlib",
	TypeName:         "Decimal",
	FromFloat:        map[string]int{"FromFloats": 0},
	FromFloatMethods: map[string]int{"SetFloat64": 0},
	ToFloat:          map[string]bool{"Float64": true},
}

const callsSrc = `package p

import (
	"github.com/shopspring/decimal"
	dec "github.com/shopspring/decimal"
	. "github.com/shopspring/decimal"

	"example.com/lookalike"
	"example.com/mlib"
)

func use(...any) {}

func shopspring(d dec.Decimal, x float64, y float32, lk lookalike.Decimal) {
	nf := dec.NewFromFloat
	use(decimal.NewFromFloat(x))
	use(dec.NewFromFloat32(y))
	use(NewFromFloat(x * 2))
	use(dec.NewFromFloatWithExponent(x, -2))
	use((dec.NewFromFloat)(x))
	use(dec.New(1, 2))
	use(dec.NewFromInt(3))
	use(lookalike.NewFromFloat(x))
	use(nf(x))
	use(d.Add(d))
	use(len("ab"))
	use(d.InexactFloat64())
	use(Decimal.InexactFloat64(d))
	use(d.Float64())
	use(lk.InexactFloat64())
	use(lk.Float64())
	use(d.IntPart())
}

func fromString(d dec.Decimal, s string) {
	use(dec.NewFromString(s))
	use(RequireFromString(s))
	use(dec.NewFromFloat(1))
	use(lookalike.NewFromString(s))
	use(d.String())
	use(mlib.FromFloats())
	use(len(s))
}

func methods(md *mlib.Decimal, o *mlib.Other, x, y, z float64) {
	use(md.SetFloat64(x))
	use((*mlib.Decimal).SetFloat64(md, y))
	use(mlib.FromFloats(z))
	use(mlib.FromFloats())
	use(mlib.NewWithFloat(x))
	use(o.SetFloat64(x))
	use(md.Float64())
	use(o.Float64())
}
`

type callCase struct {
	arg     string // the float argument FromFloatArg returns, "" for none
	fn      string // the function or method it resolves
	toFloat bool   // IsToFloatCall
}

func runCalls(t *testing.T, c *checked, fn string, want []callCase) {
	t.Helper()
	args := uses(c.fn(t, fn))
	if len(args) != len(want) {
		t.Fatalf("%s: %d calls, want %d", fn, len(args), len(want))
	}
	for i, tt := range want {
		call := args[i].(*ast.CallExpr)
		arg, f, ok := FromFloatArg(c.info, call)
		switch {
		case tt.arg == "" && ok:
			t.Errorf("FromFloatArg(%s) matched %s", types.ExprString(call), f.Name())
		case tt.arg != "" && (!ok || types.ExprString(arg) != tt.arg || f.Name() != tt.fn):
			t.Errorf("FromFloatArg(%s) = %v, %v, %v; want %s, %s", types.ExprString(call), arg, f, ok, tt.arg, tt.fn)
		}
		if got := IsToFloatCall(c.info, call); got != tt.toFloat {
			t.Errorf("IsToFloatCall(%s) = %v, want %v", types.ExprString(call), got, tt.toFloat)
		}
	}
}

func fixture(t *testing.T) *checked {
	t.Helper()
	return check(t, callsSrc, map[string]string{
		"example.com/lookalike": lookalikeSrc,
		"example.com/mlib":      methodLibSrc,
	})
}

func TestShopspring(t *testing.T) {
	runCalls(t, fixture(t), "shopspring", []callCase{
		{arg: "x", fn: "NewFromFloat"},
		{arg: "y", fn: "NewFromFloat32"},
		{arg: "x * 2", fn: "NewFromFloat"}, // dot import
		{arg: "x", fn: "NewFromFloatWithExponent"},
		{arg: "x", fn: "NewFromFloat"}, // parenthesised callee
		{},                             // New
		{},                             // NewFromInt
		{},                             // same name, other package
		{},                             // through a func value: not static
		{},                             // a method not in the table
		{},                             // builtin
		{toFloat: true},                // InexactFloat64
		{toFloat: true},                // method expression
		{toFloat: true},                // Float64, two results
		{},                             // same method, other package
		{},
		{}, // IntPart
	})
}

func TestUnknownLibraryDoesNotMatch(t *testing.T) {
	// Without its table entry, the method library is just another package.
	runCalls(t, fixture(t), "methods", make([]callCase, 8))
}

func TestMethodLibrary(t *testing.T) {
	saved := Libraries
	Libraries = append([]Library{}, append(saved, methodLib)...)
	t.Cleanup(func() { Libraries = saved })

	runCalls(t, fixture(t), "methods", []callCase{
		{arg: "x", fn: "SetFloat64"}, // pointer receiver
		{arg: "y", fn: "SetFloat64"}, // method expression: the receiver is argument 0
		{arg: "z", fn: "FromFloats"},
		{},              // no argument at the table's index
		{},              // a function not in the table
		{},              // same method on another type
		{toFloat: true}, // pointer receiver
		{},              // same method on another type
	})
}

func TestFromStringArg(t *testing.T) {
	saved := Libraries
	// A second library whose string table points past the arguments given.
	lib := methodLib
	lib.FromString = map[string]int{"FromFloats": 0}
	Libraries = append([]Library{}, append(saved, lib)...)
	t.Cleanup(func() { Libraries = saved })

	c := fixture(t)
	want := []string{
		"s NewFromString",
		"s RequireFromString", // dot import
		"",                    // a float constructor
		"",                    // same name, other package
		"",                    // a method
		"",                    // no argument at the table's index
		"",                    // builtin
	}
	args := uses(c.fn(t, "fromString"))
	if len(args) != len(want) {
		t.Fatalf("%d calls, want %d", len(args), len(want))
	}
	for i, w := range want {
		call := args[i].(*ast.CallExpr)
		got := ""
		if arg, f, ok := FromStringArg(c.info, call); ok {
			got = types.ExprString(arg) + " " + f.Name()
		}
		if got != w {
			t.Errorf("FromStringArg(%s) = %q, want %q", types.ExprString(call), got, w)
		}
	}
}
