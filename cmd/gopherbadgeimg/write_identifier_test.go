package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteToGoFileRejectsInvalidIdentifiers(t *testing.T) {
	for _, name := range []string{"bad-name", "two words", "name\n", "name; var injected = 1 //", "name\x00"} {
		t.Run(name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "generated.go")
			const original = "keep existing contents"
			if err := os.WriteFile(filename, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			if err := WriteToGoFile(filename, name, []byte{0x42}); err == nil {
				t.Fatal("expected invalid identifier error")
			}
			contents, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if string(contents) != original {
				t.Fatal("invalid identifier overwrote existing file")
			}
		})
	}
}

func TestWriteToGoFileValidIdentifiers(t *testing.T) {
	for _, name := range []string{"profile", "128x128", "", "type", "_image", "画像"} {
		t.Run(name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "generated.go")
			if err := WriteToGoFile(filename, name, []byte{0x42}); err != nil {
				t.Fatal(err)
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), filename, nil, parser.AllErrors)
			if err != nil {
				t.Fatalf("generated invalid Go: %v", err)
			}
			if parsed.Scope.Lookup("r"+name) == nil {
				t.Fatalf("missing generated variable r%s", name)
			}
		})
	}
}
