// Package owner finds, in one function, what the rules that own a pattern
// report: fromfloat a decimal constructor whose float argument leaks binary
// error, minorunits an unrounded integer conversion of scaled money. A rule
// that would also see part of such an expression leaves it to its owner.
//
// The owner's detection runs over the whole function before the deferring
// rule reports anything: through a local, the arithmetic or the scaling is
// written in an assignment before the call that the owner reports, or in an
// assignment to a local that one reads, however many locals deep.
package owner

import (
	"go/ast"
	"go/types"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/declib"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatentry"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/leak"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/truncation"
)

// Enabled says which owners are on. An owner that is off reports nothing,
// so nothing is left to it.
type Enabled struct {
	FromFloat  bool
	MinorUnits bool
}

// Owned is what the enabled owners report in one function.
type Owned struct {
	fromFloat  []ast.Node        // constructor calls fromfloat reports, and the leaking expressions
	minorUnits []ast.Node        // conversions minorunits reports, and the scalings they truncate
	scalings   map[ast.Node]bool // the nodes of those scalings, as floatentry.Scaling gives them
}

// Collect runs the enabled owners' detection over root, a function
// declaration or literal, with t, root's tracer. Nested function literals are
// left out: they have their own tracer and are collected on their own.
func Collect(info *types.Info, t *moneysrc.Tracer, root ast.Node, on Enabled) *Owned {
	o := &Owned{scalings: map[ast.Node]bool{}}
	ast.Inspect(root, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok && n != root {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if on.FromFloat {
			if arg, _, ok := declib.FromFloatArg(info, call); ok {
				if k, culprit := leak.Classify(info, t, arg); k != leak.Clean {
					o.fromFloat = append(o.fromFloat, call, t.Node(culprit))
					o.fromFloat = feeding(t, call, o.fromFloat)
				}
			}
		}
		if on.MinorUnits {
			if _, scaled, ok := truncation.Find(info, t, call); ok {
				o.minorUnits = append(o.minorUnits, call, t.Node(scaled))
				o.minorUnits = feeding(t, scaled, o.minorUnits)
				for _, s := range floatentry.Scaling(info, scaled) {
					o.scalings[s] = true
				}
				// x *= 100 is reported at the statement.
				o.scalings[t.Node(scaled)] = true
			}
		}
		return true
	})
	return o
}

// feeding appends to nodes every assignment that sets a local e reads, and
// every assignment setting a local those read, and so on: in
// t := f * qty; u := t + 1; decimal.NewFromFloat(u), both t's and u's. All
// the assignments reaching each use count, also those in branches, as each
// may be what the owner blames. An op-assignment adds its statement.
func feeding(t *moneysrc.Tracer, e ast.Node, nodes []ast.Node) []ast.Node {
	seen := map[ast.Expr]bool{}
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			for _, a := range t.Assignments(id) {
				if seen[a] {
					continue
				}
				seen[a] = true
				nodes = append(nodes, t.Node(a))
				walk(a)
			}
			return true
		})
	}
	walk(e)
	return nodes
}

// ByFromFloat reports whether n lies in a constructor call fromfloat
// reports, or in the expression or statement whose arithmetic it blames.
func (o *Owned) ByFromFloat(n ast.Node) bool {
	return within(n, o.fromFloat)
}

// ByMinorUnits reports whether n lies in an integer conversion minorunits
// reports, or in the scaling that conversion truncates.
func (o *Owned) ByMinorUnits(n ast.Node) bool {
	return within(n, o.minorUnits)
}

// Scaling reports whether n is part of an unrounded scaling minorunits
// reports: the x * 10^n itself (or its x *= 10^n), or a float conversion
// around its money operand. Other arithmetic in the operand, such as p + q
// in int64((p + q) * 100), is not.
func (o *Owned) Scaling(n ast.Node) bool {
	return o.scalings[n]
}

// within reports whether n lies inside one of the nodes in outer.
func within(n ast.Node, outer []ast.Node) bool {
	if n == nil {
		return false // ast.Inspect's call after a node's children
	}
	for _, o := range outer {
		if o.Pos() <= n.Pos() && n.End() <= o.End() {
			return true
		}
	}
	return false
}
