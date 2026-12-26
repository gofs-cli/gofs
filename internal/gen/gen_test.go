package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const oldModule = "example.com/old"

func template() fstest.MapFS {
	return fstest.MapFS{
		"go.mod":          {Data: []byte("module example.com/old\n\ngo 1.27.5\n")},
		"folder.go":       {Data: []byte("package folder\n")},
		".github/ci.yml":  {Data: []byte("name: CI\n")},
		"scripts/run.sh":  {Data: []byte("#!/bin/sh\n")},
		"cmd/main.go":     {Data: []byte("package main\n\nimport (\n\t\"example.com/old/a\"\n\t\"example.com/older/b\"\n\t\"net/http\"\n)\n")},
		"ui/index.gohtml": {Data: []byte("{{ define \"index\" }}hi{{ end }}\n")},
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	if err := Create(dir, template(), oldModule, "zeta.dev/app"); err != nil {
		t.Fatal(err)
	}

	if got := read(t, dir, "go.mod"); !strings.HasPrefix(got, "module zeta.dev/app\n") {
		t.Errorf("go.mod not renamed:\n%s", got)
	}
	// Only the template's own imports are renamed, and they are sorted again.
	want := "package main\n\nimport (\n\t\"example.com/older/b\"\n\t\"net/http\"\n\t\"zeta.dev/app/a\"\n)\n"
	if got := read(t, dir, "cmd/main.go"); got != want {
		t.Errorf("cmd/main.go: got\n%s\nwant\n%s", got, want)
	}
	if got, want := read(t, dir, "ui/index.gohtml"), string(template()["ui/index.gohtml"].Data); got != want {
		t.Errorf("index.gohtml changed: %q", got)
	}
	read(t, dir, ".github/ci.yml")
	if _, err := os.Stat(filepath.Join(dir, "folder.go")); !os.IsNotExist(err) {
		t.Error("folder.go was copied")
	}
	if info, err := os.Stat(filepath.Join(dir, "scripts/run.sh")); err != nil || info.Mode()&0o100 == 0 {
		t.Errorf("run.sh is not executable: %v %v", info, err)
	}
}

func TestCreateDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Create(dir, template(), oldModule, "example.com/new"); err == nil {
		t.Fatal("expected an error")
	}
	if got := read(t, dir, "go.mod"); got != "module mine\n" {
		t.Errorf("go.mod was changed: %q", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("files were written: %v", entries)
	}
}

func TestCreateInvalidModule(t *testing.T) {
	dir := t.TempDir()
	if err := Create(dir, template(), oldModule, "not a module"); err == nil {
		t.Fatal("expected an error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("files were written: %v", entries)
	}
}
