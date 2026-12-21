package includetests

func expected(amount int64) float64 {
	return float64(float32(amount)) // want `takes money`
}
