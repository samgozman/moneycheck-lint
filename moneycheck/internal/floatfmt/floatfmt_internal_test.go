package floatfmt

import (
	"go/ast"
	"go/types"
	"testing"
)

const fmtSrc = `package p

import (
	"fmt"
	"strconv"
	"strings"
)

func use(...any) {}

func four() (float64, byte, int, int) { return 0, 'f', -1, 64 }

type Rate float64

func (Rate) String() string { return "" }

type Plain float64

type Formatted float64

func (Formatted) Format(fmt.State, rune) {}

func calls(x float64, y float32, n int64, s string, b []byte, args []any, r Rate, p Plain, f Formatted) {
	use(strconv.FormatFloat(x*2, 'f', -1, 64))
	use(strconv.FormatFloat(float64(y), 'f', -1, 32))
	use(strconv.FormatFloat(float64(y), 'f', -1, 64))
	use(strconv.FormatFloat(float64(n), 'f', -1, 32))
	use(strconv.FormatFloat(x, 'f', -1, 32))
	use(strconv.FormatFloat(float64(y), 'f', -1, int(n)))
	use((strconv.FormatFloat(x, 'g', -1, 64)))
	use(string(strconv.AppendFloat(b, x, 'f', -1, 64)))
	use(string(strconv.AppendFloat(nil, float64(y), 'f', 2, 32)))
	use(fmt.Sprint(x))
	use(fmt.Sprint(y))
	use(fmt.Sprint(p))
	use(fmt.Sprintf("%.2f", x))
	use(fmt.Sprintf("%+08.3e", x))
	use(fmt.Sprintf("%v", y))
	use(fmt.Sprintf("%g%%", x))
	use(fmt.Sprintf("%d", n))
	use(fmt.Sprintf("%f", n))
	use(fmt.Sprintf(s, x))
	use(fmt.Sprintf("%f", x, x))
	use(fmt.Sprint(x, x))
	use(fmt.Sprint(args...))
	use(fmt.Sprint(r))
	use(fmt.Sprint(f))
	use(fmt.Sprintln(x))
	use(strconv.FormatInt(n, 10))
	use(strconv.Itoa(int(n)))
	use(string(b))
	use(s)
	use(len(s))
	use(func() string { return "" }())
	use(strings.ToUpper(s))
	use(strconv.FormatFloat(four()))
	use(fmt.Sprintf("%x", x))
}
`

func TestFloat(t *testing.T) {
	c := check(t, fmtSrc, nil)
	want := []string{
		"x * 2 FormatFloat",
		"y FormatFloat", // formatted at 32 bits: the float32 itself
		"float64(y) FormatFloat",
		"float64(n) FormatFloat", // not a float32 widened
		"x FormatFloat",
		"float64(y) FormatFloat", // bitSize not constant
		"x FormatFloat",
		"x AppendFloat",
		"y AppendFloat",
		"x Sprint",
		"y Sprint",
		"p Sprint",
		"x Sprintf",
		"x Sprintf",
		"y Sprintf",
		"", // more than the verb
		"", // not a float verb
		"", // not a float
		"", // format not constant
		"", // two operands
		"", // two operands
		"", // spread
		"", // String method
		"", // Format method
		"", // Sprintln
		"",
		"",
		"", // string(b) of something else
		"",
		"",
		"", // no static callee
		"", // another package
		"", // arguments from a multi-value call
		"", // a verb whose text does not parse
	}
	args := uses(c.fn(t, "calls"))
	if len(args) != len(want) {
		t.Fatalf("%d uses, want %d", len(args), len(want))
	}
	for i, w := range want {
		got := ""
		if f, fn, ok := Float(c.info, args[i]); ok {
			got = types.ExprString(f) + " " + fn.Name()
		}
		if got != w {
			t.Errorf("Float(%s) = %q, want %q", types.ExprString(args[i]), got, w)
		}
	}
}

func TestNarrowed_NotAConversion(t *testing.T) {
	c := check(t, fmtSrc, nil)
	// A call that is no conversion is returned as it is.
	call := uses(c.fn(t, "calls"))[0].(*ast.CallExpr)
	if got := narrowed(c.info, call); got != call {
		t.Errorf("narrowed(%s) = %s", types.ExprString(call), types.ExprString(got))
	}
}
