// Package project resolves explicit package graphs and local source imports.
// Frozen bundles contain only PLUOS text. They cannot request host file reads.
package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/im-anishraj/pluos/internal/lang"
	"github.com/im-anishraj/pluos/internal/rt"
)

const ManifestFile = "pluos.json"
const LockFile = "pluos.lock"
const MaxBundle = 16 << 20

type Dependency struct {
	Version string `json:"version"`
	Path    string `json:"path,omitempty"`
	URL     string `json:"url,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
}
type Manifest struct {
	Name         string                `json:"name"`
	Version      string                `json:"version"`
	Kind         string                `json:"kind"`
	Dependencies map[string]Dependency `json:"dependencies"`
}

func (m Manifest) entry() string {
	if m.Kind == "lib" {
		return "lib.plu"
	}
	return "main.plu"
}

type module struct {
	Version  string            `json:"version"`
	Requires map[string]string `json:"requires"`
	Files    map[string]string `json:"files"`
}
type archive struct {
	Format  int               `json:"format"`
	Root    string            `json:"root"`
	Modules map[string]module `json:"modules"`
}
type pin struct {
	Version  string            `json:"version"`
	SHA256   string            `json:"sha256"`
	Requires map[string]string `json:"requires"`
}
type lock struct {
	Format       int                   `json:"format"`
	Dependencies map[string]Dependency `json:"dependencies"`
	Packages     map[string]pin        `json:"packages"`
}
type Project struct {
	Name, Dir string
	Program   *lang.Program
	Sources   map[string]string
}

type graph struct {
	modules      map[string]module
	active       map[string]bool
	dirs         map[string]string
	declarations []*lang.Decl
	sources      map[string]string
}

func keys[T any](m map[string]T) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func serialize(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}
func unmarshal(b []byte, dest any) error {
	if !utf8.Valid(b) || !json.Valid(b) {
		return fmt.Errorf("expected one UTF-8 JSON object")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(dest)
}

var version = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
var validName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func valid(n, v string) error {
	if !validName.MatchString(n) || lang.Reserved(n) {
		return fmt.Errorf("invalid package name %q (use lowercase identifiers)", n)
	}
	if !version.MatchString(v) {
		return fmt.Errorf("expected exact major.minor.patch version for %s, found %q", n, v)
	}
	return nil
}
func manifest(dir string) (Manifest, error) {
	var m Manifest
	file := filepath.Join(dir, ManifestFile)
	b, err := os.ReadFile(file)
	if err != nil {
		return m, err
	}
	if err = unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s: %w", file, err)
	}
	if err = valid(m.Name, m.Version); err != nil {
		return m, err
	}
	if m.Kind != "app" && m.Kind != "lib" {
		return m, fmt.Errorf("%s: kind must be app or lib", file)
	}
	if m.Dependencies == nil {
		m.Dependencies = map[string]Dependency{}
	}
	for n, dep := range m.Dependencies {
		if err = valid(n, dep.Version); err != nil {
			return m, err
		}
		if (dep.URL != "") == (dep.Path != "") {
			return m, fmt.Errorf("%s: specify one path or URL", n)
		}
		if dep.URL != "" && (!strings.HasPrefix(dep.URL, "https://") || !validHash.MatchString(dep.SHA256)) {
			return m, fmt.Errorf("invalid HTTPS dependency %s", n)
		}
		if dep.Path != "" && (filepath.IsAbs(dep.Path) || filepath.VolumeName(dep.Path) != "" || strings.Contains(dep.Path, "\\")) {
			return m, fmt.Errorf("%s: use relative paths with forward slashes", n)
		}
	}
	return m, nil
}
func (g *graph) readSources(name, entry string, m *module, read func(string) (string, error)) error {
	seen := map[string]bool{}
	active := map[string]bool{}
	var visit func(string, rt.Pos) error
	visit = func(filename string, at rt.Pos) error {
		if !filepath.IsLocal(filename) || strings.ContainsAny(filename, "\\:\x00") || !strings.HasSuffix(filename, ".plu") {
			return fmt.Errorf("%s: E111 expected a relative .plu path inside the package", at.File)
		}
		if active[filename] {
			return fmt.Errorf("%s: E112 cyclic source import %s", at.File, filename)
		}
		if seen[filename] {
			return nil
		}
		if len(active) >= 256 {
			return fmt.Errorf("source imports too deep")
		}
		active[filename] = true
		source, err := read(filename)
		if err != nil {
			return fmt.Errorf("E113 %s: %w", filename, err)
		}
		source = strings.TrimPrefix(strings.ReplaceAll(source, "\r\n", "\n"), "\ufeff")
		m.Files[filename] = source
		label := filename
		if name != "" {
			label = name + "/" + filename
		}
		g.sources[label] = source
		ds, err := lang.Parse(label, source, name)
		if err != nil {
			return err
		}
		for _, d := range ds {
			if d.Kind == "use" {
				if dep, ok := strings.CutPrefix(d.Name, "pkg:"); ok {
					if m.Requires[dep] == "" {
						return fmt.Errorf("%s:%d: undeclared dependency %q", label, d.Line, dep)
					}
				} else {
					if d.Name == "" || path.IsAbs(d.Name) || strings.ContainsAny(d.Name, "\\:\x00") {
						return fmt.Errorf("%s: E111 invalid local import", label)
					}
					if err = visit(path.Join(path.Dir(filename), d.Name), d.Pos); err != nil {
						return err
					}
					continue
				}
			}
			if name != "" && d.Kind == "test" {
				continue
			}
			g.declarations = append(g.declarations, d)
		}
		delete(active, filename)
		seen[filename] = true
		return nil
	}
	return visit(entry, rt.Pos{File: entry})
}

func (g *graph) directory(dir, name, entry string, m Manifest) error {
	if len(g.active) > 128 {
		return fmt.Errorf("package graph too deep")
	}
	if g.active[m.Name] {
		return fmt.Errorf("package cycle at %s", m.Name)
	}
	if prev, ok := g.dirs[m.Name]; ok {
		if prev != dir {
			return fmt.Errorf("conflicting sources for package %s", m.Name)
		}
		return nil
	}
	if _, ok := g.modules[m.Name]; ok {
		return fmt.Errorf("conflicting package %s", m.Name)
	}
	g.active[m.Name] = true
	g.dirs[m.Name] = dir
	mod := module{m.Version, map[string]string{}, map[string]string{}}
	for _, n := range keys(m.Dependencies) {
		dep := m.Dependencies[n]
		mod.Requires[n] = dep.Version
		file := filepath.Join(dir, filepath.FromSlash(dep.Path))
		if dep.URL != "" {
			file = vendor(dir, dep.SHA256)
		}
		if strings.HasSuffix(file, ".plupkg") {
			data, err := bundleBytes(file)
			if err != nil {
				return fmt.Errorf("%s: %w (run pluos install to restore remote packages)", n, err)
			}
			if dep.SHA256 != "" && digest(data) != dep.SHA256 {
				return fmt.Errorf("checksum mismatch for %s", n)
			}
			a, err := unpack(data)
			if err != nil {
				return err
			}
			if a.Root != n || a.Modules[n].Version != dep.Version {
				return fmt.Errorf("expected %s@%s in bundle", n, dep.Version)
			}
			if err = g.frozen(n, a.Modules, map[string]bool{}); err != nil {
				return err
			}
		} else {
			abs, err := filepath.EvalSymlinks(file)
			if err != nil {
				return err
			}
			child, err := manifest(abs)
			if err != nil {
				return err
			}
			if child.Name != n || child.Version != dep.Version || child.Kind != "lib" {
				return fmt.Errorf("expected library %s@%s, found %s@%s", n, dep.Version, child.Name, child.Version)
			}
			if err = g.directory(abs, n, "lib.plu", child); err != nil {
				return err
			}
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	err = g.readSources(name, entry, &mod, func(file string) (string, error) {
		f, err := root.Open(filepath.FromSlash(file))
		if err != nil {
			return "", err
		}
		defer f.Close()
		b, err := io.ReadAll(f)
		return string(b), err
	})
	if err != nil {
		return err
	}
	g.modules[m.Name] = mod
	delete(g.active, m.Name)
	return nil
}
func (g *graph) frozen(n string, mods map[string]module, checked map[string]bool) error {
	if checked[n] {
		return nil
	}
	mod, ok := mods[n]
	if !ok {
		return fmt.Errorf("missing bundled dependency %s", n)
	}
	if err := valid(n, mod.Version); err != nil {
		return err
	}
	if g.active[n] || len(g.active) > 128 {
		return fmt.Errorf("package cycle or excessive depth at %s", n)
	}
	// A previously encountered module can appear in another archive. Check
	// its entire dependency closure too, even if the top-level text matches.
	g.active[n] = true
	for _, child := range keys(mod.Requires) {
		if mods[child].Version != mod.Requires[child] {
			return fmt.Errorf("missing or conflicting pin %s@%s", child, mod.Requires[child])
		}
		if err := g.frozen(child, mods, checked); err != nil {
			return err
		}
	}
	checked[n] = true
	if prior, seen := g.modules[n]; seen {
		delete(g.active, n)
		if !bytes.Equal(serialize(prior), serialize(mod)) {
			return fmt.Errorf("conflicting bundled dependency %s", n)
		}
		return nil
	}
	sources := mod.Files
	mod.Files = map[string]string{}
	if err := g.readSources(n, "lib.plu", &mod, func(file string) (string, error) {
		text, ok := sources[file]
		if !ok {
			return "", fmt.Errorf("missing bundled source %s", file)
		}
		return text, nil
	}); err != nil {
		return err
	}
	if len(sources) != len(mod.Files) {
		return fmt.Errorf("unexpected source in bundle %s", n)
	}
	g.modules[n] = mod
	delete(g.active, n)
	return nil
}
func resolve(dir, entry string, m Manifest) (*graph, []byte, error) {
	g := &graph{modules: map[string]module{}, active: map[string]bool{}, dirs: map[string]string{}, sources: map[string]string{}}
	if err := g.directory(dir, "", entry, m); err != nil {
		return g, nil, err
	}
	if m.Kind == "lib" {
		for _, d := range g.declarations {
			if d.Module == "" && d.Name == "main" && (d.Kind == "fn" || d.Kind == "record") {
				return g, nil, &rt.Diagnostic{Pos: d.Pos, Code: "E205", Message: "libraries cannot declare main"}
			}
		}
	}
	l := lock{1, m.Dependencies, map[string]pin{}}
	for name, mod := range g.modules {
		if name != m.Name {
			l.Packages[name] = pin{mod.Version, digest(serialize(mod)), mod.Requires}
		}
	}
	return g, serialize(l), nil
}
func location(input string) (string, string, Manifest, bool, error) {
	abs, err := filepath.Abs(input)
	if err != nil {
		return "", "", Manifest{}, false, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return "", "", Manifest{}, false, err
	}
	dir, entry := abs, ""
	info, err := os.Stat(abs)
	if err != nil {
		return "", "", Manifest{}, false, err
	}
	if !info.IsDir() {
		dir, entry = filepath.Dir(abs), filepath.Base(abs)
	}
	m, err := manifest(dir)
	hasManifest := err == nil
	if os.IsNotExist(err) {
		m = Manifest{Name: "main", Version: "0.0.0", Kind: "app", Dependencies: map[string]Dependency{}}
	} else if err != nil {
		return "", "", m, false, err
	}
	if entry == "" {
		entry = m.entry()
	}
	return dir, entry, m, hasManifest, nil
}
func verify(dir string, expected []byte, required bool) error {
	b, err := os.ReadFile(filepath.Join(dir, LockFile))
	if os.IsNotExist(err) && !required {
		return nil
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !bytes.Equal(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), expected) {
		return fmt.Errorf("missing or stale pluos.lock; review dependencies and run 'pluos lock'")
	}
	return nil
}
func Load(input string, locked bool) (Project, error) {
	dir, entry, m, has, err := location(input)
	if err != nil {
		return Project{}, err
	}
	g, frozen, err := resolve(dir, entry, m)
	p := Project{Name: m.Name, Dir: dir, Sources: g.sources}
	if !has {
		p.Name = strings.TrimSuffix(entry, ".plu")
	}
	if err != nil {
		return p, err
	}
	if has {
		if err = verify(dir, frozen, locked || len(m.Dependencies) > 0); err != nil {
			return p, err
		}
	} else if locked {
		return p, fmt.Errorf("--locked requires pluos.json")
	}
	p.Program, err = lang.Check(g.declarations)
	return p, err
}
