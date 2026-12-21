package fromfloat

import (
	"fmt"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/leak"
)

// name is the analyzer's name, and the tag that ends its diagnostics.
const name = "fromfloat"

// message describes how the float a constructor reads leaks binary error.
func message(f leak.Finding) string {
	call := f.Fn.Pkg().Name() + "." + f.Fn.Name()
	if f.Via == nil {
		if f.Kind == leak.Widening {
			return call + " gets a float32 widened to float64, which adds binary noise; use NewFromFloat32 or decimal maths"
		}
		return call + " gets float arithmetic: the error is already in the float; do the maths in decimal"
	}
	via := f.Via.Pkg().Name() + "." + f.Via.Name()
	if f.Kind == leak.Widening {
		return fmt.Sprintf("%s gets a float32 widened to float64 through %s, which adds binary noise; format the float32 itself or use decimal maths", call, via)
	}
	return fmt.Sprintf("%s gets float arithmetic through %s: the error is already in the float; do the maths in decimal", call, via)
}
