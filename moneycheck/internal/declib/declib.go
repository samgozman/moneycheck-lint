// Package declib describes the decimal libraries the rules know, keyed by
// library, and matches calls into them. Supporting another library means
// adding one entry to Libraries; the analyzers never import a decimal library
// themselves, they recognise its functions by package path and name.
package declib

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// Library lists the float boundary of one decimal library: the functions and
// methods that turn a float into a decimal, and the methods that turn a
// decimal back into a float.
type Library struct {
	Path     string // import path, e.g. "github.com/shopspring/decimal"
	TypeName string // the decimal type the methods belong to, e.g. "Decimal"
	// FromFloat maps a package-level function that builds a decimal from a
	// float to the index of its float argument.
	FromFloat map[string]int
	// FromFloatMethods maps a method on TypeName that loads a float into the
	// decimal to the index of its float argument.
	FromFloatMethods map[string]int
	// ToFloat holds the methods on TypeName whose first result is a float.
	ToFloat map[string]bool
	// FromString maps a package-level function that parses a decimal from a
	// string to the index of its string argument. A float formatted into
	// that string carries its binary error in as NewFromFloat would.
	FromString map[string]int
}

var shopspring = Library{
	Path:     "github.com/shopspring/decimal",
	TypeName: "Decimal",
	FromFloat: map[string]int{
		"NewFromFloat":             0,
		"NewFromFloat32":           0,
		"NewFromFloatWithExponent": 0,
	},
	FromFloatMethods: map[string]int{},
	ToFloat: map[string]bool{
		"Float64":        true,
		"InexactFloat64": true,
	},
	FromString: map[string]int{
		"NewFromString":     0,
		"RequireFromString": 0,
	},
}

// Libraries is every decimal library the rules recognise.
var Libraries = []Library{shopspring}

// FromFloatArg reports whether call builds a decimal from a float, and returns
// the float argument and the function or method called. The callee is
// resolved through the type information (typeutil.StaticCallee, which also
// sees through parentheses), so aliased and dot imports match and a
// same-named function in another package does not.
func FromFloatArg(info *types.Info, call *ast.CallExpr) (arg ast.Expr, fn *types.Func, ok bool) {
	fn = typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil {
		return nil, nil, false
	}
	for i := range Libraries {
		lib := &Libraries[i]
		if fn.Pkg().Path() != lib.Path {
			continue
		}
		var idx int
		var found bool
		if recv := fn.Signature().Recv(); recv == nil {
			idx, found = lib.FromFloat[fn.Name()]
		} else if lib.isType(recv.Type()) {
			idx, found = lib.FromFloatMethods[fn.Name()]
			// A method expression, (*T).M(d, f), passes the receiver as
			// the first argument.
			if sel, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSel {
				if s := info.Selections[sel]; s != nil && s.Kind() == types.MethodExpr {
					idx++
				}
			}
		}
		if !found || idx >= len(call.Args) {
			return nil, nil, false
		}
		return call.Args[idx], fn, true
	}
	return nil, nil, false
}

// FromStringArg reports whether call parses a decimal from a string, and
// returns the string argument and the function called. The callee is
// resolved like FromFloatArg's.
func FromStringArg(info *types.Info, call *ast.CallExpr) (arg ast.Expr, fn *types.Func, ok bool) {
	fn = typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Signature().Recv() != nil {
		return nil, nil, false
	}
	for i := range Libraries {
		lib := &Libraries[i]
		if fn.Pkg().Path() != lib.Path {
			continue
		}
		idx, found := lib.FromString[fn.Name()]
		if !found || idx >= len(call.Args) {
			return nil, nil, false
		}
		return call.Args[idx], fn, true
	}
	return nil, nil, false
}

// IsToFloatCall reports whether call is a method of a decimal type whose first
// result is a float, such as Decimal.Float64 or Decimal.InexactFloat64.
func IsToFloatCall(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil {
		return false
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	for i := range Libraries {
		lib := &Libraries[i]
		if fn.Pkg().Path() == lib.Path && lib.isType(recv.Type()) && lib.ToFloat[fn.Name()] {
			return true
		}
	}
	return false
}

// isType reports whether the receiver type t, after unaliasing and
// dereferencing a pointer, is the library's decimal type. Methods may have
// value or pointer receivers. A method's receiver is declared in the method's
// own package, which the callers have already matched to lib.Path.
func (lib *Library) isType(t types.Type) bool {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, _ := t.(*types.Named)
	return named != nil && named.Obj().Name() == lib.TypeName
}
