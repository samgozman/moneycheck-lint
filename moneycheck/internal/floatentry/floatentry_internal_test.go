package floatentry

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
	"testing"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

const paySrc = `package pay

type Amount int64
type Price float64
type Price32 float32
`

const entrySrc = `package p

import (
	"math"

	"example.com/pay"
)

func use(...any) {}

func entries(a pay.Amount, p pay.Price, p32 pay.Price32, x float64, n int, ch chan float64) {
	use(float32(a))   // a conversion into float
	use(float64(p))   // a rename only
	use(p * 2)        // arithmetic
	use(float64(a) * 1.5) // the product: float64(a) is exact
	use(a * 2)        // integer arithmetic
	use(x * 2)        // no money
	use(a == 2)       // not arithmetic
	use(string(rune(n))) // not a float conversion
	p *= 2            // an op-assignment
	x += float64(p)   // the money on the right
	n += int(a)       // an integer op-assignment
	x = float64(p)    // a plain assignment
	p++               // an increment
	n++               // an integer increment
	use(float64(p32)) // a conversion that changes the type
	use(p / p)        // money by money: a ratio
	x /= float64(p)   // divided by money: a ratio
	p /= 2            // money by a plain number
}

func rounded(a pay.Amount, p pay.Price, p32 pay.Price32, x float64, ch chan float64, n int) {
	use(math.Round(float64(a) * 100))
	use(math.Round(float64(p * 100)))
	use(math.Round(-(float64(p32) * 100)))
	use(math.Round(float64(a)))
	use(math.Round(math.Abs(float64(a)) * 100))
	use(math.Round(x * 100))
	use(math.Round(+x))
	use(math.Abs(float64(a) * 100))
	use(math.Max(x, 1))
	use(math.Round(<-ch))
	use(math.Round(float64((p + p) * 100)))
	use(math.Round((float64(p) + float64(a) - float64(p32)) * 100))
	use(math.Round(float64((p - (-p + 1)) * 100)))
	use(math.Round((float64(p) + math.Round(x) + float64(n)) * 100))
	use(math.Round((float64(p) + x) * 100))
	use(math.Round(float64((p*2 + p) * 100)))
	use(math.Round(float64((p + p*2) * 100)))
	use(math.Round(float64((p * p) * 100)))
	use(math.RoundToEven((float64(p) + float64(a)) * 100))
	use(math.Ceil((float64(p) + float64(a)) * 100))
	use(math.Floor(float64((p - p) * 100)))
}
`

func fixture(t *testing.T) (*checked, *moneysrc.Matcher) {
	t.Helper()
	c := check(t, entrySrc, map[string]string{"example.com/pay": paySrc})
	m, err := moneysrc.NewMatcher(moneysrc.Config{Types: []string{
		"example.com/pay.Amount", "example.com/pay.Price", "example.com/pay.Price32",
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c, m
}

func TestFind(t *testing.T) {
	c, m := fixture(t)
	fd := c.fn(t, "entries")
	tr := moneysrc.NewTracer(c.info, m, fd.Body)
	var got []string
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if conv, match, ok := Find(c.info, tr, n, moneysrc.Configured, nil); ok {
			got = append(got, fmt.Sprintf("%d:%s|%s", fset.Position(n.Pos()).Line, conv, types.ExprString(match.Expr)))
		}
		return true
	})
	want := []string{
		"12:float32(a)|a",
		"14:|p",
		"15:|a",
		"20:|p",
		"21:|p",
		"24:|p",
		"26:float64(p32)|p32",
		"29:|p",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Find:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestSanctioned(t *testing.T) {
	c, m := fixture(t)
	fd := c.fn(t, "rounded")
	tr := moneysrc.NewTracer(c.info, m, fd.Body)
	want := []string{
		"float64(a) * 100, float64(a)",
		"float64(p * 100), p * 100",
		"float64(p32) * 100, float64(p32)", // the sign is stripped
		"",
		"math.Abs(float64(a)) * 100",
		"x * 100",
		"",
		"",
		"",
		"",
		// A sum of money, or of money and whole numbers.
		"float64((p + p) * 100), (p + p) * 100, p + p",
		"(float64(p) + float64(a) - float64(p32)) * 100, float64(p) + float64(a) - float64(p32), float64(p) + float64(a), float64(p), float64(a), float64(p32)",
		"float64((p - (-p + 1)) * 100), (p - (-p + 1)) * 100, p - (-p + 1), -p + 1",
		"(float64(p) + math.Round(x) + float64(n)) * 100, float64(p) + math.Round(x) + float64(n), float64(p) + math.Round(x), float64(p), float64(n)",
		// A term of unknown origin, or arithmetic as a term: only the scaling.
		"(float64(p) + x) * 100",
		"float64((p * 2 + p) * 100), (p * 2 + p) * 100",
		"float64((p + p * 2) * 100), (p + p * 2) * 100",
		"float64((p * p) * 100), (p * p) * 100",
		// Only rounding to the nearest unit absorbs the error of a sum.
		"(float64(p) + float64(a)) * 100, float64(p) + float64(a), float64(p), float64(a)",
		"(float64(p) + float64(a)) * 100",
		"float64((p - p) * 100), (p - p) * 100",
	}
	args := uses(fd.Body)
	if len(args) != len(want) {
		t.Fatalf("%d use() arguments, want %d", len(args), len(want))
	}
	for i, arg := range args {
		var got []string
		for _, n := range Sanctioned(c.info, tr, arg.(*ast.CallExpr)) {
			got = append(got, types.ExprString(n.(ast.Expr)))
		}
		if g := strings.Join(got, ", "); g != want[i] {
			t.Errorf("Sanctioned(%s) = %q, want %q", types.ExprString(arg), g, want[i])
		}
	}
}

func TestScaling(t *testing.T) {
	c, _ := fixture(t)
	fd := c.fn(t, "rounded")
	args := uses(fd.Body)
	inner := args[0].(*ast.CallExpr).Args[0]
	var got []string
	for _, n := range Scaling(c.info, inner) {
		got = append(got, types.ExprString(n.(ast.Expr)))
	}
	if g := strings.Join(got, ", "); g != "float64(a) * 100, float64(a)" {
		t.Errorf("Scaling(%s) = %q", types.ExprString(inner), g)
	}
	if Scaling(c.info, args[3]) != nil {
		t.Errorf("Scaling(%s) is not nil", types.ExprString(args[3]))
	}
}
