// Package nolintall shows the directives that suppress every linter.
package nolintall

import "moneytypesfixtures/model"

func Suppressed(a model.Amount, p model.Price) {
	_ = float32(a) //nolint:all
	_ = p * 2      //nolint
}
