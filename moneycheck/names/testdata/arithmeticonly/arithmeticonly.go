// Package arithmeticonly runs with only the arithmetic pattern (?i)rate: no
// name is money when converted, and amount is no money at all.
package arithmeticonly

func Uses(rate float32, amount int64) {
	_ = float64(rate)
	_ = float32(amount)
	_ = float64(amount) / 100
	_ = rate * 2 // want `float arithmetic on money \(by name: rate\)`
}
