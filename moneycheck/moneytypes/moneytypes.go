// Package moneytypes flags a configured money type or field taken into
// float: converted to a float type, or used as an operand of float
// arithmetic. A binary float cannot hold most decimal fractions exactly, so
// money that enters float picks up rounding error. The rule is opt-in: it
// only knows the types and fields the configuration names.
package moneytypes

import (
	"fmt"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatentry"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/nolint"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/owner"
)

// Settings configures the moneytypes analyzer.
type Settings struct {
	// Plugin is the name golangci-lint registers the plugin under; a //nolint
	// directive must name it (not the analyzer) to suppress a diagnostic.
	Plugin       string
	Enabled      bool
	IncludeTests bool // also check _test.go files
	// Money is the shared money configuration. Only its types and fields
	// mark money for this rule (a name pattern is the names rule's signal);
	// all of it is how minorunits judges what it reports.
	Money moneysrc.Config
	// MinorUnits says the minorunits rule is enabled. The unrounded scaling
	// in an integer conversion that minorunits reports is then left to it.
	MinorUnits bool
	// FromFloat says the fromfloat rule is enabled. A decimal constructor
	// call fromfloat reports, and the arithmetic it blames, are then left to
	// it.
	FromFloat bool
}

// NewAnalyzer builds the moneytypes analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	// The plugin validates the configuration before it gets here; a malformed
	// one from another caller fails the run instead of matching nothing.
	m, err := moneysrc.NewMatcher(settings.Money)
	c := &checker{settings: settings, matcher: m, err: err}
	return &analysis.Analyzer{
		Name: "moneytypes",
		Doc:  "flag configured money types and fields converted to float or used in float arithmetic",
		URL:  "https://github.com/samgozman/moneycheck-lint",
		Run:  c.run,
	}
}

// checker threads the settings through the AST walk, so the analyzer keeps no
// package-level state and two configurations can run side by side.
type checker struct {
	settings Settings
	matcher  *moneysrc.Matcher
	err      error // from building matcher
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
	// exempt holds the nodes of a rounded scaling, math.Round(float64(p) *
	// 100), found on the way down: the walk meets the rounding call before
	// the scaling and the conversion under it.
	exempt map[ast.Node]bool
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
		// reports, are theirs. Other arithmetic inside an integer
		// conversion, p + q in int64((p + q) * 100), is still this rule's.
		if w.exempt[n] || owned.Scaling(n) || owned.ByFromFloat(n) {
			return true
		}
		f, ok := find(info, t, n, owned.Scaling)
		// Honor //nolint only after confirming the node is one we would report.
		if ok && !w.directives.Suppresses(w.pass.Fset, n) {
			w.pass.Reportf(n.Pos(), "%s (%s)", f.message(), tag)
		}
		return true
	})
}
