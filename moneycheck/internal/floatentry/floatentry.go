// Package floatentry finds where a money value enters float: a conversion
// to a float type, or an operand of float arithmetic. It is the detection
// the moneytypes and names rules share; they differ only in which signal
// marks the value as money.
package floatentry

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatexpr"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

// Find reports whether n takes a value carrying signal into float, and
// returns the source. conversion is the float conversion as written, or ""
// when n is arithmetic. Each entry is found once: operands are traced with
// FindUnconverted, which stops at arithmetic and float conversions, so
// float64(a) * 1.5 is found at the conversion only, and p*2 + 1 at the inner
// product only. An operand is traced past a scaling for which past (if not
// nil) is true, one another rule reports: in x := p * 100; x * qty, the
// product is then where the money enters.
func Find(info *types.Info, t *moneysrc.Tracer, n ast.Node, signal moneysrc.Signal, past func(ast.Node) bool) (conversion string, m moneysrc.Match, ok bool) {
	var operands []ast.Expr
	switch n := n.(type) {
	case *ast.BinaryExpr:
		// Go arithmetic has one operand type, so a float result means float
		// operands; integer arithmetic on money is exact.
		// A division by money is a ratio, not arithmetic on money: paid /
		// due is a share, price / old a growth factor.
		if !floatexpr.IsArith(n.Op) || !floatexpr.IsFloat(info.TypeOf(n)) || t.Ratio(n) {
			return "", moneysrc.Match{}, false
		}
		operands = []ast.Expr{n.X, n.Y}
	case *ast.AssignStmt:
		if !isArithAssign(n.Tok) || !floatexpr.IsFloat(info.TypeOf(n.Lhs[0])) {
			return "", moneysrc.Match{}, false
		}
		if n.Tok == token.QUO_ASSIGN && t.Money(n.Rhs[0]) {
			return "", moneysrc.Match{}, false // x /= money is a ratio too
		}
		// Either side: p *= 2, and total += t.Amount.
		operands = []ast.Expr{n.Lhs[0], n.Rhs[0]}
	case *ast.IncDecStmt:
		if !floatexpr.IsFloat(info.TypeOf(n.X)) {
			return "", moneysrc.Match{}, false
		}
		operands = []ast.Expr{n.X}
	case *ast.CallExpr:
		// A conversion that does not change the value is no entry: one that
		// only renames the type, float64(p) of a Price, is how a float money
		// value reaches math.Round or a formatter, and float64(cents) of an
		// integer is exact (below 2^53). Arithmetic on the result is found
		// where it happens. An integer to float32, or float32 to float64,
		// does change it.
		// An arithmetic-only name may be converted; its arithmetic is
		// found where it happens.
		signal &^= moneysrc.Arith
		if !floatConversion(info, n) || floatexpr.Exact(info, n) {
			return "", moneysrc.Match{}, false
		}
		conversion = types.ExprString(n)
		operands = n.Args
	}
	for _, op := range operands {
		if m, ok := t.FindUnconvertedPast(op, signal, past); ok {
			return conversion, m, true
		}
	}
	return "", moneysrc.Match{}, false
}

// Sanctioned returns the nodes of a rounded scaling that call may be,
// math.Round(float64(p) * 100) or math.Round(float64(p * 100)): the scaling
// and the float conversions around it and around its operand. That is the
// sanctioned way to reach minor units, and a float money type needs the
// conversions to reach math.Round at all.
//
// The operand may also be a sum or difference of money, as in
// math.Round((price + fee - discount) * 100): when every term is money, or
// a whole number such as float64(qty) or math.Round(x), the + and - nodes
// and the conversions around the terms are sanctioned too. Rounding to the
// nearest minor unit absorbs the binary error of adding a few amounts, so
// this holds only for math.Round and RoundToEven: Ceil, Floor and Trunc turn
// that error into a whole unit, as math.Ceil((0.1 + 0.2) * 100) is 31.
// Anything else inside, such as p * q in math.Round((p*q + r) * 100), or a
// sum with a float of unknown origin, is still checked.
func Sanctioned(info *types.Info, t *moneysrc.Tracer, call *ast.CallExpr) []ast.Node {
	if len(call.Args) != 1 || !floatexpr.IsRounded(info, call) {
		return nil
	}
	var nodes []ast.Node
	inner := throughConversions(info, call.Args[0], &nodes)
	x, ok := floatexpr.Scaled(info, inner)
	if !ok {
		return nil
	}
	nodes = append(nodes, ast.Unparen(inner))
	operand := throughConversions(info, x, &nodes)
	if !nearest(info, call) {
		return nodes
	}
	if sum, ok := moneySum(info, t, operand); ok {
		nodes = append(nodes, sum...)
	}
	return nodes
}

// nearest reports whether call rounds to the nearest whole number:
// math.Round or RoundToEven.
func nearest(info *types.Info, call *ast.CallExpr) bool {
	f := floatexpr.MathFunc(info, call)
	return f == "Round" || f == "RoundToEven"
}

// moneySum reports whether e is a + or - of terms that are each money or a
// whole number, through parentheses, sign and float conversions, and nested
// sums; it returns the + and - nodes and the conversions around the terms.
func moneySum(info *types.Info, t *moneysrc.Tracer, e ast.Expr) ([]ast.Node, bool) {
	bin, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || (bin.Op != token.ADD && bin.Op != token.SUB) {
		return nil, false
	}
	nodes := []ast.Node{bin}
	for _, side := range []ast.Expr{bin.X, bin.Y} {
		term := throughConversions(info, side, &nodes)
		if sub, ok := moneySum(info, t, term); ok {
			nodes = append(nodes, sub...)
			continue
		}
		// A term must be the money value itself, not arithmetic on it.
		if _, ok := t.FindUnconverted(term, money); !ok && !t.Whole(term) {
			return nil, false
		}
	}
	return nodes, true
}

// money is every signal that marks a value as money. Named and Arith only
// count when the tracer has their pattern; an arithmetic-only name in a
// rounded sum is absorbed like any other money term.
const money = moneysrc.Decimal | moneysrc.Configured | moneysrc.Named | moneysrc.Arith

// Scaling returns the nodes of the scaling e, when e (ignoring parentheses)
// is one, `x * 10^n`: e itself and the float conversions around its operand
// x. It returns nil for anything else.
func Scaling(info *types.Info, e ast.Expr) []ast.Node {
	x, ok := floatexpr.Scaled(info, e)
	if !ok {
		return nil
	}
	nodes := []ast.Node{ast.Unparen(e)}
	throughConversions(info, x, &nodes)
	return nodes
}

// throughConversions strips parentheses, sign and float conversions from e,
// adding each conversion to nodes, and returns what is left.
func throughConversions(info *types.Info, e ast.Expr, nodes *[]ast.Node) ast.Expr {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.UnaryExpr:
			if x.Op != token.ADD && x.Op != token.SUB {
				return x
			}
			e = x.X
		case *ast.CallExpr:
			if !floatConversion(info, x) {
				return x
			}
			*nodes = append(*nodes, x)
			e = x.Args[0]
		default:
			return x
		}
	}
}

// floatConversion reports whether call converts its argument to a float
// type.
func floatConversion(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	return tv.IsType() && floatexpr.IsFloat(tv.Type)
}

// isArithAssign reports whether tok is an op-assignment that does float
// arithmetic (Go has no float %=).
func isArithAssign(tok token.Token) bool {
	switch tok {
	case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN:
		return true
	}
	return false
}
