// Package nolint exercises per-call suppression. A directive naming the plugin
// (moneycheck) suppresses; one naming other linters, or the analyzer
// (nowcall), does not.
package nolint

import "time"

func Suppressed() {
	_ = time.Now() //nolint:moneycheck

	// In a list, with a trailing explanation.
	_ = time.Now() //nolint:gocritic,moneycheck // fixed clock not needed here

	// A directive on any line the call spans suppresses it.
	_ = time.Since( //nolint:moneycheck
		time.Time{},
	)
}

func Reported() {
	_ = time.Now() //nolint:gocritic // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`

	// golangci-lint knows this linter only as "moneycheck", so naming the
	// analyzer does not suppress.
	_ = time.Now() //nolint:nowcall // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
