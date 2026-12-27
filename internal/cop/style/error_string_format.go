package style

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// ErrorStringFormat enforces Go error string conventions on errors.New and fmt.Errorf literals:
// lowercase initial letter (unless an acronym/initialism or CamelCase identifier) and no
// trailing punctuation.
type ErrorStringFormat struct{}

// NewErrorStringFormat creates a Style/ErrorStringFormat cop.
func NewErrorStringFormat() *ErrorStringFormat { return &ErrorStringFormat{} }

// Name returns the fully qualified cop name.
func (c *ErrorStringFormat) Name() string { return "Style/ErrorStringFormat" }

// Department returns the cop department name.
func (c *ErrorStringFormat) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *ErrorStringFormat) Description() string {
	return "Error strings should not be capitalized or end with punctuation"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *ErrorStringFormat) DefaultEnabled() bool { return true }

// Check inspects ctx for improperly formatted error string literals.
func (c *ErrorStringFormat) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isErrorConstructorCall(ctx, call) {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		msg, err := strconv.Unquote(lit.Value)
		if err != nil || msg == "" || strings.Contains(msg, "\n") {
			return true
		}

		badCap := hasDisallowedCapitalization(msg)
		badPunct := hasTrailingPunctuation(msg)
		if !badCap && !badPunct {
			return true
		}

		offenseMsg := buildErrorFormatMessage(badCap, badPunct)
		offenses = append(offenses, ctx.OffenseAtNode(lit, c, cop.SeverityConvention, offenseMsg))
		return true
	})

	return offenses
}

func isErrorConstructorCall(ctx *cop.Context, call *ast.CallExpr) bool {
	if len(call.Args) == 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	importPath := ctx.ImportPath(pkgIdent.Name)
	return (importPath == "errors" && sel.Sel.Name == "New" && len(call.Args) == 1) ||
		(importPath == "fmt" && sel.Sel.Name == "Errorf")
}

func hasDisallowedCapitalization(msg string) bool {
	first, _ := utf8.DecodeRuneInString(msg)
	if !unicode.IsUpper(first) {
		return false
	}
	word := leadingWord(msg)
	if word == "" {
		return false
	}
	return !isAllowedCapitalizedWord(word)
}

func leadingWord(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		break
	}
	return b.String()
}

func isAllowedCapitalizedWord(word string) bool {
	if word == "Go" || word == "Unix" || word == "Linux" || word == "Windows" || word == "POSIX" {
		return true
	}

	var upperCount int
	var hasLower bool
	var hasInternalUpper bool
	for i, r := range word {
		if unicode.IsUpper(r) {
			upperCount++
			if i > 0 {
				hasInternalUpper = true
			}
		} else if unicode.IsLower(r) {
			hasLower = true
		}
	}

	// Allow ALL-CAPS acronyms/initialisms (e.g. HTTP, URL, EOF, JSON, SQL, ID)
	// and CamelCase identifiers (e.g. GoRobocop, FileSet, TextEdit).
	if upperCount >= 2 && !hasLower {
		return true
	}
	return hasLower && hasInternalUpper
}

func hasTrailingPunctuation(msg string) bool {
	last, _ := utf8.DecodeLastRuneInString(msg)
	switch last {
	case '.', '!', '?', ':', ';':
		return true
	default:
		return false
	}
}

func buildErrorFormatMessage(badCap, badPunct bool) string {
	switch {
	case badCap && badPunct:
		return "error strings should not be capitalized or end with punctuation"
	case badCap:
		return "error strings should not be capitalized"
	default:
		return "error strings should not end with punctuation"
	}
}
