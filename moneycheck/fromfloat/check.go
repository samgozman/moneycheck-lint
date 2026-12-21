package fromfloat

import "github.com/samgozman/moneycheck-lint/moneycheck/internal/leak"

// name is the analyzer's name, and the tag that ends its diagnostics.
const name = "fromfloat"

// message describes how the float argument leaks binary error.
func message(k leak.Kind) string {
	if k == leak.Widening {
		return "gets a float32 widened to float64, which adds binary noise; use NewFromFloat32 or decimal maths"
	}
	return "gets float arithmetic: the error is already in the float; do the maths in decimal"
}
