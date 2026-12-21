package names_test

import (
	"regexp"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/names"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// enabled is the rule turned on with the pattern the fixtures are written
// against. The plugin leaves it off by default.
func enabled() names.Settings {
	return names.Settings{
		Enabled: true,
		Money:   moneysrc.Config{Names: regexp.MustCompile(`(?i)(amount|price)`)},
	}
}

// TestNames: numeric values whose names match, converted to float or used
// in float arithmetic, are reported once each, also through an aliased
// import; exact uses, rounded scaling, strings, constants, calls and
// non-matching names are not.
func TestNames(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()),
		"namesfixtures/flagged", "namesfixtures/benign", "namesfixtures/aliased")
}

// TestNames_Traced: local variables are looked through to their assignments.
func TestNames_Traced(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()), "namesfixtures/traced")
}

// TestNames_Unknown: a float the rule cannot trace to a matching name is
// left alone.
func TestNames_Unknown(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()), "namesfixtures/unknown")
}

// TestNames_TypesIgnored: configured money types and fields are the
// moneytypes rule's signal, not this one's.
func TestNames_TypesIgnored(t *testing.T) {
	s := enabled()
	s.Money.Types = []string{"namesfixtures/model.Cents"}
	s.Money.Fields = []string{"namesfixtures/model.Order.Weight"}
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(s), "namesfixtures/typesignored")
}

// withMoneyTypes is the rule beside moneytypes, which has model.Cents and
// model.Order.Amount configured.
func withMoneyTypes(on bool) names.Settings {
	s := enabled()
	s.Money.Types = []string{"namesfixtures/model.Cents"}
	s.Money.Fields = []string{"namesfixtures/model.Order.Amount"}
	s.MoneyTypes = on
	return s
}

// TestNames_Deferred: what moneytypes reports is left to it while it is
// enabled.
func TestNames_Deferred(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(withMoneyTypes(true)), "namesfixtures/deferred")
}

// TestNames_NotDeferred: with moneytypes disabled, a configured value with a
// matching name is reported here.
func TestNames_NotDeferred(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(withMoneyTypes(false)), "namesfixtures/notdeferred")
}

// TestNames_OwnerDeferred: the unrounded scaling minorunits reports, and the
// arithmetic fromfloat reports, are left to them while they are enabled,
// also through a local.
func TestNames_OwnerDeferred(t *testing.T) {
	s := enabled()
	s.MinorUnits, s.FromFloat = true, true
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(s), "namesfixtures/ownerdeferred")
}

// TestNames_OwnerNotDeferred: with minorunits and fromfloat disabled, the
// names rule reports what they would have.
func TestNames_OwnerNotDeferred(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()), "namesfixtures/ownernotdeferred")
}

// TestNames_InvalidConfig: the configured types are parsed too (they say what
// moneytypes and minorunits report), and a malformed one fails the run.
func TestNames_InvalidConfig(t *testing.T) {
	s := withMoneyTypes(true)
	s.Money.Types = []string{"nodot"}
	_, err := names.NewAnalyzer(s).Run(&analysis.Pass{})
	if err == nil || !strings.HasPrefix(err.Error(), "names: ") {
		t.Fatalf("Run error = %v, want one naming the analyzer", err)
	}
}

// TestNames_NoPattern: turned on without a pattern, the rule fails the run
// rather than matching nothing.
func TestNames_NoPattern(t *testing.T) {
	s := enabled()
	s.Money.Names = nil
	_, err := names.NewAnalyzer(s).Run(&analysis.Pass{})
	if err == nil || !strings.HasPrefix(err.Error(), "names: ") || !strings.Contains(err.Error(), "pattern") {
		t.Fatalf("Run error = %v, want one naming the analyzer and the missing pattern", err)
	}
	// Off, the missing pattern does not matter.
	s.Enabled = false
	if _, err := names.NewAnalyzer(s).Run(&analysis.Pass{}); err != nil {
		t.Fatalf("Run error = %v with the rule off, want nil", err)
	}
}

// TestNames_Disabled: with Enabled off, nothing is reported.
func TestNames_Disabled(t *testing.T) {
	s := enabled()
	s.Enabled = false
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(s), "namesfixtures/disabled")
}

// TestNames_TestsSkipped: by default _test.go files are not checked.
func TestNames_TestsSkipped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()), "namesfixtures/tests")
}

// TestNames_IncludeTests: with IncludeTests on, _test.go files are checked
// too.
func TestNames_IncludeTests(t *testing.T) {
	s := enabled()
	s.IncludeTests = true
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(s), "namesfixtures/includetests")
}

// TestNames_Nolint: the analyzer reports under a //nolint directive;
// golangci-lint, not the analyzer, filters by the plugin name.
func TestNames_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()),
		"namesfixtures/nolint")
}

// TestNames_Ratio: money divided by money is a ratio, not money; money
// divided by a plain number still is.
func TestNames_Ratio(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(enabled()), "namesfixtures/ratio")
}

// TestNames_Arithmetic: a name only the arithmetic pattern matches is
// reported in float arithmetic, not when converted to float; one the main
// pattern matches too behaves as before.
func TestNames_Arithmetic(t *testing.T) {
	s := enabled()
	s.Money.ArithNames = regexp.MustCompile(`(?i)(rate|price)`)
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(s), "namesfixtures/arithmetic")
}

// TestNames_ArithmeticOnly: the arithmetic pattern alone turns the rule on.
func TestNames_ArithmeticOnly(t *testing.T) {
	s := enabled()
	s.Money.Names = nil
	s.Money.ArithNames = regexp.MustCompile(`(?i)rate`)
	analysistest.Run(t, analysistest.TestData(), names.NewAnalyzer(s), "namesfixtures/arithmeticonly")
}
