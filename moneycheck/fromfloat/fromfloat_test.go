package fromfloat_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/moneycheck-lint/moneycheck/fromfloat"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// plugin is the name the analyzer receives from plugin.go; //nolint directives
// in the fixtures name it.
const plugin = "moneycheck"

// defaults mirrors what plugin.go builds from an empty settings block.
func defaults() fromfloat.Settings {
	return fromfloat.Settings{Plugin: plugin, Enabled: true}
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

// TestFromFloat_Nolint: line, //nolint:all and file-level directives suppress.
func TestFromFloat_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fromfloat.NewAnalyzer(defaults()),
		"fromfloatfixtures/nolint", "fromfloatfixtures/nolintall", "fromfloatfixtures/nolintfile")
}
