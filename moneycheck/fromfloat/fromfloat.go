// Package fromfloat flags a decimal built from a float that already carries
// binary error: the result of float arithmetic, or a float32 widened to
// float64. The decimal library converts the float it is given faithfully, so
// the error baked into that float becomes part of the decimal.
package fromfloat

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/declib"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/leak"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/nolint"
)

// Settings configures the fromfloat analyzer.
type Settings struct {
	// Plugin is the name golangci-lint registers the plugin under; a //nolint
	// directive must name it (not the analyzer) to suppress a diagnostic.
	Plugin       string
	Enabled      bool
	IncludeTests bool // also check _test.go files
}

// NewAnalyzer builds the fromfloat analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	c := &checker{settings: settings}
	return &analysis.Analyzer{
		Name: "fromfloat",
		Doc:  "flag decimals built from float arithmetic or from a float32 widened to float64",
		URL:  "https://github.com/samgozman/moneycheck-lint",
		Run:  c.run,
	}
}

// checker threads the settings through the AST walk, so the analyzer keeps no
// package-level state and two configurations can run side by side.
type checker struct {
	settings Settings
}

func (c *checker) run(pass *analysis.Pass) (any, error) {
	if !c.settings.Enabled {
		return nil, nil
	}

	for _, file := range pass.Files {
		if !c.settings.IncludeTests && strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}

		directives := nolint.Collect(c.settings.Plugin, pass.Fset, file)
		for _, decl := range file.Decls {
			// A local is only traced within the function that declares it; a
			// package-level declaration has none.
			c.walk(pass, directives, moneysrc.NewFuncTracer(pass.TypesInfo, nil, decl), decl)
		}
	}

	return nil, nil
}

// walk checks the calls under root with tracer t. A function literal gets its
// own tracer: a closure reading an outer local sees it as unknown.
func (c *checker) walk(pass *analysis.Pass, directives nolint.Info, t *moneysrc.Tracer, root ast.Node) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			if n != root {
				c.walk(pass, directives, moneysrc.NewFuncTracer(pass.TypesInfo, nil, n), n)
				return false
			}
		case *ast.CallExpr:
			c.checkCall(pass, directives, t, n)
		}
		return true
	})
}

func (c *checker) checkCall(pass *analysis.Pass, directives nolint.Info, t *moneysrc.Tracer, call *ast.CallExpr) {
	// declib resolves the callee via pass.TypesInfo, so aliased and dot imports
	// match and a same-named function elsewhere does not.
	arg, fn, ok := declib.FromFloatArg(pass.TypesInfo, call)
	if !ok {
		return
	}
	k, _ := leak.Classify(pass.TypesInfo, t, arg)
	if k == leak.Clean {
		return
	}

	// Honor //nolint only after confirming the call is one we would report.
	if directives.Suppresses(pass.Fset, call) {
		return
	}

	pass.Reportf(call.Pos(), "%s.%s %s (%s)", fn.Pkg().Name(), fn.Name(), message(k), tag)
}
