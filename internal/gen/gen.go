package gen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

func Download(module string) (dir, version string, err error) {
	cmd := exec.Command("go", "mod", "download", "-json", module+"@latest")
	cmd.Dir = os.TempDir() // ignore any go.mod or go.work in the current directory
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, runErr := cmd.Output()
	if errors.Is(runErr, exec.ErrNotFound) {
		return "", "", errors.New("the go command was not found, install it from https://go.dev/dl")
	}

	// On failure the go command still prints JSON, with the reason in Error.
	var mod struct{ Dir, Version, Error string }
	jsonErr := json.Unmarshal(out, &mod)
	switch {
	case mod.Error != "":
		return "", "", fmt.Errorf("downloading template: %s", mod.Error)
	case runErr != nil:
		return "", "", fmt.Errorf("downloading template: %w: %s", runErr, stderr.String())
	case jsonErr != nil:
		return "", "", fmt.Errorf("downloading template: %w", jsonErr)
	}
	return mod.Dir, mod.Version, nil
}

func Create(dir string, src fs.FS, oldModule, newModule string) error {
	goMod, err := renameModule(src, newModule)
	if err != nil {
		return err
	}

	var files []string
	err = fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// folder.go embedded the template in older versions of gofs.
		if d.IsDir() || name == "folder.go" {
			return nil
		}
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			return fmt.Errorf("%s already exists in %s", name, dir)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		files = append(files, name)
		return nil
	})
	if err != nil {
		return err
	}

	for _, name := range files {
		b, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		switch path.Ext(name) {
		case ".go":
			// Formatting sorts the imports, whose order depends on the module name.
			b, err = format.Source(renameImports(b, oldModule, newModule))
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		case ".sh":
			mode = 0o755 // modules do not keep the executable bit
		}
		if name == "go.mod" {
			b = goMod
		}

		dst := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, mode); err != nil {
			return err
		}
	}
	return nil
}

func renameImports(b []byte, oldModule, newModule string) []byte {
	return []byte(strings.NewReplacer(
		`"`+oldModule+`"`, `"`+newModule+`"`,
		`"`+oldModule+`/`, `"`+newModule+`/`,
	).Replace(string(b)))
}

func renameModule(src fs.FS, module string) ([]byte, error) {
	b, err := fs.ReadFile(src, "go.mod")
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "gofs")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	file := filepath.Join(tmp, "go.mod")
	if err := os.WriteFile(file, b, 0o644); err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "mod", "edit", "-module="+module, file)
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("setting module name: %s", bytes.TrimSpace(out))
	}
	return os.ReadFile(file)
}
