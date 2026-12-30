package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/314rozhok/go-changes/internal/changes"
)

func sampleRelease() changes.Release {
	return changes.Release{
		Kind: "release", Version: "1.27", Released: "2026-08-19", URL: "https://go.dev/doc/go1.27",
		Latest: "1.27.5", Current: true,
		Sections: []changes.Section{
			{ID: "tools", Title: "Tools", Items: []changes.Item{
				{ID: "go-command", Title: "Go command", Summary: "No bzr support."},
				{ID: "vet", Title: "Vet", Summary: "printf checker improvements."},
			}},
			{ID: "library", Title: "Standard library", Items: []changes.Item{
				{ID: "uuid", Title: "New uuid package", Summary: "The new uuid package generates and parses UUIDs."},
			}},
		},
	}
}

func TestWrap(t *testing.T) {
	got := wrap("one two three four five six", 11)
	want := []string{"one two", "three four", "five six"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("wrap = %q, want %q", got, want)
	}
}

func TestStepsOfRelease(t *testing.T) {
	r := sampleRelease()
	if got := countItems(r); got != 3 {
		t.Fatalf("countItems = %d, want 3", got)
	}
	st := stepsOf(r)
	if len(st) != 3 || st[0].Section != "Tools" || st[2].Section != "Standard library" || st[2].Anchor != "uuid" {
		t.Fatalf("stepsOf = %+v", st)
	}
}

func TestStepsOfPatch(t *testing.T) {
	r := changes.Release{Kind: "patch", Version: "1.27.5", Summary: "security fixes"}
	st := stepsOf(r)
	if len(st) != 1 || st[0].Summary != "security fixes" || countItems(r) != 1 {
		t.Fatalf("stepsOf(patch) = %+v", st)
	}
}

func TestDateRu(t *testing.T) {
	if got := dateRu("2026-08-19"); got != "19.08.2026" {
		t.Errorf("dateRu = %q", got)
	}
	if got := dateRu("bad"); got != "bad" {
		t.Errorf("dateRu(bad) = %q", got)
	}
}

func TestProgress(t *testing.T) {
	if got := progress(2, 4, 4); got != "▓▓░░" {
		t.Errorf("progress(2,4,4) = %q", got)
	}
	if got := progress(1, 1, 4); got != "▓▓▓▓" {
		t.Errorf("progress(1,1,4) = %q", got)
	}
	if got := progress(0, 0, 4); got != "" {
		t.Errorf("progress(0,0,4) = %q", got)
	}
}

func TestRenderStep(t *testing.T) {
	r := sampleRelease()
	st := stepsOf(r)
	var buf bytes.Buffer
	renderStep(&buf, false, r, st, 2, 76)
	out := buf.String()
	for _, want := range []string{"Go 1.27", "Standard library", "3/3", "New uuid package"} {
		if !strings.Contains(out, want) {
			t.Errorf("renderStep output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Error("color disabled but ANSI sequences found")
	}
}

func TestPrintMenu(t *testing.T) {
	var buf bytes.Buffer
	printMenu(&buf, false, []changes.Release{sampleRelease()})
	out := buf.String()
	for _, want := range []string{"1. Go 1.27", "текущая ветка", "3 изменений", "19.08.2026"} {
		if !strings.Contains(out, want) {
			t.Errorf("menu missing %q:\n%s", want, out)
		}
	}
}

func TestDemoCode(t *testing.T) {
	if code, ok := demoCode("1.27", "uuid"); !ok || !strings.Contains(code, "uuid.New()") {
		t.Errorf("demoCode(1.27, uuid) = %q, %v", code, ok)
	}
	if _, ok := demoCode("1.27", "no-such-demo"); ok {
		t.Error("unexpected demo for unknown anchor")
	}
	if _, ok := demoCode("1.27", ""); ok {
		t.Error("patch releases have no anchors")
	}
}

func TestRunDemo(t *testing.T) {
	if findGo() == "" {
		t.Skip("go toolchain not found")
	}
	out, err := runDemo("1.27", "uuid")
	if err != nil {
		t.Fatalf("runDemo: %v\n%s", err, out)
	}
	if strings.Count(strings.TrimSpace(out), "\n") < 1 {
		t.Errorf("unexpected demo output: %q", out)
	}
}

func TestWalkNavigation(t *testing.T) {
	r := sampleRelease()
	var out bytes.Buffer
	in := bufio.NewReader(strings.NewReader("\n\n\nq\n"))
	walk(r, in, &out, false, false)
	s := out.String()
	if !strings.Contains(s, "3/3") {
		t.Errorf("walk did not reach last step:\n%s", s)
	}
}

func TestReadLineEOF(t *testing.T) {
	if _, ok := readLine(bufio.NewReader(strings.NewReader(""))); ok {
		t.Error("expected EOF")
	}
}

func TestDemoFileExists(t *testing.T) {
	for _, p := range []string{"go1.26/language/main.go", "go1.27/language/main.go", "go1.27/uuid/main.go", "go1.27/jsonv2/main.go"} {
		if _, err := os.Stat(filepath.Join("..", "..", "demos", p)); err != nil {
			t.Errorf("missing demo %s: %v", p, err)
		}
	}
}
