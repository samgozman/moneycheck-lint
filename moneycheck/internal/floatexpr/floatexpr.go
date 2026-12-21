// Package floatexpr holds the small type and expression predicates the money
// rules share: float and integer types, arithmetic operators, power-of-ten
// constants, math rounding calls and the `x * 10^n` scaling pattern.
package floatexpr

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// IsFloat reports whether t's underlying type is a floating-point type. A
// type parameter counts when every type in its constraint's type set is one,
// as for [T ~float32 | ~float64].
func IsFloat(t types.Type) bool {
	return basicInfo(t)&types.IsFloat != 0
}

// IsInteger reports whether t's underlying type is an integer type, or t is
// a type parameter whose type set holds only integer types.
func IsInteger(t types.Type) bool {
	return basicInfo(t)&types.IsInteger != 0
}

// Kind returns the basic kind t's underlying type has, such as
// types.Float32 for `type Rate float32`, or for a type parameter the kind
// every type in its type set shares. ok is false when there is no single
// basic kind.
func Kind(t types.Type) (kind types.BasicKind, ok bool) {
	bs := basics(t)
	for i, b := range bs {
		if i > 0 && b.Kind() != kind {
			return 0, false
		}
		kind = b.Kind()
	}
	return kind, len(bs) > 0
}

// basicInfo returns the properties every basic type t can be shares.
func basicInfo(t types.Type) types.BasicInfo {
	bs := basics(t)
	if len(bs) == 0 {
		return 0
	}
	info := ^types.BasicInfo(0)
	for _, b := range bs {
		info &= b.Info()
	}
	return info
}

// basics returns the basic types a value of type t can have: t's underlying
// basic type, or every term of a type parameter's constraint. It returns nil
// when one of them is not a basic type or the type set is not a list of
// terms (any, comparable).
func basics(t types.Type) []*types.Basic {
	if t == nil {
		return nil
	}
	if tp, ok := types.Unalias(t).(*types.TypeParam); ok {
		return termBasics(tp.Constraint())
	}
	if b, ok := t.Underlying().(*types.Basic); ok {
		return []*types.Basic{b}
	}
	return nil
}

// termBasics returns the basic types of the terms of constraint, an
// interface such as `~float32 | ~float64` or one embedding it. Each embedded
// element narrows the type set, so a property every listed term has, the
// types left in the set have too.
func termBasics(constraint types.Type) []*types.Basic {
	// A constraint, and an interface term inside one, is always an
	// interface.
	iface := constraint.Underlying().(*types.Interface)
	var out []*types.Basic
	for i := range iface.NumEmbeddeds() {
		terms := []types.Type{iface.EmbeddedType(i)}
		if u, ok := terms[0].(*types.Union); ok {
			terms = terms[:0]
			for j := range u.Len() {
				terms = append(terms, u.Term(j).Type())
			}
		}
		for _, term := range terms {
			switch u := term.Underlying().(type) {
			case *types.Basic:
				out = append(out, u)
			case *types.Interface:
				bs := termBasics(term)
				if bs == nil {
					return nil
				}
				out = append(out, bs...)
			default:
				return nil
			}
		}
	}
	return out
}

// IsArith reports whether op is one of the arithmetic operators + - * / that
// carry a float's binary error into its result.
func IsArith(op token.Token) bool {
	switch op {
	case token.ADD, token.SUB, token.MUL, token.QUO:
		return true
	}
	return false
}

// PowerOfTen reports whether e is a constant equal to 10^n with n >= 1, such
// as 10, 100, 1e2 or 1000.0, and returns n. Exact constant arithmetic is used,
// so 10.5 or 50 never pass as a near miss.
func PowerOfTen(info *types.Info, e ast.Expr) (n int, ok bool) {
	v := info.Types[e].Value
	if v == nil {
		return 0, false
	}
	// ToInt turns an integral float constant (100.0, 1e2) into an Int and
	// anything else (10.5, strings, bools) into Unknown.
	v = constant.ToInt(v)
	if v.Kind() != constant.Int {
		return 0, false
	}
	// Divide by ten while it divides evenly; a power of ten ends at exactly 1.
	// Anything below 10 (0, 1, negatives) never enters the loop and fails n >= 1.
	ten := constant.MakeInt64(10)
	for constant.Compare(v, token.GEQ, ten) {
		if constant.Sign(constant.BinaryOp(v, token.REM, ten)) != 0 {
			return 0, false
		}
		v = constant.BinaryOp(v, token.QUO_ASSIGN, ten) // QUO_ASSIGN: integer division
		n++
	}
	if n == 0 || constant.Compare(v, token.NEQ, constant.MakeInt64(1)) {
		return 0, false
	}
	return n, true
}

// Scaled reports whether e (ignoring parentheses) is `x * 10^n` or `10^n * x`,
// and returns x.
func Scaled(info *types.Info, e ast.Expr) (x ast.Expr, ok bool) {
	bin, isBin := ast.Unparen(e).(*ast.BinaryExpr)
	if !isBin || bin.Op != token.MUL {
		return nil, false
	}
	if _, ok := PowerOfTen(info, bin.Y); ok {
		return bin.X, true
	}
	if _, ok := PowerOfTen(info, bin.X); ok {
		return bin.Y, true
	}
	return nil, false
}

// Retyped reports whether call converts to a float type a value whose
// underlying type is already the same, as float64(p) does for a Price of
// float64: only the named type changes, the value does not.
func Retyped(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	if !tv.IsType() || !IsFloat(tv.Type) || len(call.Args) != 1 {
		return false
	}
	to, ok := Kind(tv.Type)
	from, fromOK := Kind(info.TypeOf(call.Args[0]))
	return ok && fromOK && to == from
}

// Exact reports whether call converts to a float type without changing the
// value: it only renames the type (see Retyped), or it converts an integer
// to float64, which holds every integer below 2^53 exactly, as an integer
// amount of minor units passed on as a float64 is.
func Exact(info *types.Info, call *ast.CallExpr) bool {
	if Retyped(info, call) {
		return true
	}
	tv := info.Types[call.Fun]
	if !tv.IsType() || len(call.Args) != 1 {
		return false
	}
	k, ok := Kind(tv.Type)
	return ok && k == types.Float64 && IsInteger(info.TypeOf(call.Args[0]))
}

// roundingFuncs are the math functions whose result is a whole number. Trunc
// counts: it is an explicit, visible choice to drop the fraction.
var roundingFuncs = map[string]bool{
	"Round":       true,
	"RoundToEven": true,
	"Ceil":        true,
	"Floor":       true,
	"Trunc":       true,
}

// IsRounded reports whether call is math.Round, RoundToEven, Ceil, Floor or
// Trunc from the standard library.
func IsRounded(info *types.Info, call *ast.CallExpr) bool {
	return roundingFuncs[MathFunc(info, call)]
}

// MathFunc returns the name of the standard-library math function call
// invokes, or "" if it calls anything else. It resolves the callee through the
// type information, so an aliased or dot import still matches and a same-named
// function elsewhere does not.
func MathFunc(info *types.Info, call *ast.CallExpr) string {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "math" {
		return ""
	}
	return fn.Name()
}

// RoundedScale reports whether e (ignoring parentheses) is a math rounding
// call whose single argument is a power-of-ten scaling, like
// math.Round(x*100), and returns that scaling expression. This is the
// sanctioned way to reach minor units, so no rule reports it.
func RoundedScale(info *types.Info, e ast.Expr) (scaled ast.Expr, ok bool) {
	call, isCall := ast.Unparen(e).(*ast.CallExpr)
	if !isCall || len(call.Args) != 1 || !IsRounded(info, call) {
		return nil, false
	}
	if _, ok := Scaled(info, call.Args[0]); !ok {
		return nil, false
	}
	return ast.Unparen(call.Args[0]), true
}
