---
name: new-analyzer
description: Scaffold a new analyzer in this golangci-lint plugin by copying fromfloat, wiring it into plugin.go and its settings, and adding analysistest fixtures. Use when asked to add a new check, rule or analyzer.
---

# New analyzer

Add a check to this plugin by copying the `fromfloat` analyzer. Read `CLAUDE.md`
first for the architecture and design principles.

## 1. Pin down the rule

Settle these before writing code. Take what the request or its spec already
answers; ask the user only about the rest. If the run is spec-driven and nobody
is there to ask, pick the conservative answer (opt-in, fewer reports), note the
choice in the PR, and go on.

1. **The rule.** What is flagged, the message, and the fix. Choose a short
   lower-case analyzer name; it is also the diagnostic tag.
2. **The scenarios.** What must be reported, and what looks similar but must
   not be. Each becomes a fixture package (see step 5).
3. **The node kinds.** Calls, operators (`*ast.BinaryExpr`), conversions,
   assignments (`*ast.AssignStmt`, `*ast.IncDecStmt`), declarations or types.
   Each gets a case in `run`'s type switch, as in `tofloat/check.go`.
4. **The load mode.** Does it need type information, or only the syntax tree
   (comments, layout, naming)? The plugin has one load mode for all analyzers;
   use `LoadModeSyntax` only if every analyzer works without `pass.TypesInfo`.
5. **Settings.** On by default or opt-in? Which options? A rule that can produce
   false positives is opt-in. Is an option shared with other rules
   (`money-types`, `money-fields`, `include-tests`)? Then read the shared one.
6. **A new decimal symbol?** If the rule needs one the table doesn't list, see
   step 4.

## 2. Copy the package

Below, `<plugin>` is the plugin directory (the one holding `plugin.go`) and
`<name>` is the new analyzer.

1. Copy `<plugin>/fromfloat/` to `<plugin>/<name>/`. Rename `fromfloat.go` and
   `fromfloat_test.go`, and the package clause. Write a `<name>_internal_test.go`
   only for a pure helper you keep in the package.
2. In `<name>.go`, keep the shape: `Settings`, `NewAnalyzer`,
   the `checker`, `run` and call dispatch. Change the analyzer `Doc`, the node
   types it inspects, and the settings; `Name` comes from the `name` constant.
3. Put the matching logic in `check.go`, and set the `name` constant to
   `<name>`: it is the analyzer's name and the tag that ends its diagnostics.
   If another rule must ask whether this one reports an expression (to leave it the pattern), put the detection in a
   package under `internal/` instead, as `fromfloat` does with `internal/leak`.
4. Delete `testdata/` scenarios that don't apply. Keep `testdata/go.mod`, and
   rename its module to `<name>fixtures` (and every import path in
   `<name>_test.go`). Module names must differ between analyzers.

Matching patterns worth knowing:

- Resolve callees with `typeutil.StaticCallee(pass.TypesInfo, call)`, or
  through `declib` for decimal calls, so aliased, dot-imported, parenthesised
  and instantiated callees match.
- Call `types.Unalias` on a type before asserting `*types.Named`, then compare
  the package path and name. Match a method on another package's type through
  its receiver type, as `declib`'s `isType` does (pointer receivers included).
- For operators and conversions use `pass.TypesInfo.TypeOf(expr)`, and
  `pass.TypesInfo.Types[call.Fun].IsType()` to tell a conversion from a call.
- If an operand's origin can't be resolved statically, don't report: a float
  of unknown origin is never money.

## 3. Wire it into the plugin

In `<plugin>/plugin.go`:

1. Add a block to `Settings` as `json:"<name>"`: `RuleSettings` when `enabled`
   is the only option, otherwise a `<Name>Settings` struct with pointer fields
   (`*bool`, `*string`) and `json` tags in kebab case. Pick a Go field name
   that doesn't collide with a shared top-level option: the `moneytypes`
   block is `MoneyTypesRule`, next to the shared `MoneyTypes` list.
2. Append `<name>.NewAnalyzer(...)` to `BuildAnalyzers`, passing the shared
   `include-tests`, and each setting through `deref` with its default.
   A rule that looks for money values takes `Money: p.money` (the validated
   `money-types`, `money-fields` and, while enabled, the names pattern) and
   asks `moneysrc` whether an expression is money; a float of unknown origin
   never is.
3. Change `GetLoadMode` only if step 1 decided so.

In `plugin_internal_test.go`, add `<name>` to the expected analyzer names and
its settings to `TestNew`, and a config error for any value `New` must reject.
Document the settings in `.golangci.yml`; unknown keys are rejected.

## 4. Decimal library symbols

Match library calls through `internal/declib` (`FromFloatArg`,
`IsToFloatCall`); never import a decimal library. If the rule needs a symbol
the table doesn't list yet:

1. Add it to the library's entry in `declib.Libraries` (or add the library).
2. Declare it, with the real signature, in `internal/decimalstub/`.
3. Assert the same signature in `conformance/conformance.go`, naming the rule
   in the comment, and run `make conformance`.

## 5. Fixtures

Under `<plugin>/<name>/testdata/`, add one package per scenario, with `// want`
regexps on the reported lines, and a `Test<Name>_<Scenario>` per settings
combination in `<name>_test.go`. `testdata/go.mod` requires
`github.com/shopspring/decimal v0.0.0` and replaces it with
`../../internal/decimalstub`. A rule that reads configured types declares them
in a local `model` package. Cover:

- `flagged`: every form the rule reports.
- `benign`: look-alikes that must not be reported (same name in another
  package, a local function or method with the same name, a method on a
  different type, the sanctioned rounded scaling).
- `aliased` and `dotimport`: the library under another name, and dot-imported.
- `traced`: a value that reaches the reported spot through a local variable;
  and `unknown`: a value of unknown origin (a parameter, a call result), which
  is not reported.
- `disabled` (if the rule can be turned off), and for an opt-in rule, an
  enabled rule with empty config that reports nothing (as
  `moneytypes/testdata/empty`). Where empty config is invalid, as for `names`
  without a pattern, test the config error in `plugin_internal_test.go`.
- `tests` and `includetests`.
- `nolint`: a finding under a trailing and an own-line `//nolint:moneycheck`
  is still reported (`// want`). golangci-lint filters by the plugin name; an
  analyzer that filtered too would make `nolintlint` call every directive
  unused.

Every fixture without a `// want` must be proven: break the detection so it
would report there, run the test, and restore. A break that doesn't compile
also fails the test and proves nothing, so check the failure is
`unexpected diagnostic`. A reliable break is to make the guard accept
everything (in `check.go`, or in the `internal/` package holding the rule's
detection):

```bash
# e.g. temporarily make the guard `return true`, then:
go test -run 'Test<Name>' ./<plugin>/<name>/ 2>&1 | grep -c 'unexpected diagnostic'
git checkout -- <the file you broke>
```

## 6. Check

```bash
make cover-check   # 100% is the aim, 90% the floor
make vet
make tidy && git status --porcelain   # must print nothing
make conformance
```

Optional locally (CI's `lint` job runs it; it needs the golangci-lint CLI and
a few hundred MB of disk):

```bash
make build && ./bin/custom-gcl cache clean && make run
```

Add a `CHANGELOG.md` entry under `Unreleased`. In `README.md`, add the rule to
the "What it catches" table and the settings reference, and give it a section
with a flagged and a fixed example. Document the setting in `.golangci.yml`.
