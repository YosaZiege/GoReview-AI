package golang

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestStripSourceRemovesSingleLineBody(t *testing.T) {
	src := []byte("package example\nfunc Secret() string { return \"private-value\" }\n")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := StripSource(ParsedFile{Fset: fset, File: f, Source: src})
	if strings.Contains(got, "private-value") || !strings.Contains(got, "func Secret() string") {
		t.Fatalf("unexpected stripped source: %s", got)
	}
}
