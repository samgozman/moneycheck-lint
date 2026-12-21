package minorunits_test

import (
	"regexp"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/minorunits"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// defaults mirrors what plugin.go builds from an empty settings block.
func defaults() minorunits.Settings {
	return minorunits.Settings{Enabled: true}
}

// TestMinorUnits: a decimal float scaled by a power of ten and converted to an
// integer without rounding is reported, also through aliased and dot imports;
// rounded conversions and look-alikes are not.
func TestMinorUnits(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(defaults()),
		"minorunitsfixtures/flagged", "minorunitsfixtures/benign",
		"minorunitsfixtures/aliased", "minorunitsfixtures/dotimport")
}

// TestMinorUnits_Traced: local variables are looked through to their
// assignments.
func TestMinorUnits_Traced(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(defaults()), "minorunitsfixtures/traced")
}

// TestMinorUnits_Unknown: a float of unknown origin is left alone, and so are
// configured types, fields and names while nothing is configured.
func TestMinorUnits_Unknown(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(defaults()), "minorunitsfixtures/unknown")
}

// TestMinorUnits_Configured: configured money types and fields are money.
func TestMinorUnits_Configured(t *testing.T) {
	s := defaults()
	s.Money = moneysrc.Config{
		Types:  []string{"minorunitsfixtures/model.Amount", "minorunitsfixtures/model.Cents"},
		Fields: []string{"minorunitsfixtures/model.Transfer.Total", "minorunitsfixtures/model.Transfer.Count"},
	}
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(s), "minorunitsfixtures/configured")
}

// TestMinorUnits_Named: with the names rule's pattern, a numeric name that
// matches it is money.
func TestMinorUnits_Named(t *testing.T) {
	s := defaults()
	s.Money = moneysrc.Config{Names: regexp.MustCompile(`(?i)amount`)}
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(s), "minorunitsfixtures/named")
}

// TestMinorUnits_InvalidConfig: a malformed type fails the run rather than
// matching nothing.
func TestMinorUnits_InvalidConfig(t *testing.T) {
	s := defaults()
	s.Money = moneysrc.Config{Types: []string{"Amount"}}
	_, err := minorunits.NewAnalyzer(s).Run(&analysis.Pass{})
	if err == nil || !strings.HasPrefix(err.Error(), "minorunits: ") || !strings.Contains(err.Error(), `"Amount"`) {
		t.Fatalf("Run error = %v, want one naming the analyzer and the bad entry", err)
	}
}

// TestMinorUnits_Disabled: with Enabled off, nothing is reported.
func TestMinorUnits_Disabled(t *testing.T) {
	s := defaults()
	s.Enabled = false
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(s), "minorunitsfixtures/disabled")
}

// TestMinorUnits_TestsSkipped: by default _test.go files are not checked.
func TestMinorUnits_TestsSkipped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(defaults()), "minorunitsfixtures/tests")
}

// TestMinorUnits_IncludeTests: with IncludeTests on, _test.go files are
// checked too.
func TestMinorUnits_IncludeTests(t *testing.T) {
	s := defaults()
	s.IncludeTests = true
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(s), "minorunitsfixtures/includetests")
}

// TestMinorUnits_Nolint: the analyzer reports under a //nolint directive;
// golangci-lint, not the analyzer, filters by the plugin name.
func TestMinorUnits_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(defaults()),
		"minorunitsfixtures/nolint")
}

// TestMinorUnits_Ratio: a scaled ratio of two money values is not money;
// money divided by a plain number still is.
func TestMinorUnits_Ratio(t *testing.T) {
	s := defaults()
	s.Money = moneysrc.Config{
		Types:  []string{"minorunitsfixtures/model.Amount"},
		Fields: []string{"minorunitsfixtures/model.Transfer.Total"},
	}
	analysistest.Run(t, analysistest.TestData(), minorunits.NewAnalyzer(s), "minorunitsfixtures/ratio")
}
