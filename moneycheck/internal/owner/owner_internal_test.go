package owner

import (
	"go/ast"
	"go/types"
	"testing"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

const ownerSrc = `package p

import (
	"math"

	"github.com/shopspring/decimal"
)

func f(d decimal.Decimal, qty float64) {
	_ = decimal.NewFromFloat(d.InexactFloat64() * qty)
	x := qty
	x *= qty
	_ = qty * 2
	_ = decimal.NewFromFloat(x)
	_ = decimal.NewFromFloat(qty)
	_ = int64((d.InexactFloat64() + qty) * 100)
	c := d.InexactFloat64()
	c *= 100
	_ = int64(c)
	_ = int64(math.Round(d.InexactFloat64() * 100))
	_ = func() { _ = decimal.NewFromFloat(qty * qty) }
	_ = len("")
	g := d.InexactFloat64() * 3
	h := g + g
	_ = decimal.NewFromFloat(h)
}
`

// node returns the first node under root whose source form is text.
func node(t *testing.T, root ast.Node, text string) ast.Node {
	t.Helper()
	var found ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if found != nil || n == nil {
			return false
		}
		var s string
		switch n := n.(type) {
		case ast.Expr:
			s = types.ExprString(n)
		case *ast.AssignStmt:
			s = types.ExprString(n.Lhs[0]) + " " + n.Tok.String() + " " + types.ExprString(n.Rhs[0])
		}
		if s == text {
			found = n
		}
		return true
	})
	if found == nil {
		t.Fatalf("no node %q", text)
	}
	return found
}

func TestCollect(t *testing.T) {
	c := check(t, ownerSrc, nil)
	fd := c.fn(t, "f")
	tr := moneysrc.NewFuncTracer(c.info, nil, fd)
	o := Collect(c.info, tr, fd, Enabled{FromFloat: true, MinorUnits: true})
	off := Collect(c.info, tr, fd, Enabled{})

	tests := []struct {
		text                     string
		fromFloat, minor, scaled bool
	}{
		// fromfloat reports the call and blames the product in it.
		{"decimal.NewFromFloat(d.InexactFloat64() * qty)", true, false, false},
		{"d.InexactFloat64() * qty", true, false, false},
		// Through a local, it blames the op-assignment statement.
		{"x *= qty", true, false, false},
		{"decimal.NewFromFloat(x)", true, false, false},
		{"qty * 2", false, false, false}, // arithmetic no constructor gets
		{"decimal.NewFromFloat(qty)", false, false, false},
		// minorunits reports the conversion; only the scaling is the
		// scaling, not the sum in its operand.
		{"int64((d.InexactFloat64() + qty) * 100)", false, true, false},
		{"(d.InexactFloat64() + qty) * 100", false, true, true},
		{"d.InexactFloat64() + qty", false, true, false},
		{"c *= 100", false, true, true},
		{"int64(c)", false, true, false},
		{"int64(math.Round(d.InexactFloat64() * 100))", false, false, false},
		// A nested function literal is collected on its own.
		{"qty * qty", false, false, false},
		// Every local feeding a reported call, however deep, is the owner's.
		{"g + g", true, false, false},
		{"d.InexactFloat64() * 3", true, false, false},
	}
	if o.ByFromFloat(nil) || o.ByMinorUnits(nil) {
		t.Error("a nil node is owned")
	}
	for _, tt := range tests {
		n := node(t, fd, tt.text)
		if got := o.ByFromFloat(n); got != tt.fromFloat {
			t.Errorf("ByFromFloat(%s) = %v, want %v", tt.text, got, tt.fromFloat)
		}
		if got := o.ByMinorUnits(n); got != tt.minor {
			t.Errorf("ByMinorUnits(%s) = %v, want %v", tt.text, got, tt.minor)
		}
		if got := o.Scaling(n); got != tt.scaled {
			t.Errorf("Scaling(%s) = %v, want %v", tt.text, got, tt.scaled)
		}
		if off.ByFromFloat(n) || off.ByMinorUnits(n) || off.Scaling(n) {
			t.Errorf("%s is owned with every owner off", tt.text)
		}
	}
}
