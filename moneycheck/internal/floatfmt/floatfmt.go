// Package floatfmt finds the float a string expression formats: the
// strconv and fmt calls that turn one float into the text of a number, as a
// float is formatted to be parsed back into a decimal. A float formatted
// that way reaches the decimal with whatever binary error it carries, as
// through NewFromFloat.
package floatfmt

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatexpr"
)

// formatter is a function that formats the float at index float; bits is
// the index of its bitSize argument, or -1.
type formatter struct {
	float, bits int
}

var strconvFuncs = map[string]formatter{
	"FormatFloat": {float: 0, bits: 3},
	"AppendFloat": {float: 1, bits: 4},
}

// floatVerb is a Sprintf format that is one float verb and nothing else, so
// its text is the number alone. %v formats a float as %g does; %b, %x and %X
// write forms a decimal does not parse.
var floatVerb = regexp.MustCompile(`^%[+\- #0]*[0-9]*(\.[0-9]*)?[eEfFgGv]$`)

// Float reports whether e formats a single float into the text of a number,
// and returns that float and the function called: strconv.FormatFloat,
// string(strconv.AppendFloat(...)), fmt.Sprint(f) with one float argument,
// or fmt.Sprintf with a constant format that is one float verb and one
// float argument. Anything else, a format with more text or more operands,
// or a float type with its own String or Format method, is not matched.
//
// A float32 widened to float64 for FormatFloat or AppendFloat with a
// constant bitSize of 32 is formatted as the float32 it was, so the float
// returned is then the float32 itself.
func Float(info *types.Info, e ast.Expr) (float ast.Expr, fn *types.Func, ok bool) {
	e = ast.Unparen(e)
	call, isCall := e.(*ast.CallExpr)
	if !isCall {
		return nil, nil, false
	}
	// string(b) of AppendFloat's []byte.
	if tv := info.Types[call.Fun]; tv.IsType() && len(call.Args) == 1 {
		return Float(info, call.Args[0])
	}
	fn = typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || call.Ellipsis.IsValid() {
		return nil, nil, false
	}
	switch fn.Pkg().Path() {
	case "strconv":
		f, found := strconvFuncs[fn.Name()]
		// A single multi-value call can fill every parameter.
		if !found || f.bits >= len(call.Args) {
			return nil, nil, false
		}
		float = call.Args[f.float]
		if bits := info.Types[call.Args[f.bits]].Value; bits != nil && constant.Compare(bits, token.EQL, constant.MakeInt64(32)) {
			float = narrowed(info, float)
		}
		return float, fn, true
	case "fmt":
		switch {
		case fn.Name() == "Sprint" && len(call.Args) == 1:
			float = call.Args[0]
		case fn.Name() == "Sprintf" && len(call.Args) == 2 && singleVerb(info, call.Args[0]):
			float = call.Args[1]
		default:
			return nil, nil, false
		}
		if !floatexpr.IsFloat(info.TypeOf(float)) || hasFormatMethod(info.TypeOf(float)) {
			return nil, nil, false
		}
		return float, fn, true
	}
	return nil, nil, false
}

// singleVerb reports whether format is a constant string that is one float
// verb, such as "%f", "%.2f" or "%v".
func singleVerb(info *types.Info, format ast.Expr) bool {
	v := info.Types[format].Value
	return v != nil && v.Kind() == constant.String && floatVerb.MatchString(constant.StringVal(v))
}

// narrowed returns the float32 x of a conversion float64(x), or e itself.
func narrowed(info *types.Info, e ast.Expr) ast.Expr {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() {
		return e
	}
	if k, ok := floatexpr.Kind(info.TypeOf(call.Args[0])); ok && k == types.Float32 {
		return call.Args[0]
	}
	return e
}

// hasFormatMethod reports whether fmt would format a value of type t
// through its own String or Format method rather than as a float.
func hasFormatMethod(t types.Type) bool {
	ms := types.NewMethodSet(t)
	return ms.Lookup(nil, "String") != nil || ms.Lookup(nil, "Format") != nil
}
