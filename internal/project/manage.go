package project

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/im-anishraj/pluos/internal/lang"
)

var validHash = regexp.MustCompile("^[0-9a-f]{64}$")

func vendor(dir, sha string) string { return filepath.Join(dir, "vendor", sha+".plupkg") }
func bounded(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxBundle+1))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxBundle {
		return nil, fmt.Errorf("package exceeds 16 MiB")
	}
	return b, nil
}
func bundleBytes(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return bounded(f)
}
func unpack(data []byte) (archive, error) {
	var a archive
	if err := unmarshal(data, &a); err != nil {
		return a, err
	}
	if a.Format != 1 || len(a.Modules) == 0 {
		return a, fmt.Errorf("unsupported PLUOS package")
	}
	if _, ok := a.Modules[a.Root]; !ok {
		return a, fmt.Errorf("missing package root")
	}
	return a, valid(a.Root, a.Modules[a.Root].Version)
}

func download(address string) ([]byte, error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("expected an HTTPS package URL without credentials, query or fragment")
	}
	client := http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 8 {
			return fmt.Errorf("invalid package redirect")
		}
		return nil
	}}
	resp, err := client.Get(address)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("package download: %s", resp.Status)
	}
	return bounded(resp.Body)
}

func write(file string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(file), ".pluos-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), file)
}
func create(file string, data []byte) error {
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		os.Remove(file)
		return err
	}
	return closeErr
}
func cache(dir, sha string, b []byte) error {
	if digest(b) != sha {
		return fmt.Errorf("remote package checksum mismatch")
	}
	file := vendor(dir, sha)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return err
	}
	return write(file, b)
}

func New(dir, name string, lib bool) error {
	if name == "" {
		name = regexp.MustCompile("[^a-z0-9_]+").ReplaceAllString(strings.ToLower(filepath.Base(filepath.Clean(dir))), "_")
	}
	if err := valid(name, "0.1.0"); err != nil {
		return err
	}
	m := Manifest{Name: name, Version: "0.1.0", Kind: "app", Dependencies: map[string]Dependency{}}
	text := `fn main() uses io {
    print("Hello, PLUOS!")
}

test "arithmetic" {
    assert(2 + 2 == 4)
}
`
	if lib {
		m.Kind = "lib"
		text = `fn double(value: Int) -> Int {
    return value * 2
}

test "double a number" {
    assert(double(4) == 8)
}
`
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	if err := create(filepath.Join(dir, m.entry()), []byte(text)); err != nil {
		return err
	}
	if err := create(filepath.Join(dir, ManifestFile), serialize(m)); err != nil {
		return err
	}
	return Lock(dir)
}

func root(dir string) (string, Manifest, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", Manifest{}, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return "", Manifest{}, err
	}
	m, err := manifest(abs)
	return abs, m, err
}
func Lock(dir string) error {
	dir, m, err := root(dir)
	if err != nil {
		return err
	}
	_, data, err := resolve(dir, m.entry(), m)
	if err != nil {
		return err
	}
	return write(filepath.Join(dir, LockFile), data)
}
func Deps(dir string, out io.Writer) error {
	dir, m, err := root(dir)
	if err != nil {
		return err
	}
	g, data, err := resolve(dir, m.entry(), m)
	if err != nil {
		return err
	}
	if err = verify(dir, data, len(m.Dependencies) > 0); err != nil {
		return err
	}
	for _, n := range keys(g.modules) {
		if n == m.Name {
			continue
		}
		mod := g.modules[n]
		mode := "transitive"
		if _, ok := m.Dependencies[n]; ok {
			mode = "direct"
		}
		fmt.Fprintf(out, "%s@%s  %s  sha256:%s\n", n, mod.Version, mode, digest(serialize(mod)))
	}
	return nil
}

func Pack(dir, file string) error {
	dir, m, err := root(dir)
	if err != nil {
		return err
	}
	if m.Kind != "lib" {
		return fmt.Errorf("only lib packages can be packed")
	}
	if filepath.Ext(file) != ".plupkg" {
		return fmt.Errorf("expected a .plupkg output")
	}
	g, data, err := resolve(dir, m.entry(), m)
	if err != nil {
		return err
	}
	if err = verify(dir, data, len(m.Dependencies) > 0); err != nil {
		return err
	}
	if _, err = lang.Check(g.declarations); err != nil {
		return err
	}
	payload := serialize(archive{1, m.Name, g.modules})
	if len(payload) > MaxBundle {
		return fmt.Errorf("package exceeds 16 MiB")
	}
	return create(file, payload)
}

func save(dir string, m Manifest) error {
	_, frozen, err := resolve(dir, m.entry(), m)
	if err != nil {
		return err
	}
	file := filepath.Join(dir, ManifestFile)
	old, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if err = write(file, serialize(m)); err != nil {
		return err
	}
	if err = write(filepath.Join(dir, LockFile), frozen); err != nil {
		if rollback := write(file, old); rollback != nil {
			return fmt.Errorf("%w (rollback failed: %v)", err, rollback)
		}
		return err
	}
	return nil
}

// Add pins exact versions. Re-adding a dependency explicitly selects a new release.
func Add(dir, source, expected string) error {
	dir, m, err := root(dir)
	if err != nil {
		return err
	}
	var dep Dependency
	var data []byte
	var n string
	if strings.HasPrefix(source, "https://") {
		dep.URL = source
		data, err = download(source)
	} else {
		abs, e := filepath.Abs(source)
		if e != nil {
			return e
		}
		// Match root's canonical directory even when the workspace itself is a symlink.
		abs, e = filepath.EvalSymlinks(abs)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(dir, abs)
		if e != nil {
			return e
		}
		dep.Path = filepath.ToSlash(rel)
		if strings.HasSuffix(abs, ".plupkg") {
			data, err = bundleBytes(abs)
		} else {
			child, e := manifest(abs)
			if e != nil {
				return e
			}
			if child.Kind != "lib" {
				return fmt.Errorf("expected a library package")
			}
			n, dep.Version = child.Name, child.Version
		}
	}
	if err != nil {
		return err
	}
	if n == "" {
		dep.SHA256 = digest(data)
		if expected != "" && dep.SHA256 != expected {
			return fmt.Errorf("package checksum mismatch")
		}
		a, e := unpack(data)
		if e != nil {
			return e
		}
		n, dep.Version = a.Root, a.Modules[a.Root].Version
		if dep.URL != "" {
			if err = cache(dir, dep.SHA256, data); err != nil {
				return err
			}
		}
	} else if expected != "" {
		return fmt.Errorf("--sha256 requires a package bundle")
	}
	if n == m.Name {
		return fmt.Errorf("cannot depend on package itself")
	}
	m.Dependencies[n] = dep
	return save(dir, m)
}
func Remove(dir, name string) error {
	dir, m, err := root(dir)
	if err != nil {
		return err
	}
	if _, ok := m.Dependencies[name]; !ok {
		return fmt.Errorf("no direct dependency %q", name)
	}
	delete(m.Dependencies, name)
	return save(dir, m)
}

// Install is the only operation besides an explicit HTTPS add that accesses the network.
func Install(dir string, offline bool) error {
	dir, m, err := root(dir)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var visit func(string, Manifest, int) error
	visit = func(base string, m Manifest, depth int) error {
		if depth > 128 {
			return fmt.Errorf("package graph too deep")
		}
		if seen[base] {
			return nil
		}
		seen[base] = true
		for _, n := range keys(m.Dependencies) {
			dep := m.Dependencies[n]
			if dep.URL != "" {
				data, e := bundleBytes(vendor(base, dep.SHA256))
				if e == nil && digest(data) == dep.SHA256 {
					continue
				}
				if offline {
					return fmt.Errorf("%s unavailable offline or checksum mismatch", n)
				}
				b, e := download(dep.URL)
				if e != nil {
					return e
				}
				if e = cache(base, dep.SHA256, b); e != nil {
					return e
				}
			} else if !strings.HasSuffix(dep.Path, ".plupkg") {
				d := filepath.Join(base, filepath.FromSlash(dep.Path))
				child, e := manifest(d)
				if e != nil {
					return e
				}
				if e = visit(d, child, depth+1); e != nil {
					return e
				}
			}
		}
		return nil
	}
	// Check the direct pins before making any requests.
	old, err := os.ReadFile(filepath.Join(dir, LockFile))
	if err != nil {
		return err
	}
	var pins lock
	if err = unmarshal(old, &pins); err != nil {
		return err
	}
	if pins.Format != 1 || !bytes.Equal(serialize(pins.Dependencies), serialize(m.Dependencies)) {
		return fmt.Errorf("stale pluos.lock")
	}
	if err = visit(dir, m, 0); err != nil {
		return err
	}
	_, err = Load(dir, true)
	return err
}
