# moneycheck-lint

A [golangci-lint](https://golangci-lint.run) module plugin, registered as
`moneycheck`, that catches money handled as binary floats.

A `float64` cannot hold most decimal fractions exactly: at run time `0.1 + 0.2`
is `0.30000000000000004`, and `19.99 * 100` is `1998.9999999999998`. Code that keeps
money in a decimal type or in integer minor units still leaks that error at the
edges: a decimal built from float arithmetic, a float taken out of a decimal and
multiplied, a scaled float truncated to an integer. Each of these compiles,
passes most tests, and is off by one minor unit on some inputs.

## What it catches

| Rule                        | Default | Flags                                                                                            |
|-----------------------------|---------|--------------------------------------------------------------------------------------------------|
| [`fromfloat`](#fromfloat)   | on      | A decimal built from float arithmetic, or from a `float32` widened to `float64`.                 |
| [`tofloat`](#tofloat)       | on      | A float taken out of a decimal, then used in arithmetic, truncated to an integer, or re-decimalised. |
| [`minorunits`](#minorunits) | on      | Money scaled by a power of ten (`x * 100`) and converted to an integer without rounding.         |
| [`moneytypes`](#moneytypes) | off     | A configured money type or field converted to a float or used in float arithmetic.               |
| [`names`](#names)           | off     | A numeric value whose name matches a pattern, converted to a float or used in float arithmetic.  |

Every diagnostic ends with its rule in parentheses, e.g. `(minorunits)`, which is
also the name of the settings block that controls it.

## Install

Module plugins are compiled into golangci-lint itself; see the
[Module Plugin System docs](https://golangci-lint.run/docs/plugins/module-plugins/).

1. Add `.custom-gcl.yml` to your project. `import` must name the package that
   registers the plugin, `moneycheck`, not the module root:

   ```yaml
   version: v2.15.0
   name: custom-gcl
   destination: ./bin
   plugins:
     - module: github.com/samgozman/moneycheck-lint
       import: github.com/samgozman/moneycheck-lint/moneycheck
       version: v0.2.0 # a released tag of this repo
   ```

2. Build the custom binary with the golangci-lint version from
   `.custom-gcl.yml`, through `go run`, so it is compiled by the same Go
   toolchain you lint with:

   ```bash
   go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 custom
   # produces ./bin/custom-gcl
   ```

   A binary built with an older Go than the code it lints cannot load it:
   `file requires newer Go version`, or `the Go language version (go1.26) used
   to build golangci-lint is lower than the targeted Go version`, or a
   `typecheck` error inside the standard library. A `golangci-lint` already on
   `PATH` was built with whatever Go its installer had, which is how this
   usually happens. If your local Go is older than your `go.mod`, set
   `GOTOOLCHAIN=go<go.mod version>+auto` (a full version, such as
   `go1.25.0+auto`) for both the build and the run, never for the build
   alone: a binary built with one Go and run against a newer one's standard
   library fails the same way. In a Makefile:

   ```make
   GCL_VERSION := $(shell awk '/^version:/ {print $$2}' .custom-gcl.yml)

   bin/custom-gcl: .custom-gcl.yml go.mod
   	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GCL_VERSION) custom

   lint: bin/custom-gcl
   	./bin/custom-gcl run
   ```

3. Enable it in `.golangci.yml`. The minimal config runs the three on-by-default
   rules with their defaults:

   ```yaml
   version: "2"

   linters:
     enable:
       - moneycheck
     settings:
       custom:
         moneycheck:
           type: module
           description: Catches money handled as binary floats around decimals and minor units.
           original-url: github.com/samgozman/moneycheck-lint
   ```

4. Run it:

   ```bash
   ./bin/custom-gcl run
   ```

Keep the golangci-lint version the same in `.custom-gcl.yml` and in CI.

On a first run over an existing codebase, golangci-lint's default caps (three
issues of the same text, fifty per linter) hide most of the findings. To see
how many there really are before deciding on settings, lift them:

```bash
./bin/custom-gcl run --max-same-issues=0 --max-issues-per-linter=0
```

## Settings

Every key is optional. An unknown key, a malformed `money-types` or
`money-fields` entry (one with no `.` between the import path and the type,
or between the type and the field), or an invalid `names.pattern` or
`names.arithmetic-pattern` fails the run. The entries are checked for shape only: a well-formed name that does not
exist, such as a misspelt type, is accepted and matches nothing. The patterns
are checked even while `names` is disabled: a broken pattern fails the run
before anyone turns the rule on.

Some rules leave a pattern to the rule that owns it while that rule is
enabled, so switching a rule off can make another report more: see
[One report per pattern](#one-report-per-pattern).

```yaml
linters:
  settings:
    custom:
      moneycheck:
        type: module
        description: Catches money handled as binary floats around decimals and minor units.
        original-url: github.com/samgozman/moneycheck-lint
        settings:
          # Shared. Fully qualified types ("import/path.Type") that hold money.
          # Read by minorunits and moneytypes. Default: none.
          money-types:
            - example.com/billing.Amount
          # Shared. Fully qualified struct fields ("import/path.Type.Field")
          # that hold money. Read by minorunits and moneytypes. Default: none.
          money-fields:
            - example.com/api.Transfer.Total
          # Shared. Also check _test.go files. Default: false, since tests
          # compute expected values with floats on purpose.
          include-tests: false

          fromfloat:
            enabled: true    # default true
          tofloat:
            enabled: true    # default true
          minorunits:
            enabled: true    # default true
          moneytypes:
            enabled: false   # default false; needs money-types or money-fields
          names:
            enabled: false   # default false
            # A Go regexp matched against identifier and field names: a match
            # is money in float conversions, float arithmetic and minorunits.
            # Read by names and minorunits, only while enabled; it is compiled
            # (and must be valid) even while the block is off.
            pattern: "(?i)(amount|price|total|fee)"
            # A Go regexp whose matches are money in float arithmetic only:
            # converting them to float is fine. Read by names only. A name
            # pattern matches too follows pattern. Enabled needs pattern,
            # arithmetic-pattern, or both.
            arithmetic-pattern: "(?i)rate"
```

## Rules

### `fromfloat`

`decimal.NewFromFloat` turns a plain float into the shortest decimal that
round-trips, so `NewFromFloat(0.1)` is exactly `0.1`. Arithmetic done *before*
the call has already rounded in binary, and the decimal faithfully keeps that
error. Widening a `float32` to `float64` exposes its binary expansion: with
`var p32 float32 = 19.7`, `NewFromFloat(float64(p32))` is `19.700000762939453`.

```go
total := decimal.NewFromFloat(price * qty)
// decimal.NewFromFloat gets float arithmetic: the error is already in the
// float; do the maths in decimal (fromfloat)

d := decimal.NewFromFloat(float64(p32))
// decimal.NewFromFloat gets a float32 widened to float64, which adds binary
// noise; use NewFromFloat32 or decimal maths (fromfloat)
```

Fixed:

```go
total := decimal.NewFromFloat(price).Mul(decimal.NewFromFloat(qty))
d := decimal.NewFromFloat32(p32)
```

Checked: `NewFromFloat`, `NewFromFloat32` and `NewFromFloatWithExponent`, with
the argument looked through parentheses, sign, float conversions, `math.Abs`
and locals. Not flagged: a plain variable, parameter or field; untyped constant
arithmetic (`NewFromFloat(1.5 * 2)`); integer arithmetic converted once
(`NewFromFloat(float64(cents * 100))`); a rounding call's result
(`NewFromFloat(math.Round(x * 100))`); and a whole number divided by a power of
ten for the 64-bit constructors (`NewFromFloat(float64(cents) / 100)`,
`NewFromFloat(math.Round(x * 100) / 100)`, also with a sign or through a local
holding the whole number). Division is correctly rounded, so that quotient is
the float nearest the intended decimal, the same one the literal would give.
Multiplying by `0.01`, dividing a float that already has a fraction, and the
same quotient passed to `NewFromFloat32` are still flagged.

A typed constant is rounded to its type by the compiler, at every step, so it
is flagged when the float the constructor reads back is not the decimal it
spells: `float64(c)` of a `float32` constant `c = 0.1` is
`0.10000000149011612`, and `a + b` of `float64` constants `0.1` and `0.2` is
`0.30000000000000004`. `float64(float32(0.5))` and `price * 2` with a typed
`price = 1.5` are exact and not flagged.

The same float formatted into the string that `NewFromString` or
`RequireFromString` parses is flagged the same way: the formatting writes out
the error already in the float, `strconv.FormatFloat(0.7/100, 'f', -1, 64)` is
`"0.006999999999999999"`.

```go
d := decimal.RequireFromString(strconv.FormatFloat(rate/100, 'f', -1, 64))
// decimal.RequireFromString gets float arithmetic through strconv.FormatFloat:
// the error is already in the float; do the maths in decimal (fromfloat)
```

Checked: `strconv.FormatFloat`, `string(strconv.AppendFloat(...))`,
`fmt.Sprint(f)` with one float argument, and `fmt.Sprintf` with a constant
format that is a single float verb (`"%f"`, `"%.2f"`, `"%v"`) and one float
argument, passed directly or through a local string. A fixed precision
(`'f', 2` or `"%.2f"`) is flagged too, as `NewFromFloatWithExponent` is: it
rounds the float, error included. Not flagged: a plain float, as with
`NewFromFloat`; a `float32` formatted as one (`fmt.Sprint(f32)`, or
`FormatFloat(float64(f32), 'f', -1, 32)` with a constant bitSize of 32, which
undoes the widening); a format with any other text or operand, which does
not parse as one number anyway; `fmt.Sprintln`, whose newline does not
parse; and a float type with its own `String` or `Format` method.

### `tofloat`

`Decimal.Float64` and `Decimal.InexactFloat64` return the nearest float, not the
decimal. Arithmetic on it brings the binary error back, an integer conversion
truncates an approximation, and passing it back into a decimal constructor
round-trips through float.

```go
net := price.InexactFloat64() * qty
// float arithmetic on the float from Decimal.InexactFloat64 brings binary
// error back; do the maths in decimal (tofloat)

units := int64(price.InexactFloat64())
// int64 conversion of the float from Decimal.InexactFloat64 truncates a binary
// approximation; round or truncate in decimal (tofloat)

again := decimal.NewFromFloat(price.InexactFloat64())
// decimal.NewFromFloat gets the float from Decimal.InexactFloat64: the round
// trip through float can change the value; keep the decimal (tofloat)
```

Fixed:

```go
net := price.Mul(decimal.NewFromFloat(qty))
units := price.IntPart()
again := price
```

Op-assignments (`f *= 1.2`) and `++`/`--` count as arithmetic, and
`f, _ := d.Float64()` is traced like `d.InexactFloat64()`. Not flagged:
comparing, formatting, returning or storing the float, negating it, `math.Abs`,
rounding it first, and the scaling `f * 100` itself. An integer conversion or a
decimal constructor of the scaled value (`int64(f * 100)`) is left to
`minorunits` or `fromfloat` while that rule is enabled, and reported here when
it is not; so is arithmetic they report: see
[One report per pattern](#one-report-per-pattern).

### `minorunits`

Converting money to integer minor units by scaling and truncating loses a unit
whenever the scaled float lands just below the whole number: with
`f := 19.99`, `int64(f * 100)` is `1998`. (Go evaluates constant expressions
exactly, so the same literal expression would give `1999`.)

```go
cents := int64(price.InexactFloat64() * 100)
// int64(price.InexactFloat64() * 100) truncates: a money value just below a
// whole minor unit loses one; wrap it in math.Round (minorunits)
```

Fixed:

```go
cents := int64(math.Round(price.InexactFloat64() * 100))
// or, staying in decimal:
cents = price.Mul(decimal.NewFromInt(100)).Round(0).IntPart()
```

Any integer type counts, including named ones (`Cents(f * 100)`), and so does
any power of ten written as `100`, `1e2` or `100.0` on either side. The
scaling may sit in a local (`c := f * 100; int64(c)`); the message quotes the
conversion as written there, `int64(c)`. Wrapping the
scaling in `math.Round`, `RoundToEven`, `Ceil`, `Floor` or `Trunc` is the
sanctioned conversion and is never reported by any rule. So is a scaling of
a sum or difference of money rounded to the nearest unit,
`math.Round((price + fee - discount) * 100)` or `RoundToEven`, when every
term is money or a whole number (`float64(qty)`, `math.Round(x)`, an integer
constant): rounding to the nearest minor unit absorbs the error of adding a
few amounts. `Ceil`, `Floor` and `Trunc` do not (`math.Ceil((0.1 + 0.2) *
100)` is 31), so the sum inside them is still checked. A term of unknown origin, or arithmetic
other than `+` and `-` (`price * rate`), is still checked. A scaled float of
unknown origin, such as `int(sec * 1000)` for milliseconds, is left alone: see
[How money is recognised](#how-money-is-recognised).

### `moneytypes`

Opt-in. With `money-types` and `money-fields` configured, flags a value of those
types or fields converted to a float type or used in float arithmetic. It is
reported once, where the money enters float. Given
`money-types: [example.com/billing.Amount, example.com/billing.Price]` with
`type Amount int64` and `type Price float64`:

```go
x := float32(a)
// float32(a) takes money (billing.Amount) into a float, which cannot hold most
// decimal fractions exactly; keep integer minor units or a decimal (moneytypes)

z := float64(a) / 100
// float arithmetic on money (billing.Amount) adds binary rounding error; keep
// integer minor units or a decimal (moneytypes)

y := p * 2
// float arithmetic on money (billing.Price) adds binary rounding error; keep
// integer minor units or a decimal (moneytypes)
```

Fixed:

```go
x := int64(a)
z := decimal.New(int64(a), -2)
y := int64(math.Round(float64(p) * 100)) * 2 // integer minor units
```

Not flagged: integer arithmetic on an integer money type (`a * 2`), comparisons,
a conversion that only renames a float type (`float64(p)` of a `float64` type),
an integer converted to `float64` (`float64(a)`, exact below 2^53, as when an
integer amount of minor units is passed to an API that takes a `float64`;
float arithmetic on it is still flagged), and the rounded scaling
`math.Round(float64(p) * 100)`. An integer converted to `float32`, and a
`float32` converted to `float64`, change the value and are flagged. The
unrounded scaling that `minorunits` reports, `int64(p * 100)` or
`c := p * 100; int64(c)`, and the arithmetic in a decimal constructor argument
that `fromfloat` reports are left to them while they are enabled. It is off by
default because a codebase that keeps some money in float on purpose would see
every such use reported.

### `names`

Opt-in, and needs `pattern`, `arithmetic-pattern`, or both. Treats a numeric identifier or field whose name
matches the pattern as money, and flags it like `moneytypes` does, with the same
exemptions. The diagnostic quotes the name that matched. With
`pattern: "(?i)(amount|price)"`:

```go
x := float64(amountCents) / 100
// float arithmetic on money (by name: amountCents) adds binary rounding error;
// keep integer minor units or a decimal (names)

y := unitPrice * qty
// float arithmetic on money (by name: unitPrice) adds binary rounding error;
// keep integer minor units or a decimal (names)
```

Fixed:

```go
x := decimal.New(amountCents, -2)
y := decimal.NewFromFloat(unitPrice).Mul(decimal.NewFromFloat(qty))
```

While enabled, `minorunits` also treats matching names as money. Only numeric
values match: a `string amount`, a constant, a type named `Price` or a method
call does not. A local read from a matching name is traced to it
(`v := o.Price; v * qty` reports `o.Price`). A local whose own name matches is
a source of its own: in `amount := float32(amountCents); amount / 100` both
the conversion and the division are reported. While `moneytypes` is
enabled, a configured type or field it reports is left to it, even when the
name matches too. A name is a guess, so this is off by default.

#### Arithmetic-only names

Some money-like values are widened to float all the time, and that is fine:
a `float32` rate passed on as `float64(rate)`. Under `pattern`, every such
widening is a finding, and dropping the name from `pattern` also drops the
arithmetic that is the real bug (`rate / 100`, `rate + bonus` in float32).
Put such names in `arithmetic-pattern` instead: a match is money only as an
operand of float arithmetic, and a conversion to float is not reported, so
the trace looks through it to the arithmetic. With
`arithmetic-pattern: "(?i)rate"`:

```go
_ = float64(o.Rate)          // fine: a widening
_ = o.Rate + o.Bonus         // float arithmetic on money (by name: o.Rate)
_ = float64(o.Rate) / 100    // float arithmetic on money (by name: o.Rate)
r := float64(rate); r * qty  // float arithmetic on money (by name: rate)
```

A name both patterns match follows `pattern`. Arithmetic-only names are not
money for `minorunits`, nor as the divisor that makes a division a ratio; in a
rounded sum (`math.Round((rate + bonus) * 100)`) they count as money terms,
like any other.

## One report per pattern

Some expressions match more than one rule. Each pattern has one owning rule,
and the others leave it alone, but only while the owner is enabled; with the
owner off, they report it as they would otherwise:

- `tofloat` leaves to `fromfloat` a decimal constructor call that `fromfloat`
  reports and the arithmetic it blames, inside the argument
  (`decimal.NewFromFloat(f * qty)`) or in the locals the argument reads,
  however many deep and in every branch (`x := f * qty; y := x + 1;
  decimal.NewFromFloat(y)`);
- `tofloat` leaves to `minorunits` an integer conversion that `minorunits`
  reports and the scaling it truncates, with the arithmetic in them and in
  the locals they read (`int64((f + fee) * 100)`, `int64(f * 100)`,
  `c := (f + fee) * 100; int64(c)`, and
  `s := f + fee; c := s * 100; int64(c)`);
- `moneytypes` and `names` leave to `minorunits` the unrounded power-of-ten
  scaling it reports (`int64(p * 100)`, `c := p * 100; int64(c)`), as they
  leave alone the rounded form; other arithmetic in the conversion
  (`p + q` in `int64((p + q) * 100)`), and more float arithmetic on the
  scaled value (`c * qty` after `c := p * 100; int64(c)`), is still theirs;
- `moneytypes` and `names` leave to `fromfloat` a decimal constructor call it
  reports and the arithmetic it blames (`decimal.NewFromFloat(price * qty)`);
- `names` leaves to `moneytypes` what `moneytypes` reports, a configured type
  or field entering float, even when its name matches the pattern too.

A rule defers only where the owner really reports, judged by the owner's own
detection with the same settings: in `decimal.NewFromFloat(math.Max(f*qty, 1))`
`fromfloat` sees no arithmetic, so `tofloat` still reports `f*qty`, and in
`f := d.InexactFloat64(); int64(f)` there is no scaling for `minorunits`, so
`tofloat` reports the conversion.

## How money is recognised

The rules never guess from a float alone. A value is money when it comes from:

- **a decimal**: the result of `Decimal.Float64` or `Decimal.InexactFloat64`
  (`tofloat`, `minorunits`);
- **a configured type or field**: `money-types` and `money-fields`, matched by
  type, not by name, so an alias, a pointer, a promoted field of an embedded
  struct, and an aliased import all match (`minorunits`, `moneytypes`);
- **a matching name**, only with `names` enabled (`minorunits`, `names`).

Money keeps its status through parentheses, sign, numeric conversions,
`math.Abs` and arithmetic with other values. A division by money is the exception:
`paid / due` or `price / oldPrice` is a ratio (a share, a growth factor), not
money, so it may enter float, and `float64(paid) / float64(due)` is not
reported as arithmetic on money. Money divided by a plain number
(`amount / 3`) is still money. The divisor counts as money by the same
rules as any value. A local keeps the type it was declared with, though:
`share := a / b` of two configured `Amount`s is an `Amount`, and so money by
type. Within one function, a local
variable is traced to its assignments (`f := d.InexactFloat64(); int64(f * 100)`
is flagged); if any assignment written before the use is money, so is the
local. An op-assignment counts as the arithmetic it does: after
`sum += d.InexactFloat64()`, `sum` holds `sum + d.InexactFloat64()`, and
`x++` is `x += 1`. A named result is traced like a local. A
rounding call assigned to a local (`c = math.Round(c)`) makes it a whole
number when it runs on every path to the use, that is, when the use is in
the same block or case clause, after it: the assignments written before the
latest such one no longer count as a decimal float or as a fraction to
truncate, and those after it do. Rounded money is still money, so a
configured type, field or name before the rounding still makes the local
money for `moneytypes` and `names`. A rounding inside an `if`, `else`,
`switch` case or loop body that does not also hold the use ends nothing:
the earlier values still reach the use. Order is by position in the source,
not control flow, so a value assigned later in a loop body and read on the
next iteration is missed, which can only leave a value unknown.
Tracing stops at the function boundary: parameters, package variables, results
of other calls, and a closure's captured locals are of unknown origin.

**A float of unknown origin is never flagged.** `int(sec * 1000)` is a
millisecond conversion, not money, and the linter cannot tell otherwise.
`fromfloat` is the exception that needs no source: it looks only at the shape
of the argument passed to the decimal constructor.

Calls are resolved through type information, so aliased imports
(`import dec "github.com/shopspring/decimal"`) and dot imports match, and a
same-named function or method elsewhere does not. A call through a function
value or method value held in a variable (`nf := decimal.NewFromFloat;
nf(a * b)`, or `g := d.InexactFloat64; g() * 2`) is not resolved, and goes
unreported. Package-level initialisers
and closures are checked like function bodies. In generic code, a type
parameter whose type set holds only floats (`~float32 | ~float64`) is a
float, and one holding only integers is an integer. `_test.go` files are skipped
unless `include-tests` is set.

## Suppressing with `//nolint`

Use the plugin name **`moneycheck`**, not a rule name:

```go
cents := int64(f * 100) //nolint:moneycheck // f is checked to have at most two decimals

//nolint:moneycheck // generated fixtures
package legacy
```

golangci-lint applies the directive, with its usual rules: one on the line
where the finding is reported suppresses it, one on a line of its own covers
the declaration or statement that starts on the next line (above a `func`, the
whole function), and one before the `package` clause covers the file. A bare
`//nolint` (also with an explanation, `//nolint // why`) and `//nolint:all`
work too, and `moneycheck` can sit in a list (`//nolint:errcheck,moneycheck`).
`//nolint:minorunits` does **not** suppress anything: golangci-lint knows the
whole plugin as one linter. To turn a rule off
everywhere, set its `enabled: false`.

The analyzers report every finding and leave the filtering to golangci-lint,
so [`nolintlint`](https://golangci-lint.run/docs/linters/configuration/#nolintlint)
with `allow-unused: false` sees which `//nolint:moneycheck` directives are in
use and flags only the stale ones.

## Supported libraries

- [`github.com/shopspring/decimal`](https://github.com/shopspring/decimal):
  `NewFromFloat`, `NewFromFloat32`, `NewFromFloatWithExponent`,
  `NewFromString` and `RequireFromString` (for a formatted float),
  `Decimal.Float64`, `Decimal.InexactFloat64`.

The analyzers never import a decimal library; they recognise its functions by
import path and name. CI builds a conformance module against the real library,
so a signature change upstream fails the build here first, and against the stub
the tests use, so the stub stays true to it.

### `NewFromFloatWithExponent` is not shortest-form

Unlike `NewFromFloat`, `NewFromFloatWithExponent(f, exp)` rounds the float's
exact binary value, half up, to `10^exp`. `1.005` is stored as
`1.00499999999999989...`, so `NewFromFloatWithExponent(1.005, -2)` is `1.00`,
not `1.01`. `fromfloat` applies its arithmetic and widening checks to it, and
leaves a plain variable alone as it does for `NewFromFloat`, but a plain
variable can still round the "wrong" way at a fine exponent. Prefer
`NewFromFloat(f).Round(-exp)` when the decimal reading of `f` is what you mean.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md). Generated from
[golangci-plugin-template](https://github.com/samgozman/golangci-plugin-template).

## License

[MIT](LICENSE)
