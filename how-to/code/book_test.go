// Package code keeps the book in ../ true: its excerpts are in the programs,
// its links lead somewhere, and each chapter's program runs.
package code

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func glob(t *testing.T, pattern string) []string {
	t.Helper()
	names, err := filepath.Glob(pattern)
	if err != nil || len(names) == 0 {
		t.Fatal("no ", pattern, err)
	}
	return names
}

// flat returns code without its indentation, which differs in an excerpt.
func flat(code string) string {
	lines := strings.Split(code, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return strings.Join(lines, "\n")
}

// TestExcerpts looks for each block of Go in the chapter's program. Those that
// are not from there begin with "```go aside".
func TestExcerpts(t *testing.T) {
	blocks := regexp.MustCompile("(?ms)^```go\n(.*?)^```$")
	n := 0
	for _, chapter := range glob(t, "../[0-9]*.md") {
		dir := "ch" + filepath.Base(chapter)[:2]
		var code strings.Builder
		if found, _ := filepath.Glob(filepath.Join(dir, "*.go")); found != nil {
			steps, _ := filepath.Glob(filepath.Join(dir, "step*", "*.go"))
			found = append(found, steps...)
			for _, name := range found {
				code.WriteString(flat(read(t, name)) + "\n")
			}
		}
		for _, b := range blocks.FindAllStringSubmatch(read(t, chapter), -1) {
			n++
			if !strings.Contains(code.String(), flat(b[1])) {
				t.Errorf("%s: this is not in %s:\n%s", chapter, dir, b[1])
			}
		}
	}
	if n < 30 {
		t.Error("only", n, "excerpts were found")
	}
}

// TestLinks checks that there is something behind each link and picture, and
// that each picture is used.
func TestLinks(t *testing.T) {
	links := regexp.MustCompile(`\]\(([^)#\s]+)[^)]*\)|src="([^"]+)"`)
	used := map[string]bool{}
	for _, page := range glob(t, "../*.md") {
		for _, m := range links.FindAllStringSubmatch(read(t, page), -1) {
			to := m[1] + m[2]
			if strings.Contains(to, "://") {
				continue
			}
			if _, err := os.Stat(filepath.Join("..", to)); err != nil {
				t.Errorf("%s: %v", page, err)
			}
			used[filepath.Base(to)] = true
		}
	}
	for _, name := range glob(t, "../assets/*") {
		if !used[filepath.Base(name)] && filepath.Base(name) != "go.mod" {
			t.Errorf("%s is not used", name)
		}
	}
}

// TestChapters runs each program. As this is no terminal, it shows one frame
// as text.
func TestChapters(t *testing.T) {
	if testing.Short() {
		t.Skip("it builds a lot")
	}
	for _, dir := range append(glob(t, "ch*"), glob(t, "ch*/step*")...) {
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			tmp := t.TempDir()
			bin := filepath.Join(tmp, "app")
			if runtime.GOOS == "windows" {
				bin += ".exe"
			}
			if out, err := exec.Command("go", "build", "-o", bin, "./"+filepath.ToSlash(dir)).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			cmd := exec.Command(bin)
			// Not the habits of whoever runs this.
			cmd.Env = append(os.Environ(), "HOME="+tmp, "XDG_CONFIG_HOME="+tmp, "AppData="+tmp)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if s := string(out); !strings.Contains(s, "My Habits") && !strings.Contains(s, "Today") && !strings.Contains(s, "New habit") {
				t.Errorf("it shows\n%s", s)
			}
		})
	}
}
