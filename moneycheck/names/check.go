package names

import (
	"fmt"
	"go/ast"
	"go/types"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatentry"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

// name is the analyzer's name, and the tag that ends its diagnostics.
const name = "names"

// finding is one place where a money-like name enters float.
type finding struct {
	conversion string // the float conversion as written, or "" for arithmetic
	name       string // the matched identifier or selector as written
}

func (f finding) message() string {
	if f.conversion != "" {
		return fmt.Sprintf("%s takes money (by name: %s) into a float, which cannot hold most decimal fractions exactly; keep integer minor units or a decimal", f.conversion, f.name)
	}
	return fmt.Sprintf("float arithmetic on money (by name: %s) adds binary rounding error; keep integer minor units or a decimal", f.name)
}

// find reports whether n takes a value with a money-like name into float,
// once where it enters: float64(amount) * 1.5 at the conversion, price*2 + 1
// at the inner product. A local whose own name matches is a new source,
// though: f := float64(amountCents) reports the conversion, and
// amount := float64(...) reports again where amount is used.
func find(info *types.Info, t *moneysrc.Tracer, n ast.Node, past func(ast.Node) bool) (finding, bool) {
	conversion, m, ok := floatentry.Find(info, t, n, moneysrc.Named|moneysrc.Arith, past)
	if !ok {
		return finding{}, false
	}
	return finding{conversion: conversion, name: types.ExprString(m.Expr)}, true
}
