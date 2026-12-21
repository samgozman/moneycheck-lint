---
name: new-analyzer
description: Scaffold a new analyzer in this golangci-lint plugin by copying fromfloat, wiring it into plugin.go and its settings, and adding analysistest fixtures. Use when asked to add a new check, rule or analyzer.
---

# New analyzer

Add a check to this plugin by copying the `fromfloat` analyzer. Read `CLAUDE.md`
first for the architecture and design principles.

## 1. Ask first

Before writing code, ask the user for anything the request doesn't already say:

1. **The rule.** What is flagged, what message is shown, and what the fix is.
   Choose a short lower-case analyzer name; it also becomes the diagnostic tag.
2. **The scenarios.** What must be reported, and what looks similar but must
   not be. Each becomes a fixture package.
3. **The load mode.** Does the rule need type information (resolving calls,
   types, imports) or only the syntax tree (comments, layout, naming)? The plugin
   has one load mode for all analyzers. Use `LoadModeSyntax` only if every
   analyzer works without `pass.TypesInfo`.
4. **Settings.** Is the rule on by default or opt-in? Which options does it take?
   A rule that can produce false positives should be opt-in.

## 2. Copy the package

Below, `<plugin>` is the plugin directory (the one holding `plugin.go`) and
`<name>` is the new analyzer.

1. Copy `<plugin>/fromfloat/` to `<plugin>/<name>/`. Rename `fromfloat.go` and
   `fromfloat_test.go`, and the package clause.
2. In `<name>.go`, keep the shape: `Settings` (including `Plugin`), `NewAnalyzer`,
   the `checker`, `run` and call dispatch. Change the analyzer `Doc`, the node
   types it inspects, and the settings; `Name` comes from the `name` constant.
3. Put the matching logic in `check.go`, and set the `name` constant to
   `<name>`: it is the analyzer's name and the tag that ends its diagnostics. If another rule must ask whether this
   one reports an expression (to leave it the pattern), put the detection in a
   package under `internal/` instead, as `fromfloat` does with `internal/leak`.
4. Delete `testdata/` scenarios that don't apply. Keep `testdata/go.mod`, and
   rename its module to `<name>fixtures`.

## 3. Wire it into the plugin

In `<plugin>/plugin.go`:

1. Add a block to `Settings` as `json:"<name>"`: `RuleSettings` when `enabled`
   is the only option, otherwise a `<Name>Settings` struct with pointer fields
   (`*bool`, `*string`) and `json` tags in kebab case.
2. Append `<name>.NewAnalyzer(...)` to `BuildAnalyzers`, passing `Plugin: name`,
   the shared `include-tests`, and each setting through `deref` with its default.
   A rule that looks for money values takes `Money: p.money` (the validated
   `money-types`, `money-fields` and, while enabled, the names pattern) and
   asks `moneysrc` whether an expression is money; a float of unknown origin
   never is.
3. Change `GetLoadMode` only if step 1 decided so.

In `plugin_internal_test.go`, add `<name>` to the expected analyzer names and
its settings to `TestNew`. Document the settings in `.golangci.yml`.

## 4. Decimal library symbols

Match library calls through `internal/declib` (`FromFloatArg`,
`IsToFloatCall`); never import a decimal library. If the rule needs a symbol
the table doesn't list yet:

1. Add it to the library's entry in `declib.Libraries` (or add the library).
2. Declare it, with the real signature, in `internal/decimalstub/`.
3. Assert the same signature in `conformance/conformance.go`, naming the rule
   in the comment, and run `make conformance`.

## 5. Fixtures

Under `<plugin>/<name>/testdata/`, add one package per scenario from step 1,
with `// want` regexps on the reported lines. `testdata/go.mod` requires
`github.com/shopspring/decimal v0.0.0` and replaces it with
`../../internal/decimalstub`. Always include `benign` look-alikes, `traced`
(through a local), `aliased`, `disabled` (if the rule can be turned off), `tests`
and `includetests`, and the `nolint`, `nolintall` and `nolintfile` cases. A rule
that reads configured types declares them in a local `model` package.
Add a `Test<Name>_<Scenario>` per settings combination in `<name>_test.go`.

For every negative fixture, break the code briefly and check the test fails, so
the fixture proves something.

## 6. Check

```bash
make cover-check   # 100% is the aim, 90% the floor
make vet
make tidy && git status --porcelain   # must print nothing
make conformance
make build && ./bin/custom-gcl cache clean && make run
```

Add a `CHANGELOG.md` entry under `Unreleased`. In `README.md`, add the rule to
the "What it catches" table and the settings reference, and give it a section
with a flagged and a fixed example. Document the setting in `.golangci.yml`.
