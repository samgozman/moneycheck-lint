// Package moneysrc decides whether an expression holds money. It traces a
// value, within one function body, back through locals, parentheses, sign,
// numeric conversions, math.Abs and arithmetic to a source: a decimal-to-float
// call, a configured money type or field, or (opt-in) a money-like name.
package moneysrc

import (
	"errors"
	"fmt"
	"go/token"
	"regexp"
	"strings"
)

// Config says which values hold money besides decimal-derived floats.
type Config struct {
	Types  []string       // fully qualified types, "import/path.Type"
	Fields []string       // fully qualified fields, "import/path.Type.Field"
	Names  *regexp.Regexp // numeric identifiers whose name matches; nil = off
	// ArithNames marks numeric identifiers whose name matches as money for
	// float arithmetic only (the Arith signal): converting one to float is
	// fine, computing with it in float is not. A name Names also matches is
	// Names' alone. nil = off.
	ArithNames *regexp.Regexp
}

// ParseType splits "import/path.Type" at its last '.'.
func ParseType(fqn string) (pkgPath, typeName string, err error) {
	i := strings.LastIndexByte(fqn, '.')
	if i <= 0 || strings.HasSuffix(fqn[:i], "/") || !token.IsIdentifier(fqn[i+1:]) {
		return "", "", fmt.Errorf("type %q: want import/path.Type", fqn)
	}
	return fqn[:i], fqn[i+1:], nil
}

// ParseField splits "import/path.Type.Field": the last '.' separates the
// field and the one before it the type.
func ParseField(fqn string) (pkgPath, typeName, field string, err error) {
	i := strings.LastIndexByte(fqn, '.')
	if i > 0 && token.IsIdentifier(fqn[i+1:]) {
		if pkgPath, typeName, err = ParseType(fqn[:i]); err == nil {
			return pkgPath, typeName, fqn[i+1:], nil
		}
	}
	return "", "", "", fmt.Errorf("field %q: want import/path.Type.Field", fqn)
}

// Matcher is a validated Config, ready for lookups.
type Matcher struct {
	types  map[string]bool // "import/path.Type"
	fields map[string]bool // "import/path.Type.Field"
	names  *regexp.Regexp
	arith  *regexp.Regexp
}

// NewMatcher validates c and builds its lookup tables. It reports every
// malformed entry, not just the first.
func NewMatcher(c Config) (*Matcher, error) {
	m := &Matcher{types: map[string]bool{}, fields: map[string]bool{}, names: c.Names, arith: c.ArithNames}
	var errs []error
	for _, t := range c.Types {
		if _, _, err := ParseType(t); err != nil {
			errs = append(errs, err)
			continue
		}
		m.types[t] = true
	}
	for _, f := range c.Fields {
		if _, _, _, err := ParseField(f); err != nil {
			errs = append(errs, err)
			continue
		}
		m.fields[f] = true
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return m, nil
}
