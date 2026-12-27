package naming

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// ExportedDoc checks that exported declarations have a Go doc comment starting
// with the declared identifier's name.
type ExportedDoc struct{}

// NewExportedDoc creates a Naming/ExportedDoc cop.
func NewExportedDoc() *ExportedDoc { return &ExportedDoc{} }

// Name returns the fully qualified cop name.
func (c *ExportedDoc) Name() string { return "Naming/ExportedDoc" }

// Department returns the cop department name.
func (c *ExportedDoc) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *ExportedDoc) Description() string {
	return "Require Go doc comments starting with the identifier name on exported declarations"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *ExportedDoc) DefaultEnabled() bool { return true }

// Check inspects top-level exported declarations in ctx for missing or malformed doc comments.
func (c *ExportedDoc) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense
	testFile := strings.HasSuffix(ctx.Path, "_test.go")

	for _, decl := range ctx.File.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if off, ok := c.checkFuncDecl(ctx, d, testFile); ok {
				offenses = append(offenses, off)
			}
		case *ast.GenDecl:
			offenses = append(offenses, c.checkGenDecl(ctx, d)...)
		}
	}

	return offenses
}

func (c *ExportedDoc) checkFuncDecl(ctx *cop.Context, fn *ast.FuncDecl, testFile bool) (cop.Offense, bool) {
	if !fn.Name.IsExported() {
		return cop.Offense{}, false
	}
	if testFile && fn.Recv == nil && isGoTestFunc(fn.Name.Name) {
		return cop.Offense{}, false
	}
	kind := "func"
	if fn.Recv != nil {
		if !isExportedReceiver(fn.Recv) {
			return cop.Offense{}, false
		}
		kind = "method"
	}
	return c.validateDoc(ctx, fn.Doc, fn.Name, kind)
}

func (c *ExportedDoc) checkGenDecl(ctx *cop.Context, gen *ast.GenDecl) []cop.Offense {
	switch gen.Tok {
	case token.TYPE:
		return c.checkTypeDecl(ctx, gen)
	case token.CONST, token.VAR:
		return c.checkValueDecl(ctx, gen)
	default:
		return nil
	}
}

func (c *ExportedDoc) checkTypeDecl(ctx *cop.Context, gen *ast.GenDecl) []cop.Offense {
	var offenses []cop.Offense
	for _, spec := range gen.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok || !ts.Name.IsExported() {
			continue
		}
		doc := ts.Doc
		if doc == nil && !gen.Lparen.IsValid() {
			doc = gen.Doc
		}
		if off, flagged := c.validateDoc(ctx, doc, ts.Name, "type"); flagged {
			offenses = append(offenses, off)
		}
	}
	return offenses
}

func (c *ExportedDoc) checkValueDecl(ctx *cop.Context, gen *ast.GenDecl) []cop.Offense {
	// A parenthesized const/var block with a group doc comment documents its members.
	if gen.Lparen.IsValid() && firstDocLine(gen.Doc) != "" {
		return nil
	}

	kind := "var"
	if gen.Tok == token.CONST {
		kind = "const"
	}

	var offenses []cop.Offense
	for _, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		exported := firstExportedIdent(vs.Names)
		if exported == nil {
			continue
		}
		doc := vs.Doc
		if doc == nil && !gen.Lparen.IsValid() {
			doc = gen.Doc
		}
		if off, flagged := c.validateDoc(ctx, doc, exported, kind); flagged {
			offenses = append(offenses, off)
		}
	}
	return offenses
}

func (c *ExportedDoc) validateDoc(
	ctx *cop.Context,
	doc *ast.CommentGroup,
	ident *ast.Ident,
	kind string,
) (cop.Offense, bool) {
	line := firstDocLine(doc)
	if line == "" {
		msg := fmt.Sprintf("exported %s %s should have a doc comment", kind, ident.Name)
		return ctx.OffenseAtNode(ident, c, cop.SeverityConvention, msg), true
	}
	if !startsWithIdentName(line, ident.Name) {
		msg := fmt.Sprintf("doc comment for exported %s %s should start with %q", kind, ident.Name, ident.Name)
		return ctx.OffenseAtNode(ident, c, cop.SeverityConvention, msg), true
	}
	return cop.Offense{}, false
}

func firstDocLine(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	for _, comment := range group.List {
		if cop.IsDirectiveComment(comment.Text) || isToolDirective(comment.Text) {
			continue
		}
		cleaned := cleanCommentLine(comment.Text)
		if cleaned != "" {
			return cleaned
		}
	}
	return ""
}

func isToolDirective(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.HasPrefix(trimmed, "//go:") ||
		strings.HasPrefix(trimmed, "//+build") ||
		strings.HasPrefix(trimmed, "//nolint")
}

func cleanCommentLine(text string) string {
	if strings.HasPrefix(text, "//") {
		return strings.TrimSpace(strings.TrimPrefix(text, "//"))
	}
	if strings.HasPrefix(text, "/*") {
		inner := strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
		for _, line := range strings.Split(inner, "\n") {
			trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
			if trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func startsWithIdentName(line, name string) bool {
	if !strings.HasPrefix(line, name) {
		return false
	}
	if len(line) == len(name) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(line[len(name):])
	return !unicode.IsLetter(next) && !unicode.IsDigit(next) && next != '_'
}

func isExportedReceiver(recv *ast.FieldList) bool {
	if recv == nil || len(recv.List) == 0 {
		return false
	}
	expr := recv.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch t := expr.(type) {
	case *ast.Ident:
		return t.IsExported()
	case *ast.IndexExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.IsExported()
		}
	case *ast.IndexListExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.IsExported()
		}
	}
	return false
}

func isGoTestFunc(name string) bool {
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if name == prefix {
			return true
		}
		if strings.HasPrefix(name, prefix) {
			next, _ := utf8.DecodeRuneInString(name[len(prefix):])
			if !unicode.IsLower(next) {
				return true
			}
		}
	}
	return false
}

func firstExportedIdent(idents []*ast.Ident) *ast.Ident {
	for _, id := range idents {
		if id.IsExported() {
			return id
		}
	}
	return nil
}
