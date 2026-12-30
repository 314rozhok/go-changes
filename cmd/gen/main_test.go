package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const indexFixture = `<!doctype html><html><body>
<h2 id="go1.27.0">go1.27.0 (released 2026-08-19)</h2>
<p>Go 1.27.0 is a major release of Go.</p>
<p id="go1.27.1">
  go1.27.1
  (released 2026-09-01)
  includes
  security
  fixes to the <code>crypto/tls</code> package, as well as bug fixes to the compiler.
  See the <a href="https://github.com/golang/go/issues?q=milestone%3AGo1.27.1">Go 1.27.1 milestone</a> for details.
</p>
<h2 id="go1.26.0">go1.26.0 (released 2026-02-10)</h2>
<p>Go 1.26.0 is a major release of Go.</p>
</body></html>`

const notesFixture = `<div class="Article Article--releaseNotes">
<h2 id="introduction">Introduction to Go 1.27</h2>
<p>Intro.</p>
<h2 id="language">Changes to the language</h2>
<p>Go 1.27 now supports <a href="/issue/77273">generic methods</a>: a method declaration may declare its own type parameters.</p>
<h2 id="library">Standard library</h2>
<h3 id="uuid">New uuid package</h3>
<p>The new uuid package generates and parses UUIDs.</p>
<h3 id="minor_library_changes">Minor changes to the library</h3>
<p>Should be skipped.</p>
</div>
<div class="Site-footer"></div>`

func TestParseIndex(t *testing.T) {
	dates, patches := parseIndex(indexFixture)
	if dates["1.27"] != "2026-08-19" || dates["1.26"] != "2026-02-10" {
		t.Fatalf("dates = %v", dates)
	}
	p, ok := patches["1.27.1"]
	if !ok {
		t.Fatalf("patch 1.27.1 missing: %v", patches)
	}
	if p.Released != "2026-09-01" {
		t.Errorf("released = %q", p.Released)
	}
	if !strings.Contains(p.Summary, "security fixes to the crypto/tls package") {
		t.Errorf("summary = %q", p.Summary)
	}
	if strings.Contains(p.Summary, "milestone") || strings.HasPrefix(p.Summary, "includes") {
		t.Errorf("summary contains noise: %q", p.Summary)
	}
	if !strings.Contains(p.Milestone, "github.com/golang/go/issues") {
		t.Errorf("milestone = %q", p.Milestone)
	}
	if len(patches) != 1 {
		t.Errorf("patches = %v", patches)
	}
}

func TestParseNotes(t *testing.T) {
	sections := parseNotes(notesFixture)
	if len(sections) != 2 {
		t.Fatalf("sections = %+v", sections)
	}
	if sections[0].ID != "language" || sections[0].Items[0].Summary == "" {
		t.Errorf("language section = %+v", sections[0])
	}
	if len(sections[0].Items[0].Links) == 0 || !strings.Contains(sections[0].Items[0].Links[0].URL, "go.dev/issue/77273") {
		t.Errorf("links = %+v", sections[0].Items[0].Links)
	}
	lib := sections[1]
	if lib.ID != "library" || len(lib.Items) != 1 || lib.Items[0].ID != "uuid" {
		t.Errorf("library section = %+v", lib)
	}
}

func TestStripTagsAndShorten(t *testing.T) {
	if got := stripTags("<p>a <b>&amp;</b> b</p>"); got != "a & b" {
		t.Errorf("stripTags = %q", got)
	}
	long := strings.Repeat("word ", 100)
	if got := shorten(long, 80); len(got) > 82 {
		t.Errorf("shorten len = %d", len(got))
	}
	if got := shorten("short", 80); got != "short" {
		t.Errorf("shorten = %q", got)
	}
}

func TestVersionLessAndMinorOf(t *testing.T) {
	if !versionLess("1.26", "1.27") || versionLess("1.27", "1.26") {
		t.Error("minor comparison")
	}
	if !versionLess("1.27.1", "1.27.10") {
		t.Error("patch comparison")
	}
	if got := minorOf("1.27.5"); got != 27 {
		t.Errorf("minorOf = %d", got)
	}
}

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	rel := Release{Kind: "patch", Version: "1.27.5", Released: "2026-12-08", Summary: "fixes"}
	if err := writeFile(dir, rel); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "go1.27.5.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got Release
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != "1.27.5" || got.Kind != "patch" || got.Summary != "fixes" {
		t.Errorf("got %+v", got)
	}
}
