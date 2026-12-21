# CLAUDE.md

This file guides coding agents working in this repository. `AGENTS.md` is a
symlink to it.

## What this is

A [golangci-lint](https://golangci-lint.run) module plugin registered as
`moneycheck`. It catches money handled as binary floats around decimal types
and integer minor units. Each rule is an analyzer in its own package under
`moneycheck/`: `fromfloat`, `tofloat`, `minorunits`, `moneytypes`, `names`.
`README.md` covers the user-facing behaviour and settings; `CONTRIBUTING.md`
the contributor workflow. This file is for working on the code.

## Commands

`make help` lists every target. The common ones:

```bash
make test          # go test -race -v ./...
make cover-check   # tests + coverage gate (CI fails below 90%)
make vet           # go vet ./...
make tidy          # go mod tidy in every module: fixtures, stub, conformance (CI fails on any change)
make conformance   # build ./conformance against the real decimal library and the stub
make build         # build ./bin/custom-gcl with the plugin compiled in
make run           # self-lint this repo with that binary
```

`make build` downloads golangci-lint at the version `.custom-gcl.yml` pins and
builds it with the local Go (or a newer one, if golangci-lint needs it);
`make conformance` downloads the real decimal library; the others need only Go.

Run a single test: `go test -race -run TestFromFloat_Traced ./moneycheck/fromfloat/`.

Each analyzer's `testdata/`, `conformance/` and
`moneycheck/internal/decimalstub/` are **separate Go modules**, so `./...` from
the root never touches them; `analysistest` loads each `testdata/` itself.

golangci-lint caches results and does not reliably notice a rebuilt plugin. After
`make build`, run `./bin/custom-gcl cache clean` before trusting `make run`.

## Architecture

- `moneycheck/plugin.go`: `register.Plugin(name, New)`. It maps the
  `.golangci.yml` `settings:` block onto each analyzer's `Settings` and lists the
  analyzers in `BuildAnalyzers`. Options shared by several rules
  (`money-types`, `money-fields`, `include-tests`) sit at the top level; each rule
  has its own nested block (`settings.fromfloat.*`). Fields are pointers so unset
  differs from an explicit false; `deref` flattens them to plain values, with the
  default next to the field. `New` validates the settings (malformed type or
  field names, the names patterns), and unknown keys fail to decode. The validated
  `moneysrc.Config` is passed to the rules that look for money; the names
  patterns are in it only while the `names` block is enabled. `pattern` gives
  the `Named` signal (money everywhere); `arithmetic-pattern` gives `Arith`,
  which only `names` asks for and only for float arithmetic: `floatentry`
  drops it for conversions, and a trace for it looks through float
  conversions so the arithmetic after a widening is where it is reported.
  `GetLoadMode` returns `LoadModeTypesInfo`: every rule resolves calls, types
  and fields through `pass.TypesInfo`.
- `moneycheck/<rule>/`: one analyzer per package, holding only its own domain
  logic. `fromfloat` and `tofloat` work on the decimal library's float boundary;
  `minorunits`, `moneytypes` and `names` on money values found by `moneysrc`.
- `moneycheck/internal/`: code shared by the analyzers, so it is not copied
  into each:
  - `declib/`: the decimal libraries' float boundary, as a table keyed by
    library (`Libraries`), and the matchers `FromFloatArg`, `FromStringArg`
    and `IsToFloatCall`.
  - `floatfmt/`: the strconv and fmt calls that format one float into the
    text of a number (`Float`), for a float that reaches a decimal through
    `NewFromString`.
  - `floatexpr/`: pure float predicates (`IsFloat`, `IsArith`, power-of-ten
    scaling, rounding calls).
  - `moneysrc/`: `Config` (money types, fields, name patterns) and the
    per-function `Tracer` that follows a value through locals to its source.
    Build it with `NewFuncTracer`, which also traces named results. A use
    sees only the assignments written before it (from the latest rounding
    one on), and `x op= y` and `x++` are recorded as a made-up `x op y` and
    `x + 1` that are not in `types.Info`: type an expression from
    `Tracer.Assignments` with `Tracer.TypeOf`.
  - `owner/`: runs the owning rules' detection (`leak`, `truncation`) over
    a whole function before a deferring rule reports, since through a local
    the arithmetic is written before the call the owner reports.
  - `leak/`, `truncation/`, `floatentry/`: each rule's detection where
    another rule needs it too. `leak` is `fromfloat`'s (does the float a
    constructor reads, as its argument or formatted into its string
    argument, already carry binary error: `leak.Find`), `truncation` is
    `minorunits`' (an unrounded integer conversion of scaled money), and
    `floatentry` is what `moneytypes` and `names` share (where money enters
    float, and the sanctioned rounded scaling). The rule packages keep only
    the messages and the walk.
  - `decimalstub/`: a stand-in decimal module that the fixtures resolve through
    a `replace` in their `testdata/go.mod`.

The analyzers **never import a decimal library**. They match its functions by
import path and name through `go/types`, resolving the callee via
`pass.TypesInfo`, so aliased and dot imports match and a same-named function
elsewhere does not. The library appears only in fixtures, through the shared
stub, and `conformance/` asserts at compile time that the stub's signatures
still match the real library's: `make conformance` builds the same assertions
against the real library and, through a `replace` in a throwaway copy of
`conformance/go.mod`, against the stub.

## Adding a decimal library

1. Add an entry to `declib.Libraries`: import path, decimal type name, the
   float constructors and float-loading methods with the index of their float
   argument, the methods whose first result is a float, and the functions
   that parse a decimal from a string with the index of that argument.
2. Add a stub module for it under `moneycheck/internal/` with the real
   signatures of every symbol the rules match (and those the fixtures need),
   and a `replace` for it in each `testdata/go.mod` that uses it.
3. Add compile-time assertions to `conformance/conformance.go` for the same
   symbols, require the real library in `conformance/go.mod`, and run
   `make conformance`.
4. Add fixtures that use the new library to each rule it affects, and list it
   under "Supported libraries" in `README.md`.

## Copy `fromfloat` to add a rule

Create a sibling package next to `fromfloat/` that exposes
`NewAnalyzer(Settings) *analysis.Analyzer`. Add a settings block for it to
`Settings` in `plugin.go`, and append it to `BuildAnalyzers`. The `new-analyzer`
skill in `.claude/skills/` walks through the steps.

Within the package:

- `<name>.go`: the `Settings` struct, `NewAnalyzer`, and the `checker` type that
  carries settings through the walk (no package-level mutable state). `run` walks
  the AST, skipping `_test.go` files unless `IncludeTests` is set, and
  hands off. It never reads `//nolint` (see below).
- `check.go`: the matching logic, the message, the `name` constant (the
  analyzer's name and its diagnostic tag), and pure helpers
  specific to this rule. Detection another rule also asks lives in
  `internal/` instead (`fromfloat`'s is in `internal/leak`, so its
  `check.go` holds only the message).

## Design principles

- **An always-on baseline with no false positives; stricter checks are opt-in.**
  A rule that can misfire gets its own setting and is off by default
  (`moneytypes`, `names`).
- **A float of unknown origin is never money.** Money comes from a decimal, a
  configured type or field, or (opt-in) a matching name. Tracing stays inside
  one function (its body and named results); parameters, package
  variables, call results and a closure's captured locals are unknown.
- **Skip what can't be resolved statically** rather than guess. A call whose
  callee doesn't resolve to a `*types.Func` is not reported.
- **The rounded scaling is sanctioned everywhere.** A power-of-ten scaling
  wrapped in `math.Round`, `RoundToEven`, `Ceil`, `Floor` or `Trunc` is never
  reported by any rule, and neither is one of a `+`/`-` sum whose terms are
  each money or a whole number (`floatentry.Sanctioned`, judged with the
  shared money configuration in every rule).
- **Report once.** Each misuse is reported where the money first enters float
  or arithmetic, not again on every expression built on it.
- **One owner per pattern.** Where two rules match the same expression, the
  non-owner skips it only while the owner is enabled, and only where the
  owner's own detection (from `internal/`) reports it. `plugin.go` passes the
  owners' enabled flags in each deferring rule's `Settings`. Test both the
  deferral and the fallback with the owner off.
- **Tag every diagnostic with its source.** Messages end in `(fromfloat)` and so
  on: the rule name, which is also its settings block.
- **Reject bad config loudly.** Unknown keys and invalid values (a malformed
  type or field name, a bad `names.pattern` or `names.arithmetic-pattern`,
  or neither while `names` is enabled) fail at startup in
  `New`; never fall back silently.

## Gotcha: `//nolint` names the plugin, not the analyzer

golangci-lint knows the whole plugin as `moneycheck`, so `//nolint:moneycheck`,
`//nolint:all` or a bare `//nolint` suppresses a diagnostic. `//nolint:fromfloat`
does **not**. The analyzers never suppress anything themselves: golangci-lint's
nolint processor filters their diagnostics by the plugin name. If an analyzer
dropped them, golangci-lint would never see the finding, `nolintlint` with
`allow-unused: false` would call every `//nolint:moneycheck` unused, and its
`--fix` would delete them. So `analysistest` sees every finding, and each
rule's `nolint` fixture expects a diagnostic under a directive.

## Tests

- Behaviour is verified with `analysistest` fixtures under each rule's
  `testdata/`: **one package per scenario** (flagged, benign, traced, aliased,
  disabled, nolint, tests, includetests, and so on),
  with `// want` regexps next to the expected diagnostics. The fixture is the
  spec, so keep it readable. `moneytypes` and `names` fixtures declare their
  configured types in a local `model` package.
- A fixture with no `// want` only proves something if the analyzer would
  otherwise report there. When adding a negative fixture, break the detection
  briefly so it accepts everything (e.g. make the guard in the rule's
  `check.go`, or in `internal/leak` for `fromfloat` and `internal/truncation`
  for `minorunits`, return true), then check the test fails with
  `unexpected diagnostic`:
  `go test -run 'Test<Name>' ./moneycheck/<name>/ 2>&1 | grep -c 'unexpected diagnostic'`,
  and `git checkout` the file. A break that doesn't compile fails too, but
  proves nothing.
- Each fixture module is named `<analyzer>fixtures` (`fromfloatfixtures`), so
  modules never clash. The fixture checklist is in the `new-analyzer` skill.
- Pure helpers and the plugin wiring have white-box `*_internal_test.go` tests.
  Fixture runs don't count toward another package's coverage, so a shared
  `internal/` package needs its own unit tests.
- The `internal/` packages that type-check snippets each carry a copy of the
  same harness in `typecheck_internal_test.go`. That is deliberate: as a test
  file it stays out of the coverage profile, while a shared non-test package
  would add its error paths to it. Keep the copies identical apart from the
  package clause (`owner` drops the unused `uses` helper).
- Aim for **100% coverage**; CI enforces 90% via `make cover-check`. When changing
  behaviour, add or update a fixture and a unit test for any new helper.

## Style

Comments explain *why* a non-obvious thing is done, not what the code plainly
says. Keep changes small: one behavioural change per PR. Add a `CHANGELOG.md`
entry for anything a user of the plugin would notice (rules, messages, settings,
`//nolint` handling, the golangci-lint version), and update `README.md` when
behaviour changes. Internal-only changes (tests, CI, refactors, docs for
contributors) need no entry.

### Commit messages

Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`<type>[optional scope]: <description>`.

**Types**: `feat`, `fix`, `chore`, `docs`, `test`, `ci`, `refactor`, `perf`,
`style`, `build`, `revert`. Use the analyzer name as the scope where it fits,
e.g. `feat(fromfloat): …`. The body explains why, and for a rule lists the
false-positive guards.
