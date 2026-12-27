# GoRobocop

[![CI](https://github.com/SandboxPlayground/GoRobocop/actions/workflows/ci.yml/badge.svg)](https://github.com/SandboxPlayground/GoRobocop/actions/workflows/ci.yml)

A RuboCop-inspired static analyzer and safe `--autocorrect` CLI for Go, built directly on Go's `go/ast`, `go/parser`, `go/token`, and `go/format` packages.

## Features

- **16 high-signal cops across 4 departments** (`Lint`, `Style`, `Metrics`, `Naming`) designed for zero false positives.
- **Syntax-verified `--autocorrect` (`-a`)**: applies byte-offset `TextEdit`s back-to-front with overlap detection, comment preservation, and `go/format.Source` validation so autocorrection never writes invalid Go syntax.
- **Inline suppression directives**: `// gorobocop:disable CopName` (same line or line above), comma-separated lists, `all`, department names, and `disable` / `enable` block ranges.
- **Zero-config defaults with `.gorobocop.yml` overrides**: auto-discovered from the working directory or passed via `--config`.
- **Multiple report formats**: RuboCop-style `text` (with source line + caret), structured `json`, and `sarif` (SARIF 2.1.0 for GitHub Code Scanning).
- **Minimal dependencies**: Go standard library + `gopkg.in/yaml.v3` only.

## Installation

```bash
go install github.com/SandboxPlayground/GoRobocop/cmd/gorobocop@latest
```

Or build locally:

```bash
make build
./bin/gorobocop --list-cops
```

## Quick Start

```bash
# Inspect the current repository
gorobocop ./...

# Apply safe autocorrections in place
gorobocop --autocorrect ./...

# Run only specific cops or departments
gorobocop --only Style/AnyInterface,Lint ./...

# Exclude a department or cop
gorobocop --except Metrics ./...

# Generate a starter .gorobocop.yml
gorobocop --init

# List all built-in cops and autocorrect capabilities
gorobocop --list-cops

# Output JSON or SARIF 2.1.0
gorobocop --format json ./...
gorobocop --format sarif ./... > gorobocop.sarif
```

### Exit Codes

| Code | Meaning |
| --- | --- |
| `0` | Clean (no remaining offenses), or `--list-cops` / `--init` / `--version` succeeded |
| `1` | One or more offenses detected |
| `2` | CLI flag error, invalid configuration, unknown cop name, I/O error, or Go syntax error |

## Built-in Cop Catalog

### Lint

| Cop | Severity | Autocorrect | Options | Description |
| --- | --- | --- | --- | --- |
| `Lint/EmptyBranch` | Warning (`W`) | No | `allow_comments` (default `true`) | Empty `if`, `else`, `for`, `range`, or `switch` bodies |
| `Lint/DeferInLoop` | Warning (`W`) | No | — | `defer` executed directly inside a `for`/`range` loop (ignores closures) |
| `Lint/SprintfNoVerbs` | Warning (`W`) | Yes | — | `fmt.Sprintf("plain")` with no format verbs → `"plain"` |
| `Lint/DuplicateImport` | Warning (`W`) | No | — | Duplicate import paths within the same file |

### Style

| Cop | Severity | Autocorrect | Options | Description |
| --- | --- | --- | --- | --- |
| `Style/AnyInterface` | Convention (`C`) | Yes | — | `interface{}` → `any` |
| `Style/RedundantBoolCompare` | Convention (`C`) | Yes | — | `x == true`, `x == false`, `x != true`, `x != false` → `x` / `!x` |
| `Style/StringsReplaceAll` | Convention (`C`) | Yes | — | `strings.Replace(s, old, new, -1)` → `strings.ReplaceAll(s, old, new)` |
| `Style/RedundantElse` | Convention (`C`) | No | — | Unnecessary `else` after `return`, `break`, `continue`, or `goto` |
| `Style/ErrorStringFormat` | Convention (`C`) | No | — | `errors.New` / `fmt.Errorf` literals capitalized or ending with punctuation |

### Metrics

| Cop | Severity | Autocorrect | Options | Description |
| --- | --- | --- | --- | --- |
| `Metrics/FunctionLength` | Convention (`C`) | No | `max_lines` (default `60`) | Max non-blank, non-comment lines in a function body |
| `Metrics/CyclomaticComplexity` | Convention (`C`) | No | `max_complexity` (default `15`) | Max McCabe cyclomatic complexity per function |
| `Metrics/ParameterCount` | Convention (`C`) | No | `max_params` (default `5`) | Max parameters per function/method (excludes receiver) |
| `Metrics/LineLength` | Convention (`C`) | No | `max_length` (default `120`) | Max line length in Unicode runes (exempts `//go:` directives) |

### Naming

| Cop | Severity | Autocorrect | Options | Description |
| --- | --- | --- | --- | --- |
| `Naming/Initialisms` | Convention (`C`) | No | — | Consistent Go initialism casing (`ID`, `URL`, `HTTP`, `JSON`, `API`, `SQL`, `UUID`, etc.) |
| `Naming/ExportedDoc` | Convention (`C`) | No | — | Exported declarations require Go doc comments starting with the identifier name |
| `Naming/PackageStutter` | Convention (`C`) | No | — | Exported package-level symbols must not stutter the package name (e.g. `foo.FooBar`) |

## Configuration (`.gorobocop.yml`)

Run `gorobocop --init` or create `.gorobocop.yml` in your repository root:

```yaml
exclude:
  - "**/*_gen.go"
  - "mocks/**"

cops:
  Lint/EmptyBranch:
    enabled: true
    allow_comments: true

  Style/AnyInterface:
    enabled: true

  Metrics/FunctionLength:
    enabled: true
    max_lines: 60

  Metrics/CyclomaticComplexity:
    enabled: true
    max_complexity: 15

  Metrics/ParameterCount:
    enabled: true
    max_params: 5

  Metrics/LineLength:
    enabled: true
    max_length: 120
```

GoRobocop automatically skips `.git/`, `vendor/`, `testdata/`, `node_modules/`, and generated Go files containing `// Code generated ... DO NOT EDIT.`.

## Inline Suppression

```go
// Suppress a single line with a trailing comment:
var legacy interface{} // gorobocop:disable Style/AnyInterface

// Suppress the line directly below (supports comma-separated lists and optional -- reason):
// gorobocop:disable Style/AnyInterface, Naming/ExportedDoc -- external wire format
var LegacyPayload interface{}

// Suppress a block range:
// gorobocop:disable Metrics/LineLength
const longFixture = "..."
// gorobocop:enable Metrics/LineLength

// Suppress all cops or an entire department:
// gorobocop:disable all
```

## GitHub Actions & SARIF Integration

```yaml
- name: Run GoRobocop
  run: go run github.com/SandboxPlayground/GoRobocop/cmd/gorobocop@latest --format sarif ./... > gorobocop.sarif

- name: Upload SARIF to GitHub Code Scanning
  uses: github/codeql-action/upload-sarif@v3
  if: always()
  with:
    sarif_file: gorobocop.sarif
```

## Development

```bash
make verify
```

`make verify` runs `gofmt` checks, `go vet ./...`, `go test -race -cover ./...`, `go build`, and self-lints GoRobocop on its own repository (must report **0 offenses**).

## License

MIT — see [LICENSE](LICENSE).
