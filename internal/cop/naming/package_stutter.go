package naming

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// PackageStutter detects exported package-level declarations whose names repeat
// the enclosing package name (e.g. foo.FooBar in package foo).
type PackageStutter struct{}

// NewPackageStutter creates a Naming/PackageStutter cop.
func NewPackageStutter() *PackageStutter { return &PackageStutter{} }

// Name returns the fully qualified cop name.
func (c *PackageStutter) Name() string { return "Naming/PackageStutter" }

// Department returns the cop department name.
func (c *PackageStutter) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *PackageStutter) Description() string {
	return "Avoid exported symbols whose names stutter the package name"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *PackageStutter) DefaultEnabled() bool { return true }

// Check inspects top-level exported declarations in ctx for package name stuttering.
func (c *PackageStutter) Check(ctx *cop.Context) []cop.Offense {
	pkgName := ctx.File.Name.Name
	if pkgName == "" || pkgName == "main" || strings.HasSuffix(pkgName, "_test") {
		return nil
	}

	testFile := strings.HasSuffix(ctx.Path, "_test.go")
	var offenses []cop.Offense

	reportIfStutter := func(ident *ast.Ident, kind string) {
		if ident == nil || !ident.IsExported() {
			return
		}
		if !stuttersPackage(pkgName, ident.Name) {
			return
		}
		msg := fmt.Sprintf(
			"exported %s %s.%s stutters package name %q",
			kind, pkgName, ident.Name, pkgName,
		)
		offenses = append(offenses, ctx.OffenseAtNode(ident, c, cop.SeverityConvention, msg))
	}

	for _, decl := range ctx.File.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil {
				continue
			}
			if testFile && isGoTestFunc(d.Name.Name) {
				continue
			}
			reportIfStutter(d.Name, "func")
		case *ast.GenDecl:
			c.checkGenDecl(d, reportIfStutter)
		}
	}

	return offenses
}

func (c *PackageStutter) checkGenDecl(gen *ast.GenDecl, report func(*ast.Ident, string)) {
	for _, spec := range gen.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			report(s.Name, "type")
		case *ast.ValueSpec:
			kind := "var"
			if gen.Tok == token.CONST {
				kind = "const"
			}
			for _, name := range s.Names {
				report(name, kind)
			}
		}
	}
}

func stuttersPackage(pkgName, identName string) bool {
	pkgRunes := []rune(strings.ToLower(pkgName))
	identRunes := []rune(identName)
	if len(identRunes) <= len(pkgRunes) {
		return false
	}

	for i, pr := range pkgRunes {
		if unicode.ToLower(identRunes[i]) != pr {
			return false
		}
	}

	// Only stutter when the next character starts a new word (e.g. FooBar or Foo_Bar),
	// not when the package name happens to be a word prefix (e.g. log.Login or cop.Copy).
	next := identRunes[len(pkgRunes)]
	return unicode.IsUpper(next) || next == '_'
}
