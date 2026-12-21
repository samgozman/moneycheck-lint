// Package arithmetic runs with the pattern (?i)(amount|price) and the
// arithmetic-only pattern (?i)(rate|price). A rate held in a float32 field
// is widened to float64 all the time, which is fine; computing with it in
// float is not.
package arithmetic

import "math"

type Offer struct {
	Rate  float32
	Bonus float32
}

func Conversions(o Offer, rate float32, amount int64) {
	// Converting an arithmetic-only name is not reported.
	_ = float64(o.Rate)
	_ = float64(rate)
	_ = float32(int64(rate))
	// A name the main pattern matches still is.
	_ = float32(amount) // want `float32\(amount\) takes money \(by name: amount\)`
}

func Arithmetic(o Offer, rate float32, bonus float64) {
	_ = o.Rate + o.Bonus                                    // want `float arithmetic on money \(by name: o\.Rate\)`
	_ = rate / 100                                          // want `float arithmetic on money \(by name: rate\)`
	_ = float64(rate) / 100                                 // want `by name: rate`
	_ = float64(o.Rate)*2 + bonus                           // want `by name: o\.Rate`
	_ = math.Round(float64(rate) * 100)                     // the sanctioned rounded scaling
	_ = math.Round((float64(rate) + float64(o.Rate)) * 100) // a rounded sum of money terms
	_ = math.Round((float64(rate) + bonus) * 100)           // want `by name: rate`

	// Through a widening local: the arithmetic is where it is reported.
	r := float64(rate)
	_ = r + bonus // want `by name: rate`

	r2 := rate
	r2 *= 2 // want `by name: rate`
}

func BothPatterns(price float32, qty float64) {
	// price matches both patterns: the main one decides, so its conversion
	// is reported and the arithmetic on the converted value is not again.
	_ = float64(price) * qty // want `float64\(price\) takes money \(by name: price\)`
	_ = price * 2            // want `by name: price`
}
