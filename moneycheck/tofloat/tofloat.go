// Package tofloat flags a float taken out of a decimal and then used as if it
// still were one: in float arithmetic, truncated by an integer conversion, or
// passed back into a decimal constructor. The float is only the nearest binary
// value, so each of these brings binary error back into an exact amount.
package tofloat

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

// Settings configures the tofloat analyzer.
type Settings struct {
	// Plugin is the name golangci-lint registers the plugin under; a //nolint
	// directive must name it (not the analyzer) to suppress a diagnostic.
	Plugin       string
	Enabled      bool
	IncludeTests bool // also check _test.go files
	// FromFloat says the fromfloat rule is enabled. A decimal constructor
	// call fromfloat reports, and the arithmetic it blames, are then left to
	// it.
	FromFloat bool
	// MinorUnits says the minorunits rule is enabled. An integer conversion
	// minorunits reports, and the scaling it truncates, are then left to it.
	MinorUnits bool
	// Money is the shared money configuration minorunits judges with:
	// tofloat needs it to see what minorunits reports.
	Money moneysrc.Config
}

// NewAnalyzer builds the tofloat analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	// The plugin validates the configuration before it gets here; a malformed
	// one from another caller fails the run instead of matching nothing.
	m, err := moneysrc.NewMatcher(settings.Money)
	c := &checker{settings: settings, matcher: m, err: err}
	return &analysis.Analyzer{
		Name: "tofloat",
		Doc:  "flag floats taken out of a decimal and then used in arithmetic, truncated to an integer, or turned back into a decimal",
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

		directives := nolint.Collect(c.settings.Plugin, pass.Fset, file)
		for _, decl := range file.Decls {
			// A local is only traced within the function that declares it; a
			// package-level declaration has none.
			c.walk(pass, directives, decl)
		}
	}

	return nil, nil
}

// walk checks the nodes under root, a declaration or function literal, with
// its own tracer: a closure reading an outer local sees it as unknown.
func (c *checker) walk(pass *analysis.Pass, directives nolint.Info, root ast.Node) {
	info := pass.TypesInfo
	t := moneysrc.NewFuncTracer(info, c.matcher, root)
	owned := owner.Collect(info, t, root, owner.Enabled{FromFloat: c.settings.FromFloat, MinorUnits: c.settings.MinorUnits})
	// The nodes of a rounded scaling of a money sum,
	// math.Round((f + g) * 100), found on the way down: the walk meets the
	// rounding call before the sum under it.
	sanctioned := map[ast.Node]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok && n != root {
			c.walk(pass, directives, lit)
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			for _, s := range floatentry.Sanctioned(info, t, call) {
				sanctioned[s] = true
			}
		}
		if sanctioned[n] {
			return true
		}
		f, ok := find(info, t, n)
		// What an enabled owner reports is left to it: the constructor call
		// or conversion itself, and the arithmetic or scaling inside it or
		// in the local it reaches through.
		if !ok || owned.ByFromFloat(n) || owned.ByMinorUnits(n) {
			return true
		}
		// Honor //nolint only after confirming the node is one we would report.
		if !directives.Suppresses(pass.Fset, n) {
			pass.Reportf(n.Pos(), "%s (%s)", f.message(), tag)
		}
		return true
	})
}
