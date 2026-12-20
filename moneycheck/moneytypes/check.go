package moneytypes

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/samgozman/moneycheck-lint/moneycheck/internal/floatentry"
	"github.com/samgozman/moneycheck-lint/moneycheck/internal/moneysrc"
)

// tag ends every diagnostic, naming the analyzer that produced it.
const tag = "moneytypes"

// finding is one place where configured money enters float.
type finding struct {
	conversion string // the float conversion as written, or "" for arithmetic
	money      string // the configured type or field, "pkg.Type" or "pkg.Type.Field"
}

func (f finding) message() string {
	if f.conversion != "" {
		return fmt.Sprintf("%s takes money (%s) into a float, which cannot hold most decimal fractions exactly; keep integer minor units or a decimal", f.conversion, f.money)
	}
	return fmt.Sprintf("float arithmetic on money (%s) adds binary rounding error; keep integer minor units or a decimal", f.money)
}

// find reports whether n takes a configured money value into float, once
// where it enters: float64(a) * 1.5 at the conversion, p*2 + 1 at the inner
// product.
func find(info *types.Info, t *moneysrc.Tracer, n ast.Node, past func(ast.Node) bool) (finding, bool) {
	conversion, m, ok := floatentry.Find(info, t, n, moneysrc.Configured, past)
	if !ok {
		return finding{}, false
	}
	return finding{conversion: conversion, money: short(m.Name)}, true
}

// short drops the import path's directory from a configured name:
// "example.com/pay.Amount" reads "pay.Amount".
func short(name string) string {
	return name[strings.LastIndexByte(name, '/')+1:]
}
