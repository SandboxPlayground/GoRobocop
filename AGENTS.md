# AGENTS.md — GoRobocop Engineering & Maintenance Guide

This guide documents GoRobocop's architecture, safety invariants, and the exact workflow for extending the codebase without regressions.

## Architecture Map

Dependencies are strictly acyclic and flow downward with zero global mutable state:

```
cmd/gorobocop/main.go         Thin process entrypoint (os.Exit only)
  └── internal/cli            Flag parsing, --init, --list-cops, exit code mapping (0/1/2)
        ├── internal/catalog  Wires fresh instances of all 16 built-in cops into *cop.Registry
        ├── internal/config   .gorobocop.yml discovery, YAML decoding, ** glob matching
        ├── internal/runner   File discovery, generated-file skip, execution, autocorrect loop
        └── internal/formatter
              ├── text.go     RuboCop-style report + source snippet + tab-aware caret
              ├── json.go     Structured JSON report
              └── sarif.go    SARIF 2.1.0 report for GitHub Code Scanning

internal/cop                  Core domain types (stdlib-only)
  ├── cop.go                  Cop, Autocorrector, Configurable, Context, Offense, TextEdit
  ├── options.go              Strict YAML option parsing helpers
  ├── directive.go            // gorobocop:disable / enable parser
  ├── edit.go                 Overlap-safe back-to-front edit engine + go/format.Source gate
  ├── registry.go             Deterministic, instance-scoped cop Registry
  ├── coptest/                Shared unit test runner & golden autocorrect helper
  ├── lint/                   Lint/* cops (Warning severity)
  ├── style/                  Style/* cops (Convention severity)
  ├── metrics/                Metrics/* cops (Convention severity, configurable thresholds)
  └── naming/                 Naming/* cops (Convention severity)
```

## Engineering Invariants

1. **No global mutable state**: registries and cops are freshly constructed per run via `catalog.NewRegistry()`. Never use package-level mutable registries or `init()` registration.
2. **Self-dogfooding must pass with 0 offenses**: GoRobocop runs all 16 default cops against its own source tree in both `make lint` and `internal/runner/dogfood_test.go`. Do not add `// gorobocop:disable` comments to silence sloppy code in this repository.
3. **Zero-false-positive bias**:
   - Resolve package qualifiers via `ctx.ImportPath(ident.Name)` instead of matching identifier names blindly (`fmt`, `strings`, `errors`).
   - Respect Go scoping and idioms (e.g., closures inside loops for `Lint/DeferInLoop`, `if`-init variables referenced in `else` and `else if` chains for `Style/RedundantElse`, `Test*` funcs in `*_test.go` for `Naming/ExportedDoc`, exact `pkg.Pkg` names and word prefixes like `log.Login` for `Naming/PackageStutter`).
4. **Autocorrect safety invariants**:
   - Compute byte offsets strictly via `ctx.Offset(pos)` (`FileSet.PositionFor(pos, false)` — unadjusted offsets).
   - Never attach `Edits` when replacing a span would delete embedded comments (`ctx.HasCommentBetween(...)`).
   - Preserve operator precedence when synthesizing expressions (e.g., parenthesizing negated binary expressions in `Style/RedundantBoolCompare`).
   - All edits pass through `cop.ApplyEdits`, which validates bounds, rejects overlaps, applies back-to-front, and validates syntax via `go/format.Source`. If validation fails, the file on disk is left untouched.

## How to Add a New Cop

1. Choose the department (`internal/cop/lint`, `style`, `metrics`, or `naming`) and create `<cop_slug>.go` + `<cop_slug>_test.go`.
2. Implement `cop.Cop` (`Name`, `Department`, `Description`, `DefaultEnabled`, `Check`).
   - Implement `cop.Autocorrector` (`Autocorrectable() bool`) if emitting `TextEdit`s.
   - Implement `cop.Configurable` (`Configure(map[string]any) error`) if accepting YAML options, using `cop.RejectUnknownOptions`, `cop.ParseIntOption`, and `cop.ParseBoolOption`.
3. Register the constructor in the department's `register.go` (`All()`). `catalog.NewRegistry()` picks it up automatically.
4. Write table-driven tests using `coptest.Run` covering:
   - Positive offense cases
   - False-positive guards / Go edge cases
   - Inline `// gorobocop:disable` suppression
   - Config overrides & invalid-option errors (if `Configurable`)
   - Exact golden before/after checks via `coptest.Autocorrect` (if `Autocorrector`)
5. Update the Cop Catalog table in `README.md` (and `config.StarterYAML()` if configurable defaults should be documented).
6. Run `make verify`.

## Verification Commands

```bash
# Full local verification gate (gofmt, go vet, race tests + coverage, build, self-lint)
make verify

# Individual checks
gofmt -l .
go vet ./...
go test -race -cover ./...
go build ./...
go run ./cmd/gorobocop ./...
```
