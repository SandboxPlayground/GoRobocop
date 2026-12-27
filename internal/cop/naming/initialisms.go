package naming

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// Initialisms enforces Go initialism casing (e.g. ID, URL, HTTP, JSON, API, SQL, UUID)
// in declared identifiers.
type Initialisms struct{}

// NewInitialisms creates a Naming/Initialisms cop.
func NewInitialisms() *Initialisms { return &Initialisms{} }

// Name returns the fully qualified cop name.
func (c *Initialisms) Name() string { return "Naming/Initialisms" }

// Department returns the cop department name.
func (c *Initialisms) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *Initialisms) Description() string {
	return "Use consistent Go initialism casing (ID, URL, HTTP, JSON, API, SQL, UUID, etc.)"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *Initialisms) DefaultEnabled() bool { return true }

// Check inspects declared identifiers in ctx for improperly cased Go initialisms.
func (c *Initialisms) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense
	for _, ident := range collectDeclaredIdents(ctx.File) {
		if ident == nil || ident.Name == "_" || ident.Name == "init" || ident.Name == "main" {
			continue
		}
		if suggested, ok := fixInitialisms(ident.Name); ok {
			msg := fmt.Sprintf("identifier %q should be %q", ident.Name, suggested)
			offenses = append(offenses, ctx.OffenseAtNode(ident, c, cop.SeverityConvention, msg))
		}
	}
	return offenses
}

func collectDeclaredIdents(file *ast.File) []*ast.Ident {
	var idents []*ast.Ident
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			idents = append(idents, node.Name)
		case *ast.TypeSpec:
			idents = append(idents, node.Name)
		case *ast.ValueSpec:
			idents = append(idents, node.Names...)
		case *ast.FieldList:
			for _, field := range node.List {
				idents = append(idents, field.Names...)
			}
		case *ast.AssignStmt:
			if node.Tok == token.DEFINE {
				for _, lhs := range node.Lhs {
					if ident, ok := lhs.(*ast.Ident); ok {
						idents = append(idents, ident)
					}
				}
			}
		}
		return true
	})
	return idents
}

func fixInitialisms(name string) (string, bool) {
	segments := strings.Split(name, "_")
	changed := false
	for i, seg := range segments {
		if seg == "" {
			continue
		}
		words := splitCamelWords(seg)
		for wIdx, word := range words {
			upper := strings.ToUpper(word)
			if !isInitialism(upper) {
				continue
			}
			// Leading all-lowercase initialisms are idiomatic for unexported identifiers (e.g. httpClient, id).
			if wIdx == 0 && word == strings.ToLower(word) {
				continue
			}
			if word != upper {
				words[wIdx] = upper
				changed = true
			}
		}
		segments[i] = strings.Join(words, "")
	}
	if !changed {
		return "", false
	}
	return strings.Join(segments, "_"), true
}

func splitCamelWords(segment string) []string {
	runes := []rune(segment)
	if len(runes) == 0 {
		return nil
	}

	var words []string
	start := 0
	for i := 1; i < len(runes); i++ {
		curr := runes[i]
		prev := runes[i-1]
		if !unicode.IsUpper(curr) {
			continue
		}
		isWordBoundary := !unicode.IsUpper(prev) ||
			(i+1 < len(runes) && unicode.IsLower(runes[i+1]))
		if isWordBoundary {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}
	words = append(words, string(runes[start:]))
	return words
}

func isInitialism(upper string) bool {
	switch upper {
	case "ACL", "API", "ASCII", "CPU", "CSS", "DNS", "EOF", "GID", "GUID",
		"HTML", "HTTP", "HTTPS", "ID", "IP", "JSON", "LHS", "QPS", "RAM",
		"RHS", "RPC", "SLA", "SMTP", "SQL", "SSH", "TCP", "TLS", "TTL",
		"UDP", "UI", "UID", "URI", "URL", "UTF8", "UUID", "VM", "XML",
		"XMPP", "XSRF", "XSS":
		return true
	default:
		return false
	}
}
