// Package names flags a numeric value whose name matches the configured
// pattern, such as amount or o.Price, taken into float: converted to a
// float type, or used as an operand of float arithmetic. It is moneytypes
// for a codebase that keeps money in plain numeric types: a name is only a
// guess, so the rule is opt-in and needs a pattern.
package names

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatentry"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/nolint"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/owner"
)

// Settings configures the names analyzer.
type Settings struct {
	// Plugin is the name golangci-lint registers the plugin under; a //nolint
	// directive must name it (not the analyzer) to suppress a diagnostic.
	Plugin       string
	Enabled      bool
	IncludeTests bool // also check _test.go files
	// Money is the shared money configuration. Only its name pattern marks
	// money for this rule (configured types and fields are the moneytypes
	// rule's signal); all of it is how the rules this one defers to judge.
	Money moneysrc.Config
	// MoneyTypes says the moneytypes rule is enabled. What it reports, a
	// configured type or field entering float, is then left to it, even
	// when the name matches too.
	MoneyTypes bool
	// MinorUnits says the minorunits rule is enabled. The unrounded scaling
	// in an integer conversion that minorunits reports is then left to it.
	MinorUnits bool
	// FromFloat says the fromfloat rule is enabled. A decimal constructor
	// call fromfloat reports, and the arithmetic it blames, are then left to
	// it.
	FromFloat bool
}

// errNoPattern is returned when the rule is on without a pattern, which
// would otherwise match nothing in silence.
var errNoPattern = errors.New("a names pattern is required when the rule is enabled")

// NewAnalyzer builds the names analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	// The plugin validates the configuration and refuses an enabled rule
	// without a pattern; another caller gets the error from the run instead
	// of a rule that matches nothing.
	m, err := moneysrc.NewMatcher(settings.Money)
	if err == nil && settings.Money.Names == nil {
		err = errNoPattern
	}
	c := &checker{settings: settings, matcher: m, err: err}
	return &analysis.Analyzer{
		Name: "names",
		Doc:  "flag numeric values with money-like names converted to float or used in float arithmetic",
		URL:  "https://github.com/samgozman/moneycheck-lint",
		Run:  c.run,
	}
}

// checker threads the settings through the AST walk, so the analyzer keeps no
// package-level state and two configurations can run side by side.
type checker struct {
	settings Settings
	matcher  *moneysrc.Matcher
	err      error // a malformed configuration or a missing pattern
}

func (c *checker) run(pass *analysis.Pass) (any, error) {
	if !c.settings.Enabled {
		return nil, nil
	}
	if c.err != nil {
		return nil, fmt.Errorf("%s: %w", tag, c.err)
	}

	for _, file := range pass.Files {
		if !c.settings.IncludeTests && strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}

		w := &walker{pass: pass, directives: nolint.Collect(c.settings.Plugin, pass.Fset, file), exempt: map[ast.Node]bool{}}
		for _, decl := range file.Decls {
			// A local is only traced within the function that declares it; a
			// package-level declaration has none.
			c.walk(w, decl)
		}
	}

	return nil, nil
}

// walker is the per-file state of the walk.
type walker struct {
	pass       *analysis.Pass
	directives nolint.Info
	// exempt holds the nodes of a rounded scaling, math.Round(amount * 100),
	// found on the way down: the walk meets the rounding call before the
	// scaling and the conversion under it.
	exempt map[ast.Node]bool
}

// ownedByMoneyTypes reports whether moneytypes is enabled and reports n
// itself: a configured type or field entering float there. The rounded
// scaling both rules exempt never gets here.
func (c *checker) ownedByMoneyTypes(info *types.Info, t *moneysrc.Tracer, n ast.Node, past func(ast.Node) bool) bool {
	if !c.settings.MoneyTypes {
		return false
	}
	_, _, ok := floatentry.Find(info, t, n, moneysrc.Configured, past)
	return ok
}

// walk checks the nodes under root, a declaration or function literal, with
// its own tracer: a closure reading an outer local sees it as unknown.
func (c *checker) walk(w *walker, root ast.Node) {
	info := w.pass.TypesInfo
	t := moneysrc.NewFuncTracer(info, c.matcher, root)
	owned := owner.Collect(info, t, root, owner.Enabled{FromFloat: c.settings.FromFloat, MinorUnits: c.settings.MinorUnits})
	ast.Inspect(root, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok && n != root {
			c.walk(w, lit)
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			for _, s := range floatentry.Sanctioned(info, t, call) {
				w.exempt[s] = true
			}
		}
		// The unrounded scaling minorunits reports, and what fromfloat
		// reports, are theirs, as for moneytypes.
		if w.exempt[n] || owned.Scaling(n) || owned.ByFromFloat(n) {
			return true
		}
		f, ok := find(info, t, n, owned.Scaling)
		if !ok || c.ownedByMoneyTypes(info, t, n, owned.Scaling) {
			return true
		}
		// Honor //nolint only after confirming the node is one we would report.
		if !w.directives.Suppresses(w.pass.Fset, n) {
			w.pass.Reportf(n.Pos(), "%s (%s)", f.message(), tag)
		}
		return true
	})
}
