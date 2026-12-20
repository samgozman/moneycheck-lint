package truncation

import (
	"go/ast"
	"go/types"
	"testing"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

const paySrc = `package pay

type Amount int64
type Price float64
`

const truncSrc = `package p

import (
	"math"

	"github.com/shopspring/decimal"

	"example.com/pay"
)

func use(...any) {}

func conversions(d decimal.Decimal, sec float64, n int, pr pay.Price, amt pay.Amount, ch chan float64) {
	c := d.InexactFloat64() * 100
	r := d.InexactFloat64() * 100
	r = math.Round(r)
	a := sec
	b := a
	a = b
	use(
		sec,                                // not a call
		math.Max(sec, 1),                   // not a conversion
		float64(n),                         // a float conversion
		int64(n),                           // an integer operand
		int64(d.InexactFloat64()*100),      // scaled decimal money
		int64(sec*100),                     // a float of unknown origin
		int64(float64(int64(d.InexactFloat64()))*100), // made whole first
		int64(pr*100),                      // a configured float type
		int64(float64(amt)*100),            // a configured integer type
		int64(-(d.InexactFloat64() * 100)), // through a sign
		int64(+(d.InexactFloat64() * 100)), // through a plus sign
		int64(float64(d.InexactFloat64()*100)), // through a float conversion
		int64(math.Abs(d.InexactFloat64()*100)), // through math.Abs
		int64(c),                           // through a local
		int64(r),                           // a local rounded before the use
		int64(a),                           // locals assigned from each other
		int64(<-ch),                        // a receive
		int64(math.Max(d.InexactFloat64()*100, 1)), // not a pass-through call
		int64((float64(amt)+d.InexactFloat64())*100), // an integer source before a float one
	)
}
`

func TestFind(t *testing.T) {
	c := check(t, truncSrc, map[string]string{"example.com/pay": paySrc})
	fd := c.fn(t, "conversions")
	m, err := moneysrc.NewMatcher(moneysrc.Config{Types: []string{"example.com/pay.Amount", "example.com/pay.Price"}})
	if err != nil {
		t.Fatal(err)
	}
	tr := moneysrc.NewTracer(c.info, m, fd.Body)
	want := []string{
		"", "", "", "",
		"d.InexactFloat64() * 100",
		"", "",
		"pr * 100",
		"",
		"d.InexactFloat64() * 100",
		"d.InexactFloat64() * 100",
		"d.InexactFloat64() * 100",
		"d.InexactFloat64() * 100",
		"d.InexactFloat64() * 100",
		"", "", "", "",
		"(float64(amt) + d.InexactFloat64()) * 100", // past the integer source
	}
	args := uses(fd.Body)
	if len(args) != len(want) {
		t.Fatalf("%d use() arguments, want %d", len(args), len(want))
	}
	for i, arg := range args {
		call, scaled, ok := Find(c.info, tr, arg)
		got := ""
		if ok {
			got = types.ExprString(scaled)
			if call != ast.Unparen(arg) {
				t.Errorf("arg %d: Find(%s) returned call %s", i, types.ExprString(arg), types.ExprString(call))
			}
		}
		if got != want[i] {
			t.Errorf("arg %d: Find(%s) = %q, want %q", i, types.ExprString(arg), got, want[i])
		}
	}
}
