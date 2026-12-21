# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-21

### Added

- `fromfloat`: flags float arithmetic, or a `float32` widened to `float64`,
  formatted into the string `NewFromString` or `RequireFromString` parses:
  through `strconv.FormatFloat`, `string(strconv.AppendFloat(...))`,
  `fmt.Sprint(f)`, or `fmt.Sprintf` with a single float verb, directly or
  through a local string.
  `NewFromString(strconv.FormatFloat(0.7/100, 'f', -1, 64))` reads
  `0.006999999999999999`. A plain float, a `float32` formatted as one
  (bitSize 32, or `fmt.Sprint(f32)`), and the exact quotient
  `float64(cents) / 100` stay allowed, as with `NewFromFloat`. `tofloat`
  and `names` leave this arithmetic to `fromfloat` while it is enabled.
- `names.arithmetic-pattern`: names that are money only in float arithmetic.
  A match is not reported when converted to float (`float64(rate)` of a
  `float32` field), and the trace looks through that conversion, so
  `rate / 100`, `float64(rate) / 100` and `rate + bonus` are. A name `pattern`
  also matches follows `pattern`. `names` now needs `pattern`,
  `arithmetic-pattern`, or both; an invalid one fails the run, also while
  `names` is off. `minorunits` does not read it.

### Fixed

- `minorunits`, `moneytypes`, `names`: a division whose divisor is money is a
  ratio, not money. `float32((balance*100 + due - 1) / due)` and
  `float64(paid) / float64(due)` are no longer reported, and `minorunits`
  no longer reports `int64(paid / due * 100)` (of two decimal floats,
  `tofloat` still reports the float division itself). Money divided by a
  plain number is still money.
- `//nolint:moneycheck` is applied by golangci-lint, not by the analyzers.
  They used to drop suppressed findings themselves, so golangci-lint never saw
  them: `nolintlint` with `allow-unused: false` reported every
  `//nolint:moneycheck` as unused, and `--fix` deleted them, after which the
  findings came back. Suppression now follows golangci-lint's own rules: a
  directive covers the line the finding is reported on, not every line of a
  multi-line expression.

## [0.1.0] - 2026-12-21

### Added

- `fromfloat`: flags a decimal built from float arithmetic, or from a float32
  widened to float64, directly or through a sign, `math.Abs` or a local
  variable, and a typed constant whose rounding to its type changed the
  decimal it spells (`float64(c)` of a `float32` constant `0.1`). A whole
  number divided by a power of ten (`float64(cents) / 100`,
  `math.Round(x * 100) / 100`, also signed or through a local) passed to
  `NewFromFloat` or `NewFromFloatWithExponent` is exempt. On by default.
- `tofloat`: flags a float taken out of a decimal and then used in float
  arithmetic (including op-assignments and `++`/`--`), converted to an integer
  type, or passed back into a decimal constructor, directly or through a local
  variable. Scaling by a power of ten is left alone. On by default.
- `minorunits`: flags a money value scaled by a power of ten and converted to
  an integer without rounding, directly or through a local variable. Money is a
  float from a decimal, a configured `money-types` type or `money-fields`
  field, or (with `names` enabled) a numeric name matching `names.pattern`.
  On by default.
- `moneytypes` (off by default): flags a configured `money-types` type or
  `money-fields` field converted to a float type or used in float arithmetic,
  directly or through a local variable, once where the money enters float.
  A conversion that only renames a float type, an integer converted to
  `float64` (exact below 2^53; float arithmetic on it is still flagged), and
  the rounded scaling `math.Round(float64(p) * 100)` are left alone.
- `names` (off by default): a regexp `pattern` that marks numeric
  identifiers and fields as money. When enabled, `minorunits` reports them
  too, and the `names` rule flags them converted to a float type or used in
  float arithmetic, with the same exemptions as `moneytypes`. The pattern is
  required when enabled, and an invalid pattern fails the run, even while
  `names` is disabled.
- Tracing through a local follows only the assignments written before the
  use, treats an op-assignment `x += y` as assigning `x + y` (and `x++` as
  `x += 1`), and follows a named result like a local, so
  `fromfloat` flags a float sum built in a loop and `minorunits` a scaled one.
  A local whose latest assignment before the use is a rounding call, in the
  use's own block or case clause, holds a whole number: it is no longer a
  decimal float or a fraction to truncate, and one rounded earlier and then
  scaled again is still reported. Rounded money is still money for
  `moneytypes` and `names`, and a rounding in a branch that does not hold
  the use ends nothing.
- Each pattern is reported once, by the rule that owns it, also when the
  arithmetic or scaling sits in a local, or in a local that one reads,
  however many deep: while `fromfloat` or `minorunits` is
  enabled, `tofloat` leaves them a constructor call or integer conversion
  they report, with the arithmetic or scaling it blames (with either off,
  `tofloat` reports a scaled decimal float such as `int64(f * 100)`
  itself); while `minorunits` or `fromfloat` is enabled, `moneytypes` and
  `names` leave them the unrounded scaling and the constructor arithmetic
  they report, and report the next float arithmetic on the scaled value;
  and while `moneytypes` is enabled, `names` leaves it the
  configured types and fields it reports.
- Generic code is checked: a type parameter whose constraint allows only
  float types counts as a float, and one allowing only integer types as an
  integer.
- A rounded power-of-ten scaling is never reported by any rule, also of a
  sum or difference whose terms are each money or a whole number when it is
  rounded to the nearest unit: `math.Round((price + fee - discount) * 100)`
  or `RoundToEven`. Inside `Ceil`, `Floor` or `Trunc` the sum is still
  checked.
- Shared settings `money-types`, `money-fields` and `include-tests`
  (`_test.go` files are skipped by default); a malformed type or field name
  fails the run (the shape is checked, not that the type exists).
- Support for `github.com/shopspring/decimal`, matched by import path through
  type information, so aliased and dot imports work. A conformance module
  builds against the real library, and against the fixtures' stub, in CI.
- `//nolint:moneycheck` (or `//nolint:all`, or a bare `//nolint`, also with
  an explanation after it, `//nolint // why`) suppresses any rule, on any line
  of the reported expression, on its own line above a declaration or
  statement (covering all of it, as golangci-lint does), or for the whole
  file.
- README with a settings reference and a flagged and fixed example per rule.
- Built and tested with golangci-lint v2.15.0, the version the README's
  `.custom-gcl.yml` example pins.

[Unreleased]: https://github.com/samgozman/moneycheck-lint/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/samgozman/moneycheck-lint/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/samgozman/moneycheck-lint/releases/tag/v0.1.0
