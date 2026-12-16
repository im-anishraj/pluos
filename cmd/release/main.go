// Create and verify one host-specific release without Python, shell scripts or npm.
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func command(path string, clean bool, args ...string) string {
	cmd := exec.Command(path, args...)
	if clean {
		cmd.Env = []string{"PATH="}
	}
	out, e := cmd.CombinedOutput()
	if e != nil {
		log.Fatalf("%s %v: %v\n%s", path, args, e, out)
	}
	return strings.TrimSpace(string(out))
}
func main() {
	dir, err := os.MkdirTemp("", "pluos-release-")
	must(err)
	defer os.RemoveAll(dir)
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	cli := filepath.Join(dir, "pluos"+ext)
	command("go", false, "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=", "-o", cli, "./cmd/pluos")
	version := strings.Fields(command(cli, true, "--version"))[1]
	stem := fmt.Sprintf("pluos-%s-%s-%s", version, runtime.GOOS, runtime.GOARCH)
	archive := filepath.Join("dist", stem+".zip")
	must(os.MkdirAll("dist", 0755))
	demo := filepath.Join(dir, "power"+ext)
	lib := filepath.Join(dir, "powercalc-0.1.0.plupkg")
	command(cli, true, "install", "--offline", "--project", "examples/packages")
	command(cli, true, "check", "examples/packages", "--locked")
	command(cli, true, "test", "examples/packages", "--locked")
	command(cli, true, "test", "examples/ci")
	command(cli, true, "pack", "--project", "examples/libraries/powercalc", "-o", lib)
	command(cli, false, "build", "examples/packages", "--locked", "-o", demo)
	const readings = "examples/power/readings.json"
	if got := command(demo, true, "--input", readings); got != "180 W" {
		log.Fatalf("bad native result: %s", got)
	}
	fmt.Println("Verified native app on empty PATH:", stem)
	// Test a consumer using only the portable archive and the released CLI.
	app := filepath.Join(dir, "consumer")
	command(cli, true, "new", app)
	command(cli, true, "add", lib, "--project", app)
	source, e := os.ReadFile("examples/packages/main.plu")
	must(e)
	must(os.WriteFile(filepath.Join(app, "main.plu"), source, 0644))
	if got := command(cli, true, "run", app, "--locked", "--input", readings); got != "180 W" {
		log.Fatalf("bad package result: %s", got)
	}
	// A -trimpath build can leave runtime.GOROOT empty. Ask the toolchain
	// that compiled the CLI for its own license.
	goRoot := command("go", false, "env", "GOROOT")
	if !filepath.IsAbs(goRoot) {
		log.Fatal("go env GOROOT did not return an absolute directory")
	}
	license := filepath.Join(goRoot, "LICENSE")
	buf := &bytes.Buffer{}
	z := zip.NewWriter(buf)
	files := []struct{ src, name string }{
		{cli, "pluos" + ext}, {demo, "power" + ext}, {readings, "readings.json"},
		{lib, filepath.Base(lib)}, {"LICENSE", "LICENSE"}, {license, "GO-LICENSE.txt"},
		{"docs/START.md", "START.md"},
	}
	for _, file := range files {
		src := file.src
		h := &zip.FileHeader{Name: stem + "/" + file.name, Method: zip.Deflate}
		h.Modified = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
		h.SetMode(0644)
		if src == cli || src == demo {
			h.SetMode(0755)
		}
		data, e := os.ReadFile(src)
		must(e)
		w, e := z.CreateHeader(h)
		must(e)
		_, e = w.Write(data)
		must(e)
	}
	must(z.Close())
	must(os.WriteFile(archive, buf.Bytes(), 0644))
	// Exercise the actual ZIP, including permissions, filenames and CRCs.
	r, err := zip.OpenReader(archive)
	must(err)
	if len(r.File) != len(files) {
		log.Fatal("unexpected archive contents")
	}
	extracted := filepath.Join(dir, stem)
	must(os.Mkdir(extracted, 0755))
	for i, f := range r.File {
		if f.Name != stem+"/"+files[i].name {
			log.Fatalf("unexpected archive path %s", f.Name)
		}
		src, e := f.Open()
		must(e)
		dst, e := os.OpenFile(filepath.Join(extracted, files[i].name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, f.Mode().Perm())
		must(e)
		_, e = io.Copy(dst, src)
		must(e)
		must(dst.Close())
		must(src.Close())
	}
	must(r.Close())
	if got := command(filepath.Join(extracted, "power"+ext), true, "--input", filepath.Join(extracted, "readings.json")); got != "180 W" {
		log.Fatalf("bad extracted demo result: %s", got)
	}
	command(filepath.Join(extracted, "pluos"+ext), true, "--version")
	fmt.Println("Verified extracted release:", stem)
	data, err := os.ReadFile(lib)
	must(err)
	must(os.WriteFile(filepath.Join("dist", filepath.Base(lib)), data, 0644))
	fmt.Println("Built", archive)
}
