package moneysrc

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/declib"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatexpr"
)

// Signal is a kind of evidence that a value holds money. Signals combine as
// a bit set.
type Signal uint8

const (
	// Decimal: the value came from a decimal-to-float call such as
	// Decimal.InexactFloat64.
	Decimal Signal = 1 << iota
	// Configured: the value has a configured money type or is read from a
	// configured money field.
	Configured
	// Named: the value is a numeric identifier or field whose name matches
	// the configured pattern.
	Named
	// Arith: the value is a numeric identifier or field whose name matches
	// the arithmetic-only pattern and not the Named one. It is money only as
	// an operand of float arithmetic: a trace for it looks through every float
	// conversion, since converting such a value is not where it is reported.
	Arith
)

// maxDepth bounds how deep a trace goes, so a pathological expression or a
// long chain of locals cannot make the analysis slow. Running out of depth
// means "unknown", which never reports.
const maxDepth = 32

// Match describes the source a traced value came from.
type Match struct {
	Signal Signal
	// Name is the matched identifier for Named, the "import/path.Type" or
	// "import/path.Type.Field" for Configured, and the method for Decimal.
	Name string
	Expr ast.Expr // the source expression itself
}

// assignment is one value a local variable receives: either a single
// expression, or result index of a multi-value call.
type assignment struct {
	expr  ast.Expr
	index int // -1 for a single value; otherwise the result index of expr, a call
	// end is where the assigning statement ends. Only an assignment that ends
	// before a use can reach it, which also keeps x += y from reaching its own
	// operand x.
	end token.Pos
	// scope is the innermost block or case clause holding the assigning
	// statement. A use inside it, after the assignment, runs only once the
	// assignment has: there is no branch around it on the way.
	scope ast.Node
}

// Tracer answers money questions about expressions inside one function body.
// It records the assignments to the variables declared in that body and to
// the function's named results; a parameter, package variable, or a variable
// of an enclosing function (read from a closure) has unknown origin, and a
// float of unknown origin is never money.
type Tracer struct {
	info    *types.Info
	matcher *Matcher
	assigns map[*types.Var][]assignment
	// synthetic holds the type (and, for the 1 of x++, the value) of each
	// node the tracer made up: x op y for an op-assignment x op= y, and
	// x + 1 or x - 1 for x++ or x--. Those nodes are not in info, which is
	// shared with other analyzers and must not be written to.
	synthetic map[ast.Expr]types.TypeAndValue
	// stmts maps each made-up x op y to the statement it stands for.
	stmts map[ast.Expr]ast.Stmt
}

// NewFuncTracer builds a tracer for fn, a *ast.FuncDecl or *ast.FuncLit:
// its body's locals and its named results are traced. Anything else (a
// package-level declaration, or nil) gets a tracer with no locals.
func NewFuncTracer(info *types.Info, m *Matcher, fn ast.Node) *Tracer {
	switch fn := fn.(type) {
	case *ast.FuncDecl:
		return newTracer(info, m, fn.Type, fn.Body)
	case *ast.FuncLit:
		return newTracer(info, m, fn.Type, fn.Body)
	}
	return newTracer(info, m, nil, nil)
}

// NewTracer builds a tracer for body (a FuncDecl's or FuncLit's body), not
// knowing the function's named results. A nil matcher means no configured
// types, fields or names. Nested function literals are not entered: they get
// their own tracer.
func NewTracer(info *types.Info, m *Matcher, body *ast.BlockStmt) *Tracer {
	return newTracer(info, m, nil, body)
}

func newTracer(info *types.Info, m *Matcher, ftype *ast.FuncType, body *ast.BlockStmt) *Tracer {
	if m == nil {
		m = &Matcher{}
	}
	t := &Tracer{info: info, matcher: m, assigns: map[*types.Var][]assignment{},
		synthetic: map[ast.Expr]types.TypeAndValue{}, stmts: map[ast.Expr]ast.Stmt{}}
	if body == nil {
		return t
	}
	// A named result is a local the body assigns: it starts at zero, which
	// is never money, like a var declared without a value.
	results := map[*types.Var]bool{}
	if ftype != nil && ftype.Results != nil {
		for _, f := range ftype.Results.List {
			for _, name := range f.Names {
				if v, ok := info.Defs[name].(*types.Var); ok {
					results[v] = true
				}
			}
		}
	}
	local := func(id *ast.Ident) *types.Var {
		v, _ := info.ObjectOf(id).(*types.Var)
		if v == nil || (!results[v] && (v.Pos() < body.Pos() || v.Pos() >= body.End())) {
			return nil
		}
		return v
	}
	// scopes is the stack of blocks and case clauses around the node being
	// visited.
	var scopes []ast.Node
	record := func(lhs []ast.Expr, rhs []ast.Expr, end token.Pos) {
		scope := scopes[len(scopes)-1]
		for i, l := range lhs {
			id, ok := l.(*ast.Ident)
			if !ok {
				continue // a field, element or dereference: not a local
			}
			v := local(id) // nil for "_", params and outer variables
			if v == nil {
				continue
			}
			switch {
			case len(lhs) == len(rhs):
				t.assigns[v] = append(t.assigns[v], assignment{expr: rhs[i], index: -1, end: end, scope: scope})
			case len(rhs) == 1:
				t.recordTuple(v, rhs[0], i, end, scope)
			}
		}
	}
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if scopes[len(scopes)-1] == top {
				scopes = scopes[:len(scopes)-1]
			}
			return true
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			scopes = append(scopes, n)
		case *ast.AssignStmt:
			switch n.Tok {
			case token.DEFINE, token.ASSIGN:
				record(n.Lhs, n.Rhs, n.End())
			default:
				// x op= y assigns x op y.
				if op, ok := binaryOp[n.Tok]; ok {
					bin := &ast.BinaryExpr{X: n.Lhs[0], OpPos: n.TokPos, Op: op, Y: n.Rhs[0]}
					t.synthetic[bin] = types.TypeAndValue{Type: info.TypeOf(n.Lhs[0])}
					t.stmts[bin] = n
					record(n.Lhs, []ast.Expr{bin}, n.End())
				}
			}
		case *ast.IncDecStmt:
			// x++ assigns x + 1, like x += 1.
			op := token.ADD
			if n.Tok == token.DEC {
				op = token.SUB
			}
			typ := info.TypeOf(n.X)
			one := &ast.BasicLit{ValuePos: n.TokPos, Kind: token.INT, Value: "1"}
			bin := &ast.BinaryExpr{X: n.X, OpPos: n.TokPos, Op: op, Y: one}
			t.synthetic[one] = types.TypeAndValue{Type: typ, Value: constant.MakeInt64(1)}
			t.synthetic[bin] = types.TypeAndValue{Type: typ}
			t.stmts[bin] = n
			record([]ast.Expr{n.X}, []ast.Expr{bin}, n.End())
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(n.Names))
			for i, name := range n.Names {
				names[i] = name
			}
			record(names, n.Values, n.End())
		}
		stack = append(stack, n)
		return true
	})
	return t
}

// binaryOp maps an op-assignment token to the operator it applies.
var binaryOp = map[token.Token]token.Token{
	token.ADD_ASSIGN:     token.ADD,
	token.SUB_ASSIGN:     token.SUB,
	token.MUL_ASSIGN:     token.MUL,
	token.QUO_ASSIGN:     token.QUO,
	token.REM_ASSIGN:     token.REM,
	token.AND_ASSIGN:     token.AND,
	token.OR_ASSIGN:      token.OR,
	token.XOR_ASSIGN:     token.XOR,
	token.SHL_ASSIGN:     token.SHL,
	token.SHR_ASSIGN:     token.SHR,
	token.AND_NOT_ASSIGN: token.AND_NOT,
}

// TypeOf returns the type of e like types.Info.TypeOf, and also knows the
// x op y expressions the tracer made up for op-assignments and x++, which
// Assignments can return.
func (t *Tracer) TypeOf(e ast.Expr) types.Type {
	if tv, ok := t.synthetic[e]; ok {
		return tv.Type
	}
	return t.info.TypeOf(e)
}

// Node returns where e is written: e itself, or for an x op y the tracer
// made up, the op-assignment or x++ statement it stands for. A rule reports
// that arithmetic at the statement.
func (t *Tracer) Node(e ast.Expr) ast.Node {
	if s, ok := t.stmts[e]; ok {
		return s
	}
	return e
}

// value returns e's constant value, or nil, including the 1 of a made-up
// x + 1.
func (t *Tracer) value(e ast.Expr) constant.Value {
	if tv, ok := t.synthetic[e]; ok {
		return tv.Value
	}
	return t.info.Types[e].Value
}

// recordTuple records v = result i of a multi-value call. The comma-ok forms
// (map index, type assertion, channel receive) are left unknown: none of
// them is a decimal-to-float call, and a configured type is already visible
// on v itself.
func (t *Tracer) recordTuple(v *types.Var, rhs ast.Expr, i int, end token.Pos, scope ast.Node) {
	if call, ok := ast.Unparen(rhs).(*ast.CallExpr); ok {
		t.assigns[v] = append(t.assigns[v], assignment{expr: call, index: i, end: end, scope: scope})
	}
}

// reaching returns the assignments to the local id names that end before
// id, in source order: an assignment written after a use cannot have set
// the value used. This is a source-order approximation of data flow: in a
// loop, a value assigned later in the body and read on the next iteration
// is missed, which can only leave a value unknown, never make one money.
//
// A math rounding call assigned to the local makes it a whole number, so
// the assignments before the latest such one cannot set the value used:
// in c := x * 100; c = math.Round(c), the use sees the rounded c, and in
// c := math.Round(y); c = x * 100, it sees x * 100. That holds only when the
// rounding runs on every path to the use, which is taken to be when the use
// is in the rounding's own block or case clause: one rounded in a branch
// (if cond { c = math.Round(c) }) leaves the earlier values reaching the use
// past the branch. cut is the index of the latest such rounding in the
// returned assignments, or 0. The assignments before it still count where
// rounding does not end what is traced: rounded money is still money.
func (t *Tracer) reaching(id *ast.Ident) (out []assignment, cut int) {
	v, _ := t.info.Uses[id].(*types.Var)
	for _, a := range t.assigns[v] {
		if a.end > id.Pos() {
			continue
		}
		if a.index < 0 && t.rounded(a.expr) && a.scope.Pos() <= id.Pos() && id.Pos() < a.scope.End() {
			cut = len(out)
		}
		out = append(out, a)
	}
	return out, cut
}

// after returns the assignments to the local id names that can set the
// value used: those reaching it from the latest rounding on (see reaching).
func (t *Tracer) after(id *ast.Ident) []assignment {
	as, cut := t.reaching(id)
	return as[cut:]
}

// rounded reports whether e (ignoring parentheses) is a math rounding call.
func (t *Tracer) rounded(e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	return ok && floatexpr.IsRounded(t.info, call)
}

// Assignments returns the expressions assigned to e before it, when e
// (ignoring parentheses) names a variable declared in the traced body, in
// source order. An op-assignment x op= y gives x op y, typed by TypeOf. A
// result of a multi-value call is left out: it is not an expression of its
// own. It returns nil for anything else, including a parameter or an outer
// variable.
func (t *Tracer) Assignments(e ast.Expr) []ast.Expr {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	var exprs []ast.Expr
	for _, a := range t.after(id) {
		if a.index < 0 {
			exprs = append(exprs, a.expr)
		}
	}
	return exprs
}

// Whole reports whether e's value is a whole number: an integer constant or
// value, an integer converted to float, or a math rounding call, through
// parentheses, sign, float conversions, math.Abs and locals every reaching
// assignment of which is whole.
func (t *Tracer) Whole(e ast.Expr) bool {
	return t.whole(e, map[*types.Var]bool{}, 0)
}

func (t *Tracer) whole(e ast.Expr, seen map[*types.Var]bool, depth int) bool {
	if depth > maxDepth {
		return false
	}
	e = ast.Unparen(e)
	if v := t.value(e); v != nil {
		return constant.ToInt(v).Kind() == constant.Int
	}
	if floatexpr.IsInteger(t.TypeOf(e)) {
		return true
	}
	depth++
	switch e := e.(type) {
	case *ast.UnaryExpr:
		return (e.Op == token.ADD || e.Op == token.SUB) && t.whole(e.X, seen, depth)
	case *ast.CallExpr:
		if len(e.Args) != 1 {
			return false
		}
		if tv := t.info.Types[e.Fun]; tv.IsType() {
			return floatexpr.IsFloat(tv.Type) && t.whole(e.Args[0], seen, depth)
		}
		return floatexpr.IsRounded(t.info, e) ||
			(floatexpr.MathFunc(t.info, e) == "Abs" && t.whole(e.Args[0], seen, depth))
	case *ast.Ident:
		v, _ := t.info.Uses[e].(*types.Var)
		if v == nil || seen[v] {
			return false
		}
		seen[v] = true
		as := t.after(e)
		for _, a := range as {
			if a.index >= 0 || !t.whole(a.expr, seen, depth) {
				return false
			}
		}
		return len(as) > 0
	}
	return false
}

// available drops the name signals whose pattern is not configured.
func (t *Tracer) available(signals Signal) Signal {
	if t.matcher.names == nil {
		signals &^= Named
	}
	if t.matcher.arith == nil {
		signals &^= Arith
	}
	return signals
}

// Ratio reports whether e divides by money: a / b, b money by the rules
// Money uses, is a dimensionless ratio (a share, a growth factor), not money,
// whatever a is. Money divided by a plain number is still money.
func (t *Tracer) Ratio(e ast.Expr) bool {
	bin, ok := ast.Unparen(e).(*ast.BinaryExpr)
	return ok && t.ratio(bin, 0)
}

// ratio is Ratio inside a trace: the divisor is judged with every money
// signal and a fresh cycle guard, as the trace in progress may look for
// fewer signals and has marked the locals it is following, but the depth
// carries on so nested divisions stay bounded.
func (t *Tracer) ratio(bin *ast.BinaryExpr, depth int) bool {
	if bin.Op != token.QUO {
		return false
	}
	signals := t.available(Decimal | Configured | Named)
	_, ok := t.find(bin.Y, signals, &trace{seen: map[visit]bool{}}, depth+1)
	return ok
}

// FromDecimal reports whether e's value derives from a decimal-to-float call.
func (t *Tracer) FromDecimal(e ast.Expr) bool {
	_, ok := t.Find(e, Decimal)
	return ok
}

// Money reports whether e holds money: it derives from a decimal-to-float
// call, a configured type or field, or, when a pattern is configured, a
// numeric name matching it.
func (t *Tracer) Money(e ast.Expr) bool {
	_, ok := t.Find(e, Decimal|Configured|Named)
	return ok
}

// Find traces e to the first source among the given signals. Named is
// ignored when no pattern is configured.
func (t *Tracer) Find(e ast.Expr, signals Signal) (Match, bool) {
	signals = t.available(signals)
	return t.find(e, signals, &trace{seen: map[visit]bool{}}, 0)
}

// DecimalUnchanged traces e to a decimal-to-float call like Find(e, Decimal),
// but does not pass through arithmetic: it follows parentheses, unary + and -,
// float conversions, math.Abs and locals, none of which adds binary error. A
// rule that reports arithmetic on such a value uses it to report only where
// the value first enters arithmetic, not again at every expression built on
// that result.
//
// It does follow a multiplication by a power of ten (x*100): a rule that
// exempts the scaling step itself still sees the scaled value as the decimal
// float when more arithmetic is done on it.
func (t *Tracer) DecimalUnchanged(e ast.Expr) (Match, bool) {
	st := &trace{seen: map[visit]bool{}, noArith: true, throughScaling: true}
	return t.find(e, Decimal, st, 0)
}

// FindFraction traces e like Find, but only to a source that can carry a
// fraction for a later conversion to truncate. It stops at a conversion to
// an integer type, as a value made whole on the way (float64(int64(a)) * 100)
// cannot, and passes over a configured or named source of integer type, so
// in (float64(qty) + price) * 100 it finds price. A decimal source is always
// a float, though its call may be the (float64, bool) of Float64.
func (t *Tracer) FindFraction(e ast.Expr, signals Signal) (Match, bool) {
	signals = t.available(signals)
	return t.find(e, signals, &trace{seen: map[visit]bool{}, noInteger: true}, 0)
}

// FindUnconverted traces e like Find, but only while e is still the money
// value itself. It stops at float arithmetic and at a float conversion that
// changes the underlying type, and follows parentheses, unary + and -,
// integer arithmetic and conversions, float conversions that only rename the type (float64(p) of a
// Price), math.Abs and locals. An arithmetic result is not the source even
// when it has a configured type (p*2 is a Price). A rule that reports money
// entering float uses it to report only that entry, not again at every
// expression built on it: in float64(a) * 1.5 the conversion is the entry,
// the product is not.
func (t *Tracer) FindUnconverted(e ast.Expr, signals Signal) (Match, bool) {
	return t.FindUnconvertedPast(e, signals, nil)
}

// FindUnconvertedPast traces e like FindUnconverted, but also looks through
// a scaling x * 10^n for which past (if not nil) is true: one another rule
// reports, so that the next arithmetic on the scaled value is where the
// money is reported, as in x := price * 100; x * qty.
func (t *Tracer) FindUnconvertedPast(e ast.Expr, signals Signal, past func(ast.Node) bool) (Match, bool) {
	signals = t.available(signals)
	return t.find(e, signals, &trace{seen: map[visit]bool{}, noArith: true, noFloat: true, past: past}, 0)
}

// trace is the state of one Find, FindFraction, FindUnconverted or
// DecimalUnchanged call.
type trace struct {
	seen           map[visit]bool
	noArith        bool // stop at float arithmetic instead of looking through it
	throughScaling bool // with noArith, still look through x * 10^n
	noInteger      bool // stop at a conversion to an integer type, and skip integer sources
	noFloat        bool // stop at a float conversion that is more than a rename
	// past, if not nil, says which scalings to look through even with
	// noArith.
	past func(ast.Node) bool
}

// visit keys the cycle guard: the same local can be traced again with a
// different set of signals after an integer conversion drops Decimal.
type visit struct {
	v       *types.Var
	signals Signal
}

func (t *Tracer) find(e ast.Expr, signals Signal, st *trace, depth int) (Match, bool) {
	if signals == 0 || depth > maxDepth {
		return Match{}, false
	}
	e = ast.Unparen(e)
	if t.value(e) != nil {
		return Match{}, false // a constant is exact and never money by itself
	}
	// A sign keeps the source, so follow it before matching -e by its type:
	// with noArith, -(price*2) is still the arithmetic result.
	if u, ok := e.(*ast.UnaryExpr); ok && (u.Op == token.ADD || u.Op == token.SUB) {
		return t.find(u.X, signals, st, depth+1)
	}
	// Money divided by money is a ratio, not money, even when Go types it as
	// money (p / q of two Prices is a Price). Checked before leaf for that.
	if bin, ok := e.(*ast.BinaryExpr); ok && t.ratio(bin, depth) {
		return Match{}, false
	}
	// With noArith a float arithmetic result is a new value, not the source,
	// even when it has a configured type: price*2 is a Price. Integer
	// arithmetic is exact, so a + b of two Amounts is still money.
	stop := st.noArith && t.isFloatArith(e)
	if !stop {
		if m, ok := t.leaf(e, signals); ok && (!st.noInteger || m.Signal == Decimal || floatexpr.IsFloat(t.TypeOf(e))) {
			return m, true
		}
	}
	depth++
	switch e := e.(type) {
	case *ast.BinaryExpr:
		if x, ok := floatexpr.Scaled(t.info, e); ok && (st.throughScaling || (st.past != nil && st.past(e))) {
			return t.find(x, signals, st, depth)
		}
		if floatexpr.IsArith(e.Op) && !stop {
			if m, ok := t.find(e.X, signals, st, depth); ok {
				return m, true
			}
			return t.find(e.Y, signals, st, depth)
		}
	case *ast.CallExpr:
		return t.findCall(e, signals, st, depth)
	case *ast.Ident:
		return t.findLocal(e, signals, st, depth)
	}
	return Match{}, false
}

// findCall looks through numeric conversions and math.Abs.
func (t *Tracer) findCall(call *ast.CallExpr, signals Signal, st *trace, depth int) (Match, bool) {
	if len(call.Args) != 1 {
		return Match{}, false
	}
	if tv := t.info.Types[call.Fun]; tv.IsType() {
		switch {
		case floatexpr.IsFloat(tv.Type):
			// float64(p) of a Price only renames the type, and float64(n)
			// of an integer is exact; any other float conversion is where
			// the value enters float.
			if st.noFloat && !floatexpr.Exact(t.info, call) {
				// Only an arithmetic-only name goes on: its conversion
				// is not reported, so its arithmetic is where it enters.
				signals &= Arith
			}
		case floatexpr.IsInteger(tv.Type):
			if st.noInteger {
				return Match{}, false
			}
			// A decimal-derived float stops being a float here (the rules
			// report that conversion itself), but a configured or named
			// money value is still money.
			signals &^= Decimal
		default:
			return Match{}, false
		}
		return t.find(call.Args[0], signals, st, depth)
	}
	if floatexpr.MathFunc(t.info, call) == "Abs" {
		return t.find(call.Args[0], signals, st, depth)
	}
	return Match{}, false
}

// findLocal follows a local variable to every value assigned to it: if any
// of them is money, so is the variable. A rounding assignment on every path
// to the use (see reaching) ends a decimal float, as math.Round(f) * 2 is
// whole-number arithmetic, but a configured or named money value rounded is
// still money: the assignments before the rounding are followed for those,
// unless the trace looks for a fraction to truncate, which rounding removes.
func (t *Tracer) findLocal(id *ast.Ident, signals Signal, st *trace, depth int) (Match, bool) {
	v, _ := t.info.Uses[id].(*types.Var)
	key := visit{v, signals}
	if v == nil || st.seen[key] {
		return Match{}, false
	}
	st.seen[key] = true
	as, cut := t.reaching(id)
	for i, a := range as {
		signals := signals
		if i < cut {
			if st.noInteger {
				continue
			}
			signals &^= Decimal
		}
		if a.index >= 0 {
			// Only result 0 of a to-float call is the float; result 1 of
			// Float64 is the exact flag.
			call := a.expr.(*ast.CallExpr)
			if signals&Decimal != 0 && a.index == 0 && declib.IsToFloatCall(t.info, call) {
				return Match{Signal: Decimal, Name: t.methodName(call), Expr: call}, true
			}
			continue
		}
		if m, ok := t.find(a.expr, signals, st, depth); ok {
			return m, true
		}
	}
	return Match{}, false
}

// isFloatArith reports whether e is a binary + - * / of float type.
func (t *Tracer) isFloatArith(e ast.Expr) bool {
	bin, ok := e.(*ast.BinaryExpr)
	return ok && floatexpr.IsArith(bin.Op) && floatexpr.IsFloat(t.TypeOf(bin))
}

// leaf checks e itself, without following anything, against each signal.
func (t *Tracer) leaf(e ast.Expr, signals Signal) (Match, bool) {
	if signals&Decimal != 0 {
		if call, ok := e.(*ast.CallExpr); ok && declib.IsToFloatCall(t.info, call) {
			return Match{Signal: Decimal, Name: t.methodName(call), Expr: e}, true
		}
	}
	if signals&Configured != 0 {
		if name, ok := t.configured(e); ok {
			return Match{Signal: Configured, Name: name, Expr: e}, true
		}
	}
	if signals&Named != 0 {
		if name, ok := t.named(e, t.matcher.names); ok {
			return Match{Signal: Named, Name: name, Expr: e}, true
		}
	}
	if signals&Arith != 0 {
		// A name both patterns match is Named's: reported as Named, or
		// not at all where only Arith is traced.
		if name, ok := t.named(e, t.matcher.arith); ok && (t.matcher.names == nil || !t.matcher.names.MatchString(name)) {
			return Match{Signal: Arith, Name: name, Expr: e}, true
		}
	}
	return Match{}, false
}

// configured matches a value of a configured type, or a selector reading a
// configured field.
func (t *Tracer) configured(e ast.Expr) (string, bool) {
	if key := typeKey(t.TypeOf(e)); key != "" && t.matcher.types[key] {
		return key, true
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	s := t.info.Selections[sel] // nil for a qualified identifier, pkg.Name
	if s == nil || s.Kind() != types.FieldVal {
		return "", false
	}
	// The field belongs to the struct that declares it: walk the embedding
	// path from the receiver, so a promoted field (w.Amount through an
	// embedded Transfer) and a pointer receiver both resolve to Transfer.
	owner := s.Recv()
	path := s.Index()
	for _, i := range path[:len(path)-1] {
		owner = structOf(owner).Field(i).Type()
	}
	key := typeKey(owner) + "." + sel.Sel.Name
	if t.matcher.fields[key] {
		return key, true
	}
	return "", false
}

// named matches a numeric identifier or selector whose name fits the pattern.
func (t *Tracer) named(e ast.Expr, pattern *regexp.Regexp) (string, bool) {
	var id *ast.Ident
	switch e := e.(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return "", false
	}
	typ := t.info.TypeOf(e)
	if !floatexpr.IsFloat(typ) && !floatexpr.IsInteger(typ) {
		return "", false
	}
	if !pattern.MatchString(id.Name) {
		return "", false
	}
	return id.Name, true
}

// typeKey returns "import/path.Type" for a named type, looking through
// aliases and one pointer, or "" for anything else. A generic instance keys
// by its origin.
func typeKey(t types.Type) string {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return ""
	}
	obj := named.Origin().Obj()
	return obj.Pkg().Path() + "." + obj.Name()
}

// structOf returns the struct under t, through a pointer if need be. It is
// only called on the embedding path of a field selection, where every hop is
// a struct or a pointer to one.
func structOf(t types.Type) *types.Struct {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	return t.Underlying().(*types.Struct)
}

// methodName names the to-float method call invokes; the caller has already
// resolved it with declib.IsToFloatCall.
func (t *Tracer) methodName(call *ast.CallExpr) string {
	return typeutil.StaticCallee(t.info, call).Name()
}
