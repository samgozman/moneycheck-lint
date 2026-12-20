package moneycheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// build decodes raw through New, checks the analyzers it builds, and returns the plugin.
func build(t *testing.T, raw any) *plugin {
	t.Helper()
	lp, err := New(raw)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	analyzers, err := lp.BuildAnalyzers()
	if err != nil {
		t.Fatalf("BuildAnalyzers: %v", err)
	}
	want := []string{"fromfloat", "tofloat", "minorunits", "moneytypes"}
	if len(analyzers) != len(want) {
		t.Fatalf("BuildAnalyzers returned %d analyzers, want %d", len(analyzers), len(want))
	}
	for i, name := range want {
		if got := analyzers[i].Name; got != name {
			t.Errorf("analyzer[%d] name = %q, want %q", i, got, name)
		}
	}
	return lp.(*plugin)
}

func TestNew(t *testing.T) {
	p := build(t, map[string]any{
		"money-types":   []any{"example.com/pay.Amount"},
		"money-fields":  []any{"example.com/api.Transfer.Amount"},
		"include-tests": true,
		"fromfloat":     map[string]any{"enabled": false},
		"tofloat":       map[string]any{"enabled": false},
		"minorunits":    map[string]any{"enabled": false},
		"moneytypes":    map[string]any{"enabled": true},
	})

	got := p.settings
	if len(got.MoneyTypes) != 1 || got.MoneyTypes[0] != "example.com/pay.Amount" {
		t.Errorf("money-types = %v, want [example.com/pay.Amount]", got.MoneyTypes)
	}
	if len(got.MoneyFields) != 1 || got.MoneyFields[0] != "example.com/api.Transfer.Amount" {
		t.Errorf("money-fields = %v, want [example.com/api.Transfer.Amount]", got.MoneyFields)
	}
	if got.IncludeTests == nil || !*got.IncludeTests {
		t.Errorf("include-tests = %v, want explicit true", got.IncludeTests)
	}
	if got.FromFloat.Enabled == nil || *got.FromFloat.Enabled {
		t.Errorf("fromfloat.enabled = %v, want explicit false", got.FromFloat.Enabled)
	}
	if got.ToFloat.Enabled == nil || *got.ToFloat.Enabled {
		t.Errorf("tofloat.enabled = %v, want explicit false", got.ToFloat.Enabled)
	}
	if got.MinorUnits.Enabled == nil || *got.MinorUnits.Enabled {
		t.Errorf("minorunits.enabled = %v, want explicit false", got.MinorUnits.Enabled)
	}
	if got.MoneyTypesRule.Enabled == nil || !*got.MoneyTypesRule.Enabled {
		t.Errorf("moneytypes.enabled = %v, want explicit true", got.MoneyTypesRule.Enabled)
	}
	if len(p.money.Types) != 1 || len(p.money.Fields) != 1 {
		t.Errorf("money config = %+v, want the configured type and field", p.money)
	}

	if mode := p.GetLoadMode(); mode != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode = %q, want %q", mode, register.LoadModeTypesInfo)
	}
}

func TestNew_Defaults(t *testing.T) {
	// An empty settings block leaves every pointer nil, so BuildAnalyzers falls
	// back to the defaults.
	p := build(t, map[string]any{})
	if p.settings.IncludeTests != nil || p.settings.FromFloat.Enabled != nil || p.settings.ToFloat.Enabled != nil ||
		p.settings.MinorUnits.Enabled != nil || p.settings.MoneyTypesRule.Enabled != nil {
		t.Errorf("unset fields should stay nil, got %+v", p.settings)
	}
}

// TestRules_Defaults pins the defaults the README documents: fromfloat,
// tofloat and minorunits on; moneytypes off; _test.go files skipped; each
// deferring rule told its owners are on.
func TestRules_Defaults(t *testing.T) {
	r := build(t, map[string]any{}).rules()
	if !r.fromFloat.Enabled || !r.toFloat.Enabled || !r.minorUnits.Enabled {
		t.Errorf("fromfloat, tofloat, minorunits enabled = %v, %v, %v, want all on",
			r.fromFloat.Enabled, r.toFloat.Enabled, r.minorUnits.Enabled)
	}
	if r.moneyTypes.Enabled {
		t.Errorf("moneytypes enabled = %v, want off", r.moneyTypes.Enabled)
	}
	for rule, include := range map[string]bool{
		"fromfloat":  r.fromFloat.IncludeTests,
		"tofloat":    r.toFloat.IncludeTests,
		"minorunits": r.minorUnits.IncludeTests,
		"moneytypes": r.moneyTypes.IncludeTests,
	} {
		if include {
			t.Errorf("%s include-tests = true, want false", rule)
		}
	}
	if !r.toFloat.FromFloat || !r.toFloat.MinorUnits || !r.moneyTypes.FromFloat || !r.moneyTypes.MinorUnits {
		t.Errorf("owner flags = %+v %+v, want fromfloat and minorunits on", r.toFloat, r.moneyTypes)
	}
}

// TestRules_AllOn: the shared include-tests reaches the analyzers.
func TestRules_AllOn(t *testing.T) {
	r := build(t, map[string]any{
		"include-tests": true,
		"moneytypes":    map[string]any{"enabled": true},
	}).rules()
	if !r.moneyTypes.Enabled {
		t.Errorf("moneytypes enabled = %v, want on", r.moneyTypes.Enabled)
	}
	if !r.fromFloat.IncludeTests || !r.toFloat.IncludeTests || !r.minorUnits.IncludeTests ||
		!r.moneyTypes.IncludeTests {
		t.Error("include-tests did not reach every rule")
	}
}

// analyzersByName returns the analyzers the plugin builds from settings, by name.
func analyzersByName(t *testing.T, settings map[string]any) map[string]*analysis.Analyzer {
	t.Helper()
	lp, err := New(settings)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	as, err := lp.BuildAnalyzers()
	if err != nil {
		t.Fatalf("BuildAnalyzers: %v", err)
	}
	byName := map[string]*analysis.Analyzer{}
	for _, a := range as {
		byName[a.Name] = a
	}
	return byName
}

// TestBuildAnalyzers_Deferral: a rule leaves another rule's pattern to it
// while that rule is enabled, and reports it itself when it is not.
func TestBuildAnalyzers_Deferral(t *testing.T) {
	off := map[string]any{"enabled": false}
	on := map[string]any{"enabled": true}

	t.Run("tofloat", func(t *testing.T) {
		data := filepath.Join("tofloat", "testdata")
		analysistest.Run(t, data, analyzersByName(t, nil)["tofloat"], "tofloatfixtures/deferred")
		analysistest.Run(t, data, analyzersByName(t, map[string]any{"fromfloat": off, "minorunits": off})["tofloat"],
			"tofloatfixtures/notdeferred")
	})
	t.Run("moneytypes", func(t *testing.T) {
		data := filepath.Join("moneytypes", "testdata")
		settings := func(owners map[string]any) map[string]any {
			return map[string]any{
				"money-types":  []any{"moneytypesfixtures/model.Amount", "moneytypesfixtures/model.Price"},
				"money-fields": []any{"moneytypesfixtures/model.Transfer.Amount", "moneytypesfixtures/model.Transfer.Fee"},
				"moneytypes":   on,
				"minorunits":   owners,
				"fromfloat":    owners,
			}
		}
		analysistest.Run(t, data, analyzersByName(t, settings(on))["moneytypes"], "moneytypesfixtures/deferred")
		analysistest.Run(t, data, analyzersByName(t, settings(off))["moneytypes"], "moneytypesfixtures/notdeferred")
	})
}

func TestNew_InvalidSettings(t *testing.T) {
	// A scalar cannot decode into Settings, so New must surface the error.
	if _, err := New(12345); err == nil {
		t.Fatal("expected error decoding invalid settings, got nil")
	}
	// An unknown key is rejected rather than ignored.
	if _, err := New(map[string]any{"fromfloat": map[string]any{"enabeld": true}}); err == nil {
		t.Fatal("expected error for an unknown key, got nil")
	}
}

func TestNew_InvalidNames(t *testing.T) {
	tests := []struct {
		name string
		raw  map[string]any
		want []string
	}{
		{"type without package", map[string]any{"money-types": []any{"Amount"}}, []string{`"Amount"`}},
		{"field without type", map[string]any{"money-fields": []any{"example.com/api.Amount"}}, []string{`"example.com/api.Amount"`}},
		{
			"every bad entry is reported",
			map[string]any{"money-types": []any{"Amount", "example.com/pay.Amount"}, "money-fields": []any{"Transfer"}},
			[]string{`"Amount"`, `"Transfer"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.raw)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.HasPrefix(err.Error(), name+": ") {
				t.Errorf("error %q should name the plugin", err)
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q should mention %s", err, w)
				}
			}
		})
	}
}

func TestDeref(t *testing.T) {
	f := false
	if got := deref(&f, true); got {
		t.Error("deref(&false, true) = true, want the explicit false")
	}
	if got := deref(nil, true); !got {
		t.Error("deref(nil, true) = false, want the default")
	}
}

func TestRegistered(t *testing.T) {
	newFn, err := register.GetPlugin(name)
	if err != nil {
		t.Fatalf("GetPlugin(%q): %v", name, err)
	}
	if newFn == nil {
		t.Fatalf("GetPlugin(%q) returned nil", name)
	}
}
