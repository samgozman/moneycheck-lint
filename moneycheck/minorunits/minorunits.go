// Package minorunits flags a money value scaled to minor units by a power of
// ten and then converted to an integer without rounding. The scaled float is
// often a hair below the whole number (19.99*100 is 1998.9999999999998), and
// the conversion truncates it, losing one minor unit.
package minorunits

import (
	"fmt"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/nolint"
)

// Settings configures the minorunits analyzer.
type Settings struct {
	// Plugin is the name golangci-lint registers the plugin under; a //nolint
	// directive must name it (not the analyzer) to suppress a diagnostic.
	Plugin       string
	Enabled      bool
	IncludeTests bool // also check _test.go files
	// Money says which values hold money besides decimal-derived floats:
	// configured types and fields, and a name pattern when the names rule is
	// on.
	Money moneysrc.Config
}

// NewAnalyzer builds the minorunits analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	// The plugin validates the configuration before it gets here; a malformed
	// one from another caller fails the run instead of matching nothing.
	m, err := moneysrc.NewMatcher(settings.Money)
	c := &checker{settings: settings, matcher: m, err: err}
	return &analysis.Analyzer{
		Name: "minorunits",
		Doc:  "flag money scaled by a power of ten and converted to an integer without rounding",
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
			c.walk(pass, directives, moneysrc.NewFuncTracer(pass.TypesInfo, c.matcher, decl), decl)
		}
	}

	return nil, nil
}

// walk checks the nodes under root with tracer t. A function literal gets its
// own tracer: a closure reading an outer local sees it as unknown.
func (c *checker) walk(pass *analysis.Pass, directives nolint.Info, t *moneysrc.Tracer, root ast.Node) {
	ast.Inspect(root, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok && n != root {
			c.walk(pass, directives, moneysrc.NewFuncTracer(pass.TypesInfo, c.matcher, lit), lit)
			return false
		}
		f, ok := find(pass.TypesInfo, t, n)
		// Honor //nolint only after confirming the node is one we would report.
		if ok && !directives.Suppresses(pass.Fset, n) {
			pass.Reportf(n.Pos(), "%s (%s)", f.message(), tag)
		}
		return true
	})
}
