package naming_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/naming"
)

func TestPackageStutter(t *testing.T) {
	tests := []struct {
		name      string
		filename  string
		src       string
		wantCount int
	}{
		{"type and func stutter", "foo.go", "package foo\ntype FooBar struct{}\nfunc FooRun() {}\n", 2},
		{"exact match is idiomatic", "config.go", "package config\ntype Config struct{}\n", 0},
		{"word prefix log.Login is NOT stutter", "log.go", "package log\nfunc Login() {}\n", 0},
		{"methods are NOT flagged", "foo.go", "package foo\ntype Client struct{}\nfunc (Client) FooBar() {}\n", 0},
		{
			"constructors NewFoo do NOT stutter",
			"foo.go",
			"package foo\ntype Foo struct{}\nfunc NewFoo() *Foo { return &Foo{} }\n",
			0,
		},
		{"main package skipped", "main.go", "package main\nfunc MainLoop() {}\n", 0},
		{"external test package skipped", "foo_test.go", "package foo_test\nfunc Foo_testHelper() {}\n", 0},
		{
			"inline disable suppresses offense",
			"foo.go",
			"package foo\ntype FooBar struct{} // gorobocop:disable Naming/PackageStutter\n",
			0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, naming.NewPackageStutter(), tc.filename, tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
