// Package moneycheck is a golangci-lint module plugin that catches money
// handled as binary floats: decimals built from float arithmetic (fromfloat),
// floats taken out of a decimal and computed with (tofloat), scaled money
// truncated to integer minor units (minorunits), and, opt-in, configured money
// types or money-like names taken into float (moneytypes, names).
//
// It registers the plugin, decodes and validates the settings block, and
// builds one analyzer per rule.
package moneycheck

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/samgozman/moneycheck-lint/moneycheck/fromfloat"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
	"github.com/samgozman/moneycheck-lint/moneycheck/minorunits"
	"github.com/samgozman/moneycheck-lint/moneycheck/moneytypes"
	"github.com/samgozman/moneycheck-lint/moneycheck/names"
	"github.com/samgozman/moneycheck-lint/moneycheck/tofloat"
)

// name is the linter name golangci-lint knows this plugin by: the key under
// linters.settings.custom in .golangci.yml, and the name a //nolint directive
// must use. Analyzers receive it through their settings, since they cannot
// import this package without an import cycle.
const name = "moneycheck"

func init() {
	register.Plugin(name, New)
}

// Settings is the shape of the `settings:` block under this plugin in .golangci.yml.
// Options shared by several rules sit at the top level; each rule has its own
// nested block, named after its analyzer.
type Settings struct {
	// MoneyTypes are fully qualified types that hold money, such as
	// "example.com/pay.Amount".
	MoneyTypes []string `json:"money-types"`
	// MoneyFields are fully qualified struct fields that hold money, such as
	// "example.com/api.Transfer.Amount".
	MoneyFields []string `json:"money-fields"`
	// IncludeTests also checks _test.go files (default false): tests compute
	// expected values with floats on purpose.
	IncludeTests *bool `json:"include-tests"`

	FromFloat  RuleSettings `json:"fromfloat"`
	ToFloat    RuleSettings `json:"tofloat"`
	MinorUnits RuleSettings `json:"minorunits"`
	// MoneyTypesRule is the moneytypes block; the name keeps it apart from
	// the shared MoneyTypes list.
	MoneyTypesRule RuleSettings  `json:"moneytypes"`
	Names          NamesSettings `json:"names"`
}

// RuleSettings is the block every rule has.
// Pointers distinguish "unset" (use the default) from an explicit false.
type RuleSettings struct {
	Enabled *bool `json:"enabled"`
}

// NamesSettings is the names block: a pattern that marks numeric identifiers
// and fields as money by name, for the names rule and for minorunits. It is
// off by default, since a name is only a guess.
type NamesSettings struct {
	Enabled *bool `json:"enabled"`
	// Pattern is a regular expression matched against the identifier or
	// field name. Required when Enabled is true.
	Pattern *string `json:"pattern"`
}

type plugin struct {
	settings Settings
	// money is the validated money configuration the rules share; its Names
	// pattern is set only when the names block is enabled.
	money moneysrc.Config
}

var _ register.LinterPlugin = (*plugin)(nil)

// New decodes the plugin's settings block and validates it: an unknown key,
// a type or field name without the dots that separate its parts, or an
// invalid names pattern fails the run. A well-formed name that does not
// exist cannot be told apart here and matches nothing. golangci-lint calls
// it once per run.
func New(raw any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](raw)
	if err != nil {
		return nil, err
	}
	money, err := moneyConfig(s)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if _, err := moneysrc.NewMatcher(money); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &plugin{settings: s, money: money}, nil
}

// moneyConfig builds the money configuration from the shared settings and
// the names block. A pattern is compiled whenever it is set, so a typo fails
// the run even while the names block is off, but it only marks money when
// the block is enabled.
func moneyConfig(s Settings) (moneysrc.Config, error) {
	c := moneysrc.Config{Types: s.MoneyTypes, Fields: s.MoneyFields}
	var pattern *regexp.Regexp
	if s.Names.Pattern != nil {
		re, err := regexp.Compile(*s.Names.Pattern)
		if err != nil {
			return c, fmt.Errorf("names.pattern: %w", err)
		}
		pattern = re
	}
	if deref(s.Names.Enabled, false) {
		if pattern == nil || pattern.String() == "" {
			return c, errors.New("names.pattern is required when names is enabled")
		}
		c.Names = pattern
	}
	return c, nil
}

// deref returns *p when set, or def when the pointer is nil, keeping each
// default next to the field it applies to.
func deref[T any](p *T, def T) T {
	if p != nil {
		return *p
	}
	return def
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	r := p.rules()
	return []*analysis.Analyzer{
		fromfloat.NewAnalyzer(r.fromFloat),
		tofloat.NewAnalyzer(r.toFloat),
		minorunits.NewAnalyzer(r.minorUnits),
		moneytypes.NewAnalyzer(r.moneyTypes),
		names.NewAnalyzer(r.names),
	}, nil
}

// rules holds each analyzer's settings, as BuildAnalyzers passes them.
type rules struct {
	fromFloat  fromfloat.Settings
	toFloat    tofloat.Settings
	minorUnits minorunits.Settings
	moneyTypes moneytypes.Settings
	names      names.Settings
}

// rules resolves the decoded settings into each analyzer's settings,
// applying the defaults.
func (p *plugin) rules() rules {
	s := p.settings
	includeTests := deref(s.IncludeTests, false)
	// Each enabled flag is read once: it turns its rule on, and tells the
	// rules that would also see that rule's pattern to leave it to its owner.
	fromFloat := deref(s.FromFloat.Enabled, true)
	minorUnits := deref(s.MinorUnits.Enabled, true)
	moneyTypes := deref(s.MoneyTypesRule.Enabled, false)
	return rules{
		fromFloat: fromfloat.Settings{
			Plugin:       name,
			Enabled:      fromFloat,
			IncludeTests: includeTests,
		},
		toFloat: tofloat.Settings{
			Plugin:       name,
			Enabled:      deref(s.ToFloat.Enabled, true),
			IncludeTests: includeTests,
			FromFloat:    fromFloat,
			MinorUnits:   minorUnits,
			Money:        p.money,
		},
		minorUnits: minorunits.Settings{
			Plugin:       name,
			Enabled:      minorUnits,
			IncludeTests: includeTests,
			Money:        p.money,
		},
		// Off by default: it reports every float use of a configured value,
		// which a codebase that keeps some money in float on purpose cannot
		// pass.
		moneyTypes: moneytypes.Settings{
			Plugin:       name,
			Enabled:      moneyTypes,
			IncludeTests: includeTests,
			Money:        p.money,
			MinorUnits:   minorUnits,
			FromFloat:    fromFloat,
		},
		// Off by default, and needs a pattern: a name is only a guess. Its
		// pattern reaches p.money only when the block is enabled.
		names: names.Settings{
			Plugin:       name,
			Enabled:      deref(s.Names.Enabled, false),
			IncludeTests: includeTests,
			Money:        p.money,
			MoneyTypes:   moneyTypes,
			MinorUnits:   minorUnits,
			FromFloat:    fromFloat,
		},
	}
}

func (p *plugin) GetLoadMode() string {
	// The rules resolve calls, types and fields through pass.TypesInfo.
	return register.LoadModeTypesInfo
}
