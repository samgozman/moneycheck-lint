package moneysrc

import (
	"regexp"
	"strings"
	"testing"
)

func TestParseType(t *testing.T) {
	tests := []struct {
		fqn, pkg, name string
		ok             bool
	}{
		{"example.com/pay.Amount", "example.com/pay", "Amount", true},
		{"pay.Amount", "pay", "Amount", true},
		{"example.com/pay/v2.Price", "example.com/pay/v2", "Price", true},
		{"Amount", "", "", false},                   // no package
		{".Amount", "", "", false},                  // empty package
		{"example.com/.Amount", "", "", false},      // package ends in a slash
		{"example.com/pay.", "", "", false},         // empty type
		{"example.com/pay", "", "", false},          // the last '.' is inside the path
		{"example.com/pay.Amount-x", "", "", false}, // not an identifier
	}
	for _, tt := range tests {
		pkg, name, err := ParseType(tt.fqn)
		if (err == nil) != tt.ok || pkg != tt.pkg || name != tt.name {
			t.Errorf("ParseType(%q) = %q, %q, %v; want %q, %q, ok=%v", tt.fqn, pkg, name, err, tt.pkg, tt.name, tt.ok)
		}
	}
}

func TestParseField(t *testing.T) {
	tests := []struct {
		fqn, pkg, typ, field string
		ok                   bool
	}{
		{"example.com/api.Transfer.Amount", "example.com/api", "Transfer", "Amount", true},
		{"api.Transfer.Amount", "api", "Transfer", "Amount", true},
		{"api.Transfer", "", "", "", false},              // no field: "api" is not pkg.Type
		{"example.com/api.Transfer", "", "", "", false},  // type without field
		{"example.com/api.Transfer.", "", "", "", false}, // empty field
		{"Amount", "", "", "", false},
	}
	for _, tt := range tests {
		pkg, typ, field, err := ParseField(tt.fqn)
		if (err == nil) != tt.ok || pkg != tt.pkg || typ != tt.typ || field != tt.field {
			t.Errorf("ParseField(%q) = %q, %q, %q, %v; want %q, %q, %q, ok=%v",
				tt.fqn, pkg, typ, field, err, tt.pkg, tt.typ, tt.field, tt.ok)
		}
	}
}

func TestNewMatcher(t *testing.T) {
	re := regexp.MustCompile("amount")
	m, err := NewMatcher(Config{
		Types:  []string{"example.com/pay.Amount"},
		Fields: []string{"example.com/pay.Transfer.Amount"},
		Names:  re,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !m.types["example.com/pay.Amount"] || !m.fields["example.com/pay.Transfer.Amount"] || m.names != re {
		t.Errorf("NewMatcher built %+v", m)
	}

	if m, err := NewMatcher(Config{}); err != nil || m == nil {
		t.Errorf("NewMatcher(empty) = %v, %v; want a matcher", m, err)
	}
}

func TestNewMatcher_ReportsEveryBadEntry(t *testing.T) {
	_, err := NewMatcher(Config{
		Types:  []string{"Amount", "example.com/pay.Price"},
		Fields: []string{"example.com/pay.Transfer"},
	})
	if err == nil {
		t.Fatal("NewMatcher accepted malformed entries")
	}
	for _, want := range []string{`type "Amount"`, `field "example.com/pay.Transfer"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
	if strings.Contains(err.Error(), "Price") {
		t.Errorf("error %q blames a valid entry", err)
	}
}
