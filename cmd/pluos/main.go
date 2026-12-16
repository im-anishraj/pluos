// Command pluos provides the Python-independent PLUOS development toolchain.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/im-anishraj/pluos/internal/lang"
	"github.com/im-anishraj/pluos/internal/native"
	"github.com/im-anishraj/pluos/internal/project"
	"github.com/im-anishraj/pluos/internal/rt"
)

const version = "0.2.0"
const usage = `PLUOS 0.2 · Native toolchain

  pluos new DIR [--lib] [--name NAME]
  pluos check [PATH] [--json] [--locked]
  pluos run [PATH] [--input FILE] [--steps N] [--locked]
  pluos build [PATH] [-o FILE] [--locked]
  pluos test [PATH] [--steps N] [--locked]
  pluos fmt FILE [--check]
  pluos schema PATH TYPE
  pluos validate PATH TYPE

Package commands run in the project directory or accept --project DIR.
  pluos add PATH_OR_HTTPS_URL [--sha256 DIGEST]
  pluos remove NAME
  pluos deps
  pluos lock
  pluos install [--offline]
  pluos pack [-o FILE.plupkg]

Run, check and test need only this CLI. Native builds require Go 1.24+.
`

type options struct {
	command, path string
	flags         map[string]string
	args          []string
	steps         int64
}

var accepted = map[string]string{
	"new": "lib name", "check": "json locked", "test": "steps locked", "run": "input steps locked", "build": "output locked",
	"schema": "locked", "validate": "locked", "fmt": "check", "add": "project sha256", "remove": "project", "deps": "project", "lock": "project", "install": "project offline", "pack": "project output",
}

func parse(args []string) (options, error) {
	o := options{command: args[0], path: ".", flags: map[string]string{}}
	allowed, ok := accepted[o.command]
	if !ok {
		return o, fmt.Errorf("unknown command %q; see pluos --help", o.command)
	}
	for i := 1; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			o.args = append(o.args, a)
			continue
		}
		if a == "-o" {
			a = "--output"
		}
		name := strings.TrimPrefix(a, "--")
		if name == "" || !strings.Contains(" "+allowed+" ", " "+name+" ") || o.flags[name] != "" {
			return o, fmt.Errorf("invalid or repeated option %s", a)
		}
		value := "true"
		switch name {
		case "output", "input", "name", "project", "steps", "sha256":
			i++
			if i >= len(args) || args[i] == "" {
				return o, fmt.Errorf("missing value for %s", a)
			}
			value = args[i]
		}
		o.flags[name] = value
	}
	if limit := o.flags["steps"]; limit != "" {
		n, e := strconv.ParseInt(limit, 10, 64)
		if e != nil || n <= 0 {
			return o, errors.New("expected positive --steps")
		}
		o.steps = n
	}
	lo, hi := 0, 1
	switch o.command {
	case "new", "fmt", "add", "remove":
		lo = 1
	case "schema", "validate":
		lo = 2
		hi = 2
	case "pack", "lock", "deps", "install":
		hi = 0
	}
	if len(o.args) < lo || len(o.args) > hi {
		return o, fmt.Errorf("wrong number of arguments for %s; see pluos --help", o.command)
	}
	if len(o.args) > 0 {
		o.path = o.args[0]
	}
	return o, nil
}

func execute(o options) error {
	f, file := o.flags, o.path
	dir := f["project"]
	if dir == "" {
		dir = "."
	}
	out := f["output"]
	switch o.command {
	case "new":
		if err := project.New(file, f["name"], f["lib"] != ""); err != nil {
			return err
		}
		fmt.Println("Created", file)
		return nil
	case "add":
		return project.Add(dir, file, f["sha256"])
	case "remove":
		return project.Remove(dir, file)
	case "lock":
		return project.Lock(dir)
	case "install":
		return project.Install(dir, f["offline"] != "")
	case "deps":
		return project.Deps(dir, os.Stdout)
	case "pack":
		if out == "" {
			out = "package.plupkg"
		}
		if err := project.Pack(dir, out); err != nil {
			return err
		}
		fmt.Println("Packed", out)
		return nil
	case "fmt":
		if filepath.Ext(file) != ".plu" {
			return errors.New("fmt expects a .plu file")
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		before := strings.TrimPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\ufeff")
		after, err := lang.Format(file, before)
		if err != nil {
			return err
		}
		if after == before {
			return nil
		}
		if f["check"] != "" {
			return fmt.Errorf("would format %s", file)
		}
		return os.WriteFile(file, []byte(after), 0644)
	}
	p, err := project.Load(file, f["locked"] != "")
	if err != nil {
		return err
	}
	switch o.command {
	case "check":
		if f["json"] == "" {
			fmt.Println("OK", file)
		}
	case "build":
		if out == "" {
			out = filepath.Join(p.Dir, "build", p.Name)
		}
		out = native.Output(out)
		if err = native.Build(p.Program, out); err != nil {
			return err
		}
		fmt.Println("Built", out)
	case "run":
		input := os.Stdin
		if f["input"] != "" {
			input, err = os.Open(f["input"])
			if err != nil {
				return err
			}
			defer input.Close()
		}
		return p.Program.Run(input, os.Stdout, o.steps)
	case "test":
		return p.Program.Test(os.Stdout, o.steps)
	case "schema", "validate":
		t := o.args[1]
		if !p.Program.Records.Data(t) {
			return fmt.Errorf("invalid data type %q", t)
		}
		if o.command == "schema" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(rt.Schema(t, p.Program.Records))
		}
		data, e := io.ReadAll(os.Stdin)
		if e != nil {
			return e
		}
		v, e := rt.Decode(string(data), t, p.Program.Records)
		if e != nil {
			return e
		}
		fmt.Println(rt.Encode(v))
	}
	return nil
}
func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		fmt.Print(usage)
		return
	}
	if args[0] == "--version" || args[0] == "version" {
		fmt.Println("PLUOS", version, "(native)")
		return
	}
	o, err := parse(args)
	if err == nil {
		err = execute(o)
	}
	if o.flags["json"] != "" {
		issues := []*rt.Diagnostic{}
		if err != nil {
			var d *rt.Diagnostic
			if !errors.As(err, &d) {
				d = &rt.Diagnostic{Pos: rt.Pos{File: filepath.Base(o.path), Line: 1, Column: 1}, Code: "E113", Message: err.Error()}
			}
			issues = append(issues, d)
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": err == nil, "diagnostics": issues})
	} else if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err != nil {
		os.Exit(1)
	}
}
