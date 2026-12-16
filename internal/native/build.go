package native

import (
	"debug/buildinfo"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/im-anishraj/pluos/internal/lang"
	"github.com/im-anishraj/pluos/internal/rt"
)

// Build writes a self-contained host executable. Compile in an isolated,
// offline Go module with an embedded copy of the runtime.
func Build(program *lang.Program, output string) error {
	source, err := Source(program)
	if err != nil {
		return err
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("native builds require Go 1.24+ on PATH (https://go.dev/dl/); 'pluos run' works without Go")
	}
	dir, err := os.MkdirTemp("", "pluos-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err = os.Mkdir(filepath.Join(dir, "rt"), 0755); err != nil {
		return err
	}
	files, err := rt.Sources.ReadDir(".")
	if err != nil {
		return err
	}
	inputs := map[string][]byte{"main.go": source, "go.mod": []byte("module pluosapp\n\ngo 1.24.0\n")}
	for _, f := range files {
		b, e := rt.Sources.ReadFile(f.Name())
		if e != nil {
			return e
		}
		inputs[filepath.Join("rt", f.Name())] = b
	}
	for name, data := range inputs {
		if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(output), ".pluos-link-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	target, err := filepath.Abs(filepath.Join(tmp, "program"+extension()))
	if err != nil {
		return err
	}
	cmd := exec.Command(goTool, "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=", "-o", target, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOENV=off", "GOFLAGS=", "GOWORK=off", "GO111MODULE=on", "GOPROXY=off", "GOTOOLCHAIN=local", "CGO_ENABLED=0", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	if logs, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("native compilation: %w\n%s", err, strings.TrimSpace(string(logs)))
	}
	// Replace only existing PLUOS executables, and only after a successful link.
	if old, statErr := os.Lstat(output); statErr == nil && old.Mode().IsRegular() {
		if info, readErr := buildinfo.ReadFile(output); readErr == nil && info.Path == "pluosapp" {
			return os.Rename(target, output)
		}
	}
	if err = os.Link(target, output); err != nil {
		return fmt.Errorf("cannot create %s (choose a new output path): %w", output, err)
	}
	return nil
}
func extension() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}
func Output(name string) string {
	if !strings.HasSuffix(strings.ToLower(name), ".exe") {
		return name + extension()
	}
	return name
}
