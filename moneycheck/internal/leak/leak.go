// Package leak decides whether the float passed to a decimal constructor
// already carries binary error. It is the fromfloat rule's detection, shared
// so that tofloat can leave fromfloat the arithmetic fromfloat reports.
package leak

import (
	"go/ast"
	gc "go/constant"
	"go/token"
	"go/types"
	"strconv"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/declib"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatexpr"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatfmt"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

// Kind is the way a float argument already carries binary error.
type Kind int

const (
	Clean      Kind = iota // no error the library would not also make from a literal
	Arithmetic             // the result of float + - * /
	Widening               // a float32 converted to float64
)

// Finding is a decimal constructor call whose float already carries binary
// error.
type Finding struct {
	Fn *types.Func // the constructor: NewFromFloat, NewFromString, ...
	// Via is the strconv or fmt function that formatted the float into the
	// string a string constructor parses, or nil for a float constructor.
	Via     *types.Func
	Kind    Kind
	Culprit ast.Expr // as Classify returns it
}

// Find reports whether call builds a decimal from a float that already
// carries binary error: a float constructor's argument, or a float a string
// constructor reads through strconv.FormatFloat, AppendFloat, fmt.Sprint or
// a one-verb fmt.Sprintf (see floatfmt.Float), directly or through a local
// string. The float is classified as Classify does, so a plain float of
// unknown origin is clean either way.
func Find(info *types.Info, t *moneysrc.Tracer, call *ast.CallExpr) (Finding, bool) {
	if arg, fn, ok := declib.FromFloatArg(info, call); ok {
		k, culprit := Classify(info, t, arg)
		return Finding{Fn: fn, Kind: k, Culprit: culprit}, k != Clean
	}
	arg, fn, ok := declib.FromStringArg(info, call)
	if !ok {
		return Finding{}, false
	}
	seen := map[ast.Expr]bool{}
	var visit func(e ast.Expr) (Finding, bool)
	visit = func(e ast.Expr) (Finding, bool) {
		if seen[e] {
			return Finding{}, false // s = s
		}
		seen[e] = true
		if float, via, ok := floatfmt.Float(info, e); ok {
			k, culprit := Classify(info, t, float)
			return Finding{Fn: fn, Via: via, Kind: k, Culprit: culprit}, k != Clean
		}
		for _, a := range t.Assignments(e) {
			if f, ok := visit(a); ok {
				return f, true
			}
		}
		return Finding{}, false
	}
	return visit(arg)
}

// Classify reports how arg, the float passed to a decimal constructor, leaks
// binary error, and the expression that leaks it: the arithmetic, the
// widening conversion or the typed constant, possibly in a local's
// assignment (and then possibly an x op y the tracer made up; see
// Tracer.Node). Parentheses, sign, float conversions, math.Abs and locals are
// looked through: if any assignment of a local leaks, so does the variable.
// A plain variable, parameter, field or call result of unknown origin is
// clean: the library converts it faithfully.
func Classify(info *types.Info, t *moneysrc.Tracer, arg ast.Expr) (Kind, ast.Expr) {
	// The exact quotient is exempt only for a float64 constructor: rounding
	// it on to float32 can land on a float32 whose shortest form differs.
	wide := isKind(info.TypeOf(arg), types.Float64)
	seen := map[ast.Expr]bool{}
	var visit func(e ast.Expr) (Kind, ast.Expr)
	visit = func(e ast.Expr) (Kind, ast.Expr) {
		e = ast.Unparen(e)
		// Guards a local assigned from itself (x = x).
		if seen[e] {
			return Clean, nil
		}
		seen[e] = true
		if info.Types[e].Value != nil {
			if k := constant(info, e, wide); k != Clean {
				return k, e
			}
			return Clean, nil
		}

		switch x := e.(type) {
		case *ast.BinaryExpr:
			// TypeOf through the tracer: an op-assignment's x op y is made
			// up by it and is not in info.
			if floatexpr.IsArith(x.Op) && floatexpr.IsFloat(t.TypeOf(x)) {
				if wide && exactQuotient(info, t, x) {
					return Clean, nil
				}
				return Arithmetic, x
			}
		case *ast.UnaryExpr:
			if x.Op == token.ADD || x.Op == token.SUB {
				return visit(x.X)
			}
		case *ast.CallExpr:
			if inner, ok := floatConversion(info, x); ok {
				if isKind(info.TypeOf(x), types.Float64) && isKind(info.TypeOf(inner), types.Float32) {
					return Widening, x
				}
				// float64(a*b) still carries the error of a*b.
				return visit(inner)
			}
			if floatexpr.MathFunc(info, x) == "Abs" {
				return visit(x.Args[0])
			}
		}
		for _, a := range t.Assignments(e) {
			if k, culprit := visit(a); k != Clean {
				return k, culprit
			}
		}
		return Clean, nil
	}
	return visit(arg)
}

// exactQuotient reports whether bin is a whole-number float64 divided by a
// constant power of ten: float64(cents) / 100, or math.Round(x*100) / 100,
// also through a sign or a local. IEEE division is correctly rounded, so the
// result is the float64 nearest to k/10^n, the same one the literal k/10^n
// gives: a decimal constructor reads it back as k/10^n (for |k| < 10^15,
// where any 15-digit decimal survives the round trip), so no binary error
// leaks.
func exactQuotient(info *types.Info, t *moneysrc.Tracer, bin *ast.BinaryExpr) bool {
	if bin.Op != token.QUO || !isKind(t.TypeOf(bin), types.Float64) {
		return false
	}
	// The divisor's constant is recorded at float64 precision, so a power of
	// ten float64 cannot hold exactly, such as 1e23, does not match.
	if _, ok := floatexpr.PowerOfTen(info, bin.Y); !ok {
		return false
	}
	return t.Whole(bin.X)
}

// constant classifies a constant argument. The compiler converts an untyped
// constant once, exactly, so it is clean. A typed constant was rounded to its
// type at every step, though: float64(c) of a float32 constant c carries
// float32 noise, and a + b of float64 constants 0.1 and 0.2 is
// 0.30000000000000004. It is clean only when the float the constructor reads
// back is the decimal its operands spell.
func constant(info *types.Info, e ast.Expr, wide bool) Kind {
	want, typed := intended(info, e)
	if !typed {
		return Clean
	}
	bits := 32
	if wide {
		bits = 64
	}
	if gc.Compare(want, token.EQL, shortest(info.Types[e].Value, bits)) {
		return Clean
	}
	if call, ok := ast.Unparen(e).(*ast.CallExpr); ok {
		if inner, ok := floatConversion(info, call); ok && isKind(info.TypeOf(inner), types.Float32) {
			return Widening
		}
	}
	return Arithmetic
}

// intended returns the exact value the constant expression e spells, each
// typed float constant in it read as the shortest decimal its type holds
// (what a decimal constructor would make of it) and float arithmetic done
// exactly, and whether anything in e is typed.
func intended(info *types.Info, e ast.Expr) (v gc.Value, typed bool) {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.BasicLit:
		return gc.MakeFromLiteral(x.Value, x.Kind, 0), false
	case *ast.Ident:
		return constObject(info, x)
	case *ast.SelectorExpr:
		return constObject(info, x.Sel)
	case *ast.UnaryExpr:
		if x.Op == token.ADD || x.Op == token.SUB {
			v, typed := intended(info, x.X)
			return gc.UnaryOp(x.Op, v, 0), typed
		}
	case *ast.BinaryExpr:
		if floatexpr.IsArith(x.Op) {
			vx, tx := intended(info, x.X)
			vy, ty := intended(info, x.Y)
			// Untyped arithmetic is exact, and integer arithmetic too (as
			// integer division): the compiler's value is the one spelled.
			if tx || ty {
				if floatexpr.IsFloat(info.TypeOf(x)) {
					return gc.BinaryOp(vx, x.Op, vy), true
				}
				return info.Types[x].Value, true
			}
		}
	case *ast.CallExpr:
		if inner, ok := floatConversion(info, x); ok {
			v, _ := intended(info, inner)
			return v, true
		}
	}
	return info.Types[e].Value, false
}

// constObject returns the value of the constant id names, read as the
// shortest decimal its type holds when that type is a typed float, and
// whether its type is typed.
func constObject(info *types.Info, id *ast.Ident) (gc.Value, bool) {
	// Only a constant, iota included, names a constant value, and its type
	// is basic.
	c := info.Uses[id].(*types.Const)
	b := c.Type().Underlying().(*types.Basic)
	switch {
	case b.Info()&types.IsUntyped != 0:
		return c.Val(), false
	case b.Info()&types.IsFloat == 0:
		return c.Val(), true
	case b.Kind() == types.Float32:
		return shortest(c.Val(), 32), true
	}
	return shortest(c.Val(), 64), true
}

// shortest returns the shortest decimal that reads back as v rounded to a
// float of the given size, as strconv formats it.
func shortest(v gc.Value, bits int) gc.Value {
	f, _ := gc.Float64Val(v)
	if bits == 32 {
		f32, _ := gc.Float32Val(v)
		f = float64(f32)
	}
	s := strconv.FormatFloat(f, 'g', -1, bits)
	neg := s[0] == '-'
	if neg {
		s = s[1:]
	}
	r := gc.MakeFromLiteral(s, token.FLOAT, 0)
	if neg {
		r = gc.UnaryOp(token.SUB, r, 0)
	}
	return r
}

// floatConversion reports whether call is a conversion to a float type, and
// returns its operand.
func floatConversion(info *types.Info, call *ast.CallExpr) (ast.Expr, bool) {
	tv := info.Types[call.Fun]
	if !tv.IsType() || len(call.Args) != 1 || !floatexpr.IsFloat(tv.Type) {
		return nil, false
	}
	return call.Args[0], true
}

// isKind reports whether t's underlying type is the basic type kind, so a
// named float type such as `type Rate float32`, or a type parameter
// constrained to ~float32, counts as float32.
func isKind(t types.Type, kind types.BasicKind) bool {
	k, ok := floatexpr.Kind(t)
	return ok && k == kind
}
