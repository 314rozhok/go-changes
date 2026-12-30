package main

import (
	"strings"
	"testing"

	"github.com/314rozhok/go-changes/internal/changes"
)

func TestWrap(t *testing.T) {
	got := wrap("one two three four five six", 11)
	want := []string{"one two", "three four", "five six"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("wrap = %q, want %q", got, want)
	}
}

func TestStepsOfPatch(t *testing.T) {
	r := changes.Release{Kind: "patch", Version: "1.27.5", Summary: "security fixes"}
	st := stepsOf(r)
	if len(st) != 1 || st[0].Summary != "security fixes" {
		t.Fatalf("stepsOf(patch) = %+v", st)
	}
}

func TestStepsOfRelease(t *testing.T) {
	r := changes.Release{Kind: "release", Version: "1.27", Sections: []changes.Section{
		{Title: "Tools", Items: []changes.Item{{ID: "vet", Title: "Vet", Summary: "s1"}, {ID: "trace", Title: "Trace", Summary: "s2"}}},
		{Title: "Runtime", Items: []changes.Item{{ID: "gc", Title: "GC", Summary: "s3"}}},
	}}
	if got := countItems(r); got != 3 {
		t.Fatalf("countItems = %d, want 3", got)
	}
	st := stepsOf(r)
	if len(st) != 3 || st[0].Section != "Tools" || st[2].Section != "Runtime" || st[1].Anchor != "trace" {
		t.Fatalf("stepsOf(release) = %+v", st)
	}
}

func TestDateRu(t *testing.T) {
	if got := dateRu("2026-08-19"); got != "19.08.2026" {
		t.Fatalf("dateRu = %q", got)
	}
}
