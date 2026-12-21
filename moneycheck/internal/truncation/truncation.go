// Package truncation finds a money value scaled to minor units by a power
// of ten and converted to an integer without rounding. It is the minorunits
// rule's detection, shared so that the rules that would also see parts of
// that expression can leave it to minorunits.
package truncation

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatexpr"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

// money is every signal that marks a value as money. Named only counts when
// the tracer has a pattern; it drops the signal otherwise.
const money = moneysrc.Decimal | moneysrc.Configured | moneysrc.Named

// Find reports whether n converts a scaled money value to an integer type,
// and returns the conversion and the scaling `x * 10^n` it truncates. Only
// a float conversion operand can truncate; an integer money value scaled by
// 100 is exact. The scaling may be reached through a local, so it is not
// always inside the conversion.
func Find(info *types.Info, t *moneysrc.Tracer, n ast.Node) (call *ast.CallExpr, scaled ast.Expr, ok bool) {
	call, ok = n.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, nil, false
	}
	tv := info.Types[call.Fun]
	if !tv.IsType() || !floatexpr.IsInteger(tv.Type) || !floatexpr.IsFloat(info.TypeOf(call.Args[0])) {
		return nil, nil, false
	}
	scaled, ok = scaledMoney(info, t, call.Args[0], map[ast.Expr]bool{})
	if !ok {
		return nil, nil, false
	}
	return call, scaled, true
}

// scaledMoney looks for `x * 10^n`, with x money, as the value of e: e itself,
// or reached through steps that keep the fraction (parentheses, sign, float
// conversions, math.Abs) and through locals. A rounding call anywhere on the
// way ends the search: math.Round(x*100) is the sanctioned form.
func scaledMoney(info *types.Info, t *moneysrc.Tracer, e ast.Expr, seen map[ast.Expr]bool) (ast.Expr, bool) {
	e = ast.Unparen(e)
	if seen[e] {
		return nil, false
	}
	seen[e] = true

	if x, ok := floatexpr.Scaled(info, e); ok {
		// The value must keep a fraction all the way: float64(n)*100 of an
		// integer money value n, or of int64(a) of a float one, is exact.
		// FindFraction only finds a source that still has one.
		_, ok := t.FindFraction(x, money)
		if !ok {
			return nil, false
		}
		return e, true
	}

	switch e := e.(type) {
	case *ast.UnaryExpr:
		if e.Op == token.ADD || e.Op == token.SUB {
			return scaledMoney(info, t, e.X, seen)
		}
	case *ast.CallExpr:
		if isFloatConversion(info, e) || floatexpr.MathFunc(info, e) == "Abs" {
			return scaledMoney(info, t, e.Args[0], seen)
		}
	case *ast.Ident:
		// The tracer drops the assignments before the latest rounding
		// one, so a local rounded last (c = math.Round(c)) is trusted and
		// one scaled after it is not.
		for _, a := range t.Assignments(e) {
			if s, ok := scaledMoney(info, t, a, seen); ok {
				return s, true
			}
		}
	}
	return nil, false
}

// isFloatConversion reports whether call converts its argument to a float
// type.
func isFloatConversion(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	return tv.IsType() && floatexpr.IsFloat(tv.Type)
}
