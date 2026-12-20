// Package configured scales values of configured money types and fields.
package configured

import "minorunitsfixtures/model"

func Configured(a model.Amount, p *model.Amount, t model.Transfer, w *model.Wrapped) {
	_ = int64(a * 100)       // want `int64\(a \* 100\) truncates`
	_ = int64(*p * 100)      // want `int64\(\*p \* 100\) truncates`
	_ = int64(t.Total * 100) // want `int64\(t\.Total \* 100\) truncates`
	_ = int64(w.Total * 100) // want `int64\(w\.Total \* 100\) truncates`

	total := float64(a)
	_ = int(total * 100) // want `int\(total \* 100\) truncates`

	// An integer money value beside a float one does not hide it.
	_ = int64((float64(t.Count) + t.Total) * 100) // want `truncates`
}

func NotMoney(a model.Amount, t model.Transfer, c model.Cents) {
	// Another field of the same struct.
	_ = int64(t.Note * 100)

	// Integer arithmetic is exact, also on a money value converted first.
	_ = int64(c * 100)
	_ = int64(int64(a) * 100)

	// An integer money value scaled in float is still exact.
	_ = int64(float64(t.Count) * 100)
	_ = int64(float64(c) * 100)

	// A float money value made whole first.
	_ = int64(float64(int64(a)) * 100)
	whole := int64(a)
	_ = int64(float64(whole) * 100)
}
