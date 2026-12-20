package tests

// Tests compute expected values with floats on purpose; by default they are
// not checked.
func expected(amount int64, price float64) float64 {
	return float64(amount) + price*2
}
