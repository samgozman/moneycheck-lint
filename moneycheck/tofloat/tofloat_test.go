package tofloat_test

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/tofloat"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// plugin is the name the analyzer receives from plugin.go; //nolint directives
// in the fixtures name it.
const plugin = "moneycheck"

// defaults mirrors what plugin.go builds from an empty settings block.
func defaults() tofloat.Settings {
	return tofloat.Settings{Plugin: plugin, Enabled: true, FromFloat: true, MinorUnits: true}
}

// TestToFloat: a float taken out of a decimal and used in arithmetic,
// converted to an integer, or passed back into a decimal constructor is
// reported, also through aliased and dot imports; comparing, formatting,
// returning and storing it are not.
func TestToFloat(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()),
		"tofloatfixtures/flagged", "tofloatfixtures/benign",
		"tofloatfixtures/aliased", "tofloatfixtures/dotimport")
}

// TestToFloat_Scaling: scaling by a power of ten, and an integer conversion of
// it, are left to minorunits; more arithmetic on the scaled value is reported.
func TestToFloat_Scaling(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()), "tofloatfixtures/scaling")
}

// TestToFloat_Deferred: arithmetic that fromfloat or minorunits reports is
// left to them while they are enabled.
func TestToFloat_Deferred(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()), "tofloatfixtures/deferred")
}

// TestToFloat_NotDeferred: with fromfloat and minorunits disabled, tofloat
// reports that arithmetic itself.
func TestToFloat_NotDeferred(t *testing.T) {
	s := defaults()
	s.FromFloat = false
	s.MinorUnits = false
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(s), "tofloatfixtures/notdeferred")
}

// TestToFloat_Traced: a local variable is looked through to its assignments.
func TestToFloat_Traced(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()), "tofloatfixtures/traced")
}

// TestToFloat_Unknown: a float of unknown origin is left alone.
func TestToFloat_Unknown(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()), "tofloatfixtures/unknown")
}

// TestToFloat_InvalidConfig: a malformed money type fails the run rather
// than matching nothing.
func TestToFloat_InvalidConfig(t *testing.T) {
	s := defaults()
	s.Money = moneysrc.Config{Types: []string{"Amount"}}
	_, err := tofloat.NewAnalyzer(s).Run(&analysis.Pass{})
	if err == nil || !strings.HasPrefix(err.Error(), "tofloat: ") || !strings.Contains(err.Error(), `"Amount"`) {
		t.Fatalf("Run error = %v, want one naming the analyzer and the bad entry", err)
	}
}

// TestToFloat_Disabled: with Enabled off, nothing is reported.
func TestToFloat_Disabled(t *testing.T) {
	s := defaults()
	s.Enabled = false
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(s), "tofloatfixtures/disabled")
}

// TestToFloat_TestsSkipped: by default _test.go files are not checked.
func TestToFloat_TestsSkipped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()), "tofloatfixtures/tests")
}

// TestToFloat_IncludeTests: with IncludeTests on, _test.go files are checked too.
func TestToFloat_IncludeTests(t *testing.T) {
	s := defaults()
	s.IncludeTests = true
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(s), "tofloatfixtures/includetests")
}

// TestToFloat_Nolint: line, //nolint:all and file-level directives suppress.
func TestToFloat_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tofloat.NewAnalyzer(defaults()),
		"tofloatfixtures/nolint", "tofloatfixtures/nolintall", "tofloatfixtures/nolintfile")
}
