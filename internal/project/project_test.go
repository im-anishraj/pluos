package project

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func rejects(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("want %q, got %v", part, err)
	}
}
func put(t *testing.T, dir, name, text string) {
	t.Helper()
	must(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0644))
}
func get(t *testing.T, dir, name string) string {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(dir, name))
	must(t, e)
	return string(b)
}
func newPackage(t *testing.T, base, name string, lib bool) string {
	t.Helper()
	d := filepath.Join(base, name)
	must(t, New(d, name, lib))
	return d
}
func graphFixture(t *testing.T) (app, mid, leaf string) {
	t.Helper()
	root := t.TempDir()
	app = newPackage(t, root, "calc", false)
	mid = newPackage(t, root, "transform", true)
	leaf = newPackage(t, root, "maths", true)
	must(t, Add(mid, leaf, ""))
	put(t, mid, "lib.plu", "use \"pkg:maths\" fn double(n: Int) -> Int { return maths.double(n) * 2 }")
	must(t, Add(app, mid, ""))
	put(t, app, "main.plu", "use \"pkg:transform\" fn main() uses io { print(transform.double(2)) }")
	return
}
func expectEight(t *testing.T, dir string) {
	t.Helper()
	p, e := Load(dir, true)
	must(t, e)
	var out bytes.Buffer
	must(t, p.Program.Run(strings.NewReader(""), &out, 1000))
	if out.String() != "8\n" {
		t.Fatal(out.String())
	}
}
func TestLinkedWorkspace(t *testing.T) {
	root := t.TempDir()
	app := newPackage(t, root, "demo", false)
	lib := newPackage(t, root, "maths", true)
	alias := filepath.Join(t.TempDir(), "linked")
	if err := os.Symlink(root, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	must(t, Add(filepath.Join(alias, "demo"), filepath.Join(alias, "maths"), ""))
	m, err := manifest(app)
	must(t, err)
	if path := m.Dependencies["maths"].Path; path != "../maths" {
		t.Fatalf("non-portable package path: %s", path)
	}
	lock := get(t, app, LockFile)
	must(t, Add(app, lib, ""))
	if lock != get(t, app, LockFile) {
		t.Fatal("alias changed lockfile")
	}
}

func TestPinnedGraph(t *testing.T) {
	app, mid, leaf := graphFixture(t)
	expectEight(t, app)
	l := get(t, app, LockFile)
	must(t, Lock(app))
	if l != get(t, app, LockFile) || strings.Contains(l, filepath.Dir(app)) {
		t.Fatal("unstable lockfile")
	}
	var report bytes.Buffer
	must(t, Deps(app, &report))
	if !strings.Contains(report.String(), "maths@0.1.0  transitive") || !strings.Contains(report.String(), "transform@0.1.0  direct") {
		t.Fatal(report.String())
	}
	put(t, leaf, "lib.plu", get(t, leaf, "lib.plu")+"// changed\n")
	_, err := Load(app, false)
	rejects(t, err, "stale")
	must(t, Lock(app))
	expectEight(t, app)
	old := get(t, leaf, ManifestFile)
	put(t, leaf, ManifestFile, strings.Replace(old, "0.1.0", "0.2.0", 1))
	rejects(t, Lock(app), "expected library")
	must(t, Add(mid, leaf, ""))
	must(t, Lock(app))
	expectEight(t, app)
}
func TestPackageBoundaries(t *testing.T) {
	app, mid, leaf := graphFixture(t)
	before := get(t, leaf, ManifestFile)
	rejects(t, Add(leaf, mid, ""), "cycle")
	if before != get(t, leaf, ManifestFile) {
		t.Fatal("failed add changed manifest")
	}
	rejects(t, Remove(app, "transform"), "undeclared dependency")
	put(t, app, "main.plu", "fn main() { let value = maths.double(2) }")
	_, err := Load(app, true)
	rejects(t, err, "not imported")
	put(t, app, "main.plu", "use \"pkg:maths\" fn main() {}")
	_, err = Load(app, false)
	rejects(t, err, "undeclared dependency")
	put(t, app, "main.plu", "fn main() {}")
	must(t, Remove(app, "transform"))
	must(t, Install(app, true))
	var b bytes.Buffer
	must(t, Deps(app, &b))
	if b.Len() != 0 {
		t.Fatal("orphaned transitive package")
	}
}
func TestLibraryCannotExportMain(t *testing.T) {
	root := t.TempDir()
	lib := newPackage(t, root, "maths", true)
	put(t, lib, "lib.plu", "fn main() {}")
	rejects(t, Pack(lib, filepath.Join(root, "maths.plupkg")), "E205")
}

func TestPackageGuide(t *testing.T) {
	root := t.TempDir()
	app := newPackage(t, root, "calculator", false)
	lib := newPackage(t, root, "maths", true)
	must(t, Add(app, lib, ""))
	guide := strings.ReplaceAll(get(t, "../../docs", "packages.md"), "\r\n", "\n")
	_, tail, ok := strings.Cut(guide, "```pluos\n")
	if !ok {
		t.Fatal("missing package guide example")
	}
	source, _, _ := strings.Cut(tail, "```")
	put(t, app, "main.plu", source)
	check := func() {
		t.Helper()
		must(t, Install(app, true))
		p, err := Load(app, true)
		must(t, err)
		var out bytes.Buffer
		must(t, p.Program.Run(strings.NewReader(""), &out, 0))
		if out.String() != "42\n" {
			t.Fatal(out.String())
		}
		must(t, p.Program.Test(&out, 0))
	}
	check()
	bundle := filepath.Join(root, "maths-0.1.0.plupkg")
	must(t, Pack(lib, bundle))
	must(t, Add(app, bundle, ""))
	check()
}

func TestPackAndMove(t *testing.T) {
	_, mid, _ := graphFixture(t)
	dir := t.TempDir()
	app := newPackage(t, dir, "app", false)
	path := filepath.Join(dir, "dep.plupkg")
	must(t, Pack(mid, path))
	must(t, Pack(mid, path+".plupkg"))
	b := get(t, dir, "dep.plupkg")
	if b != get(t, dir, "dep.plupkg.plupkg") {
		t.Fatal("archive not reproducible")
	}
	rejects(t, Add(app, path, strings.Repeat("0", 64)), "checksum")
	must(t, Add(app, path, digest([]byte(b))))
	put(t, app, "main.plu", "use \"pkg:transform\" fn main() uses io { print(transform.double(2)) }")
	expectEight(t, app)
	put(t, dir, "dep.plupkg", b+" ")
	_, err := Load(app, false)
	rejects(t, err, "checksum")
}
func TestRemoteRestore(t *testing.T) {
	_, mid, _ := graphFixture(t)
	base := t.TempDir()
	app := newPackage(t, base, "app", false)
	must(t, Pack(mid, filepath.Join(base, "lib.plupkg")))
	data := get(t, base, "lib.plupkg")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, data) }))
	defer server.Close()
	old := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	defer func() { http.DefaultTransport = old }()
	sha := digest([]byte(data))
	must(t, Add(app, server.URL+"/v1.plupkg", sha))
	put(t, app, "main.plu", "use \"pkg:transform\" fn main() uses io { print(transform.double(2)) }")
	must(t, os.Remove(vendor(app, sha)))
	rejects(t, Install(app, true), "offline")
	must(t, Install(app, false))
	expectEight(t, app)
	server.Close()
	must(t, Install(app, true))
}
func TestSources(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct{ src, msg string }{
		{"use \"../no.plu\"", "E111"},
		{"use \"main.plu\"", "E112"},
		{"use \"test.plu\"", "E113"},
	} {
		put(t, dir, "main.plu", c.src)
		_, e := Load(dir, false)
		rejects(t, e, c.msg)
	}
	put(t, dir, "main.plu", "use \"lib.plu\" use \"lib.plu\" fn main() uses io { print(value()) }")
	put(t, dir, "lib.plu", "fn value() -> Int { return 8 }")
	_, e := Load(dir, false)
	must(t, e)
	_, e = Load(dir, true)
	rejects(t, e, "requires pluos.json")
}
func TestExample(t *testing.T) {
	p, err := Load("../../examples/packages", true)
	must(t, err)
	input := get(t, "../../examples/power", "readings.json")
	var out bytes.Buffer
	must(t, p.Program.Run(strings.NewReader(input), &out, 0))
	if out.String() != "180 W\n" {
		t.Fatalf("unexpected example output %q", out.String())
	}
}
