// Package cop defines the core interfaces, AST context, offenses, inline
// suppression directives, safe text-edit engine, and cop registry for GoRobocop.
package cop

import (
	"bytes"
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
)

// Severity classifies the importance of an offense.
type Severity string

// Supported offense severity levels.
const (
	SeverityConvention Severity = "convention"
	SeverityWarning    Severity = "warning"
	SeverityError      Severity = "error"
)

// Code returns the single-letter RuboCop-style severity indicator.
func (s Severity) Code() string {
	switch s {
	case SeverityError:
		return "E"
	case SeverityWarning:
		return "W"
	default:
		return "C"
	}
}

// SARIFLevel maps Severity to a SARIF 2.1.0 result level.
func (s Severity) SARIFLevel() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	default:
		return "note"
	}
}

// Cop inspects a single parsed Go source file and reports detected offenses.
type Cop interface {
	Name() string
	Department() string
	Description() string
	DefaultEnabled() bool
	Check(ctx *Context) []Offense
}

// Autocorrector is implemented by cops capable of emitting safe autocorrect edits.
type Autocorrector interface {
	Autocorrectable() bool
}

// Configurable is implemented by cops that accept per-cop options from configuration.
type Configurable interface {
	Configure(options map[string]any) error
}

// TextEdit represents a byte-offset replacement within a source file.
type TextEdit struct {
	Start       int
	End         int
	Replacement string
}

// Offense represents a single rule violation detected by a Cop.
type Offense struct {
	CopName   string     `json:"cop_name"`
	Severity  Severity   `json:"severity"`
	Message   string     `json:"message"`
	File      string     `json:"file"`
	Line      int        `json:"line"`
	Column    int        `json:"column"`
	EndLine   int        `json:"end_line"`
	EndColumn int        `json:"end_column"`
	Edits     []TextEdit `json:"-"`
}

// Autocorrectable reports whether the offense carries safe edits that can be applied automatically.
func (o Offense) Autocorrectable() bool {
	return len(o.Edits) > 0
}

// Context provides read-only AST, token, source, and import metadata for one Go file.
type Context struct {
	Path       string
	FileSet    *token.FileSet
	File       *ast.File
	Source     []byte
	Lines      []string
	Directives *Directives
	imports    map[string]string
}

// NewContext constructs an inspection Context for a parsed Go source file.
func NewContext(filePath string, fset *token.FileSet, file *ast.File, src []byte) *Context {
	lines := splitLines(src)
	return &Context{
		Path:       filePath,
		FileSet:    fset,
		File:       file,
		Source:     src,
		Lines:      lines,
		Directives: ParseDirectives(fset, file, lines),
		imports:    buildImportMap(file),
	}
}

// Position returns the unadjusted token position for pos.
func (ctx *Context) Position(pos token.Pos) token.Position {
	return ctx.FileSet.PositionFor(pos, false)
}

// Offset returns the byte offset of pos in Source, or -1 if out of range.
func (ctx *Context) Offset(pos token.Pos) int {
	if !pos.IsValid() {
		return -1
	}
	off := ctx.FileSet.PositionFor(pos, false).Offset
	if off < 0 || off > len(ctx.Source) {
		return -1
	}
	return off
}

// SourceSlice returns the raw source substring spanning [start, end).
func (ctx *Context) SourceSlice(start, end token.Pos) string {
	s := ctx.Offset(start)
	e := ctx.Offset(end)
	if s < 0 || e < s || e > len(ctx.Source) {
		return ""
	}
	return string(ctx.Source[s:e])
}

// LineText returns the 1-based source line without trailing newline characters.
func (ctx *Context) LineText(line int) string {
	if line < 1 || line > len(ctx.Lines) {
		return ""
	}
	return ctx.Lines[line-1]
}

// ImportPath resolves a local package identifier to its unquoted import path.
func (ctx *Context) ImportPath(localName string) string {
	return ctx.imports[localName]
}

// HasCommentBetween reports whether any comment lies strictly inside (start, end).
func (ctx *Context) HasCommentBetween(start, end token.Pos) bool {
	if !start.IsValid() || !end.IsValid() {
		return false
	}
	for _, group := range ctx.File.Comments {
		for _, comment := range group.List {
			if comment.Pos() > start && comment.End() < end {
				return true
			}
		}
	}
	return false
}

// NewOffense builds an Offense spanning the token range [start, end).
func (ctx *Context) NewOffense(start, end token.Pos, c Cop, sev Severity, msg string) Offense {
	startPos := ctx.Position(start)
	endPos := ctx.Position(end)
	if !end.IsValid() {
		endPos = startPos
	}
	return Offense{
		CopName:   c.Name(),
		Severity:  sev,
		Message:   msg,
		File:      ctx.Path,
		Line:      startPos.Line,
		Column:    startPos.Column,
		EndLine:   endPos.Line,
		EndColumn: endPos.Column,
	}
}

// OffenseAtNode builds an Offense spanning an AST node.
func (ctx *Context) OffenseAtNode(node ast.Node, c Cop, sev Severity, msg string) Offense {
	return ctx.NewOffense(node.Pos(), node.End(), c, sev, msg)
}

func splitLines(src []byte) []string {
	if len(src) == 0 {
		return nil
	}
	raw := bytes.Split(src, []byte("\n"))
	lines := make([]string, len(raw))
	for i, line := range raw {
		lines[i] = strings.TrimSuffix(string(line), "\r")
	}
	return lines
}

func buildImportMap(file *ast.File) map[string]string {
	imports := make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		var localName string
		if spec.Name != nil {
			if spec.Name.Name == "_" || spec.Name.Name == "." {
				continue
			}
			localName = spec.Name.Name
		} else {
			localName = path.Base(importPath)
		}
		imports[localName] = importPath
	}
	return imports
}
