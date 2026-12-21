package tofloat

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/declib"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatexpr"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

// name is the analyzer's name, and the tag that ends its diagnostics.
const name = "tofloat"

// use is the way a decimal-derived float is misused.
type use int

const (
	arithmetic use = iota // an operand of float + - * /, or of += -= *= /= ++ --
	toInteger             // converted to an integer type
	roundTrip             // passed back into a decimal constructor
)

// finding is one misuse of a decimal-derived float.
type finding struct {
	use    use
	source string // the to-float method, e.g. "Decimal.InexactFloat64"
	target string // the integer type or the decimal constructor, as written
}

func (f finding) message() string {
	switch f.use {
	case toInteger:
		return fmt.Sprintf("%s conversion of the float from %s truncates a binary approximation; round or truncate in decimal", f.target, f.source)
	case roundTrip:
		return fmt.Sprintf("%s gets the float from %s: the round trip through float can change the value; keep the decimal", f.target, f.source)
	}
	return fmt.Sprintf("float arithmetic on the float from %s brings binary error back; do the maths in decimal", f.source)
}

// find reports whether n misuses a float that came out of a decimal. Each
// misuse is reported once, where the float first meets it: the operands are
// traced with DecimalUnchanged, which stops at arithmetic, so the result of
// f*2 does not report again in f*2 + 1, int64(f*2) or a local assigned f*2.
// The scaling f*100 is not reported itself, but the scaled value is still
// the decimal float: arithmetic on it, an integer conversion of it
// (int64(f*100)) and a constructor taking it are reported, unless the rule
// that owns that conversion or constructor reports it (see walk).
func find(info *types.Info, t *moneysrc.Tracer, n ast.Node) (finding, bool) {
	var operands []ast.Expr
	var f finding
	switch n := n.(type) {
	case *ast.BinaryExpr:
		// Scaling by a power of ten is the first half of reaching minor
		// units; the minorunits rule judges how it ends.
		if !floatexpr.IsArith(n.Op) || isScaled(info, n) {
			return finding{}, false
		}
		operands = []ast.Expr{n.X, n.Y}
	case *ast.AssignStmt:
		if !isArithAssign(n.Tok) || (n.Tok == token.MUL_ASSIGN && isPowerOfTen(info, n.Rhs[0])) {
			return finding{}, false
		}
		// Either side: f *= 2, and total += d.InexactFloat64().
		operands = []ast.Expr{n.Lhs[0], n.Rhs[0]}
	case *ast.IncDecStmt:
		operands = []ast.Expr{n.X}
	case *ast.CallExpr:
		if tv := info.Types[n.Fun]; tv.IsType() {
			if !floatexpr.IsInteger(tv.Type) {
				return finding{}, false
			}
			f = finding{use: toInteger, target: types.ExprString(n.Fun)}
			operands = n.Args
		} else if arg, fn, ok := declib.FromFloatArg(info, n); ok {
			f = finding{use: roundTrip, target: fn.Pkg().Name() + "." + fn.Name()}
			operands = []ast.Expr{arg}
		}
	}
	for _, op := range operands {
		if m, ok := t.DecimalUnchanged(op); ok {
			f.source = sourceName(info, m.Expr.(*ast.CallExpr))
			return f, true
		}
	}
	return finding{}, false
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

func isScaled(info *types.Info, e ast.Expr) bool {
	_, ok := floatexpr.Scaled(info, e)
	return ok
}

func isPowerOfTen(info *types.Info, e ast.Expr) bool {
	_, ok := floatexpr.PowerOfTen(info, e)
	return ok
}

// sourceName names the to-float method call invokes as Type.Method, which
// the tracer has already resolved to a decimal library. A pointer receiver
// reads the same, as the type a user writes.
func sourceName(info *types.Info, call *ast.CallExpr) string {
	fn := typeutil.StaticCallee(info, call)
	recv := types.TypeString(fn.Signature().Recv().Type(), func(*types.Package) string { return "" })
	return strings.TrimPrefix(recv, "*") + "." + fn.Name()
}
