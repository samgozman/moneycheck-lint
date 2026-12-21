package fromfloat_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/moneycheck-lint/moneycheck/fromfloat"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// defaults mirrors what plugin.go builds from an empty settings block.
func defaults() fromfloat.Settings {
	return fromfloat.Settings{Enabled: true}
}

// TestFromFloat: float arithmetic and float32 widening passed to a decimal
// constructor are reported, directly, through locals, and through aliased and
// dot imports; plain floats, constants and look-alikes are not.
func TestFromFloat(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()),
		"fromfloatfixtures/flagged", "fromfloatfixtures/benign",
		"fromfloatfixtures/aliased", "fromfloatfixtures/dotimport")
}

// TestFromFloat_Traced: a local variable is looked through to its assignments.
func TestFromFloat_Traced(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()), "fromfloatfixtures/traced")
}

// TestFromFloat_Unknown: a float of unknown origin is left alone.
func TestFromFloat_Unknown(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()), "fromfloatfixtures/unknown")
}

// TestFromFloat_Disabled: with Enabled off, nothing is reported.
func TestFromFloat_Disabled(t *testing.T) {
	s := defaults()
	s.Enabled = false
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(s), "fromfloatfixtures/disabled")
}

// TestFromFloat_TestsSkipped: by default _test.go files are not checked.
func TestFromFloat_TestsSkipped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()), "fromfloatfixtures/tests")
}

// TestFromFloat_IncludeTests: with IncludeTests on, _test.go files are checked too.
func TestFromFloat_IncludeTests(t *testing.T) {
	s := defaults()
	s.IncludeTests = true
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(s), "fromfloatfixtures/includetests")
}

// TestFromFloat_Nolint: the analyzer reports under a //nolint directive;
// golangci-lint, not the analyzer, filters by the plugin name.
func TestFromFloat_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()),
		"fromfloatfixtures/nolint")
}

// TestFromFloat_FromString: float arithmetic or a widened float32 formatted
// by strconv or fmt into the string a decimal is parsed from is reported, as
// through NewFromFloat; a plain float, a float32 formatted as one, and any
// string that is not one float formatted alone are not.
func TestFromFloat_FromString(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()),
		"fromfloatfixtures/fromstring", "fromfloatfixtures/fromstringbenign")
}
