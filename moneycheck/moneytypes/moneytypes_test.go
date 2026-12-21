package moneytypes_test

import (
	"regexp"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/moneytypes"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// money is the configuration the fixtures are written against: the types and
// fields declared in testdata/model.
func money() moneysrc.Config {
	return moneysrc.Config{
		Types:  []string{"moneytypesfixtures/model.Amount", "moneytypesfixtures/model.Price"},
		Fields: []string{"moneytypesfixtures/model.Transfer.Amount", "moneytypesfixtures/model.Transfer.Fee"},
	}
}

// enabled is the rule turned on with the fixtures' configuration, beside
// minorunits and fromfloat as the plugin builds it. The plugin leaves it off
// by default.
func enabled() moneytypes.Settings {
	return moneytypes.Settings{Enabled: true, Money: money(), MinorUnits: true, FromFloat: true}
}

// TestMoneyTypes: configured types and fields converted to float or used in
// float arithmetic are reported once each, also through an aliased import;
// exact uses, rounded scaling and look-alikes are not.
func TestMoneyTypes(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()),
		"moneytypesfixtures/flagged", "moneytypesfixtures/benign", "moneytypesfixtures/aliased")
}

// TestMoneyTypes_Unknown: a float the rule cannot trace to a configured type
// or field is left alone.
func TestMoneyTypes_Unknown(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()), "moneytypesfixtures/unknown")
}

// TestMoneyTypes_Deferred: the unrounded scaling minorunits reports, and the
// arithmetic fromfloat reports, are left to them while they are enabled,
// also through a local.
func TestMoneyTypes_Deferred(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()), "moneytypesfixtures/deferred")
}

// TestMoneyTypes_NotDeferred: with minorunits and fromfloat disabled,
// moneytypes reports what they would have.
func TestMoneyTypes_NotDeferred(t *testing.T) {
	s := enabled()
	s.MinorUnits, s.FromFloat = false, false
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(s), "moneytypesfixtures/notdeferred")
}

// TestMoneyTypes_Traced: local variables are looked through to their
// assignments.
func TestMoneyTypes_Traced(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()), "moneytypesfixtures/traced")
}

// TestMoneyTypes_Empty: turned on with nothing configured, the rule has no
// money to look for.
func TestMoneyTypes_Empty(t *testing.T) {
	s := enabled()
	s.Money = moneysrc.Config{}
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(s), "moneytypesfixtures/empty")
}

// TestMoneyTypes_NamesIgnored: a names pattern in the configuration is the
// names rule's signal, not this one's.
func TestMoneyTypes_NamesIgnored(t *testing.T) {
	s := enabled()
	s.Money.Names = regexp.MustCompile(`(?i)amount|price|fee`)
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(s), "moneytypesfixtures/named")
}

// TestMoneyTypes_InvalidConfig: a malformed field fails the run rather than
// matching nothing.
func TestMoneyTypes_InvalidConfig(t *testing.T) {
	s := enabled()
	s.Money = moneysrc.Config{Fields: []string{"Transfer.Amount"}}
	_, err := moneytypes.NewAnalyzer(s).Run(&analysis.Pass{})
	if err == nil || !strings.HasPrefix(err.Error(), "moneytypes: ") || !strings.Contains(err.Error(), `"Transfer.Amount"`) {
		t.Fatalf("Run error = %v, want one naming the analyzer and the bad entry", err)
	}
}

// TestMoneyTypes_Disabled: with Enabled off, nothing is reported.
func TestMoneyTypes_Disabled(t *testing.T) {
	s := enabled()
	s.Enabled = false
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(s), "moneytypesfixtures/disabled")
}

// TestMoneyTypes_TestsSkipped: by default _test.go files are not checked.
func TestMoneyTypes_TestsSkipped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()), "moneytypesfixtures/tests")
}

// TestMoneyTypes_IncludeTests: with IncludeTests on, _test.go files are
// checked too.
func TestMoneyTypes_IncludeTests(t *testing.T) {
	s := enabled()
	s.IncludeTests = true
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(s), "moneytypesfixtures/includetests")
}

// TestMoneyTypes_Nolint: the analyzer reports under a //nolint directive;
// golangci-lint, not the analyzer, filters by the plugin name.
func TestMoneyTypes_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()),
		"moneytypesfixtures/nolint")
}

// TestMoneyTypes_Ratio: money divided by money is a ratio, not money; money
// divided by a plain number still is.
func TestMoneyTypes_Ratio(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), moneytypes.NewAnalyzer(enabled()), "moneytypesfixtures/ratio")
}
