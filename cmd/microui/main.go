// Command microui builds and runs microui programs as apps:
//
//	microui run ios     ./examples/native/gallery
//	microui run android ./examples/native/gallery
//	microui run web     ./examples/native/gallery
//	microui run desktop ./examples/native/gallery
//	microui build android -o out ./examples/native/gallery
//
// The program is an ordinary main package that uses renderer.New. There is no
// project to maintain: each platform's own command-line tools package it.
//
//	web      needs only Go
//	ios      needs Xcode; targets the simulator
//	android  needs the Android SDK with an NDK, and a JDK
//	desktop  is a window on the system it runs on. macOS needs Xcode's command
//	         line tools, and Linux GTK 4; Windows needs only Go, and so does
//	         building for it elsewhere: GOOS=windows microui build desktop
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

// app is what is being built.
type app struct {
	Pkg  string // package pattern, as given to go build
	Name string // shown under the icon
	ID   string // bundle or application ID
	out  string // directory for the result
	work string // directory for intermediate files

	run    bool   // install and start it too
	addr   string // web: where to serve
	device string // ios, android: which device to use
	logs   bool   // stream the app's output
}

type platform struct {
	build func(*app) error
	run   func(*app) error
}

var platforms = map[string]platform{
	"web":     {buildWeb, runWeb},
	"ios":     {buildIOS, runIOS},
	"android": {buildAndroid, runAndroid},
	"desktop": {buildDesktop, runDesktop},
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: microui <build|run> <web|ios|android|desktop> [flags] [package]

flags:
  -o dir     output directory (default build/<platform>)
  -id id     application ID (default dev.microui.<package>)
  -name name application name (default the package's)
  -addr addr web: address to serve on (default localhost:8080)
  -device id ios: simulator name or UDID (default the booted one)
             android: adb serial (default the only device)
  -logs      ios, android: stream the app's output after starting it
`)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 3 || os.Args[1] != "build" && os.Args[1] != "run" {
		usage()
	}
	p, ok := platforms[os.Args[2]]
	if !ok {
		usage()
	}
	if err := start(p, os.Args[1] == "run", os.Args[2], os.Args[3:]); err != nil {
		fmt.Fprintln(os.Stderr, "microui:", err)
		os.Exit(1)
	}
}

func start(p platform, run bool, target string, args []string) error {
	a := &app{Pkg: ".", run: run}
	fs := flag.NewFlagSet("microui", flag.ExitOnError)
	fs.Usage = usage
	fs.StringVar(&a.out, "o", filepath.Join("build", target), "")
	fs.StringVar(&a.ID, "id", "", "")
	fs.StringVar(&a.Name, "name", "", "")
	fs.StringVar(&a.addr, "addr", "localhost:8080", "")
	fs.StringVar(&a.device, "device", "", "")
	fs.BoolVar(&a.logs, "logs", false, "")
	fs.Parse(args)
	if fs.NArg() > 0 {
		a.Pkg = fs.Arg(0)
	}

	if a.Name == "" {
		// The directory is known even when the package has no files for this OS.
		dir, err := output("go", "list", "-e", "-f", "{{.Dir}}", a.Pkg)
		if err != nil {
			return err
		}
		a.Name = filepath.Base(dir)
	}
	if a.ID == "" {
		a.ID = "dev.microui." + regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString("x"+strings.ToLower(a.Name), "")[1:]
	}
	if !regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`).MatchString(a.ID) {
		return fmt.Errorf("bad application ID %q: want something like com.example.app (set -id)", a.ID)
	}
	if err := os.MkdirAll(a.out, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "microui-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	a.work = work

	if err := p.build(a); err != nil {
		return err
	}
	if run {
		return p.run(a)
	}
	return nil
}

// ---- helpers ------------------------------------------------------------------

// execute runs a command, showing its output.
func execute(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return nil
}

// quietly runs a command, showing its output only if it fails.
func quietly(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		os.Stderr.Write(out)
		return fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return nil
}

// output runs a command and returns what it printed.
func output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			os.Stderr.Write(ee.Stderr)
		}
		return "", fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// writeTemplate expands text with a, escaped for XML, into path.
func writeTemplate(path, text string, a *app) error {
	t := template.Must(template.New("").Funcs(template.FuncMap{
		"xml": func(s string) string { return template.HTMLEscapeString(s) },
	}).Parse(text))
	var b bytes.Buffer
	if err := t.Execute(&b, a); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func copyFile(dst, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
