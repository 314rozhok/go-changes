package changes

import (
	"testing"
	"testing/fstest"
)

const rel126 = `{"version":"1.26","released":"2026-02-10","sections":[{"id":"library","title":"Standard library","items":[{"id":"hpke","title":"New crypto/hpke package","summary":"HPKE per RFC 9180."}]}]}`
const rel127 = `{"version":"1.27","released":"2026-08-19","current":true,"sections":[{"id":"language","title":"Changes to the language","items":[{"id":"generic-methods","title":"Generic methods","summary":"Methods may declare type parameters."}]}]}`

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"go1.26.json": {Data: []byte(rel126)},
		"go1.27.json": {Data: []byte(rel127)},
	}
}

func TestLoadOrdersChronologically(t *testing.T) {
	got, err := Load(testFS())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d releases, want 2", len(got))
	}
	if got[0].Version != "1.26" || got[1].Version != "1.27" {
		t.Fatalf("wrong order: %s, %s", got[0].Version, got[1].Version)
	}
}

func TestVersionLess(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.26", "1.27", true},
		{"1.27", "1.26", false},
		{"1.27", "1.27.3", true},
		{"1.27.3", "1.27.2", false},
		{"1.9", "1.10", true},
	}
	for _, c := range cases {
		if got := VersionLess(c.a, c.b); got != c.want {
			t.Errorf("VersionLess(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestFilter(t *testing.T) {
	all, err := Load(testFS())
	if err != nil {
		t.Fatal(err)
	}
	got := Filter(all, "generic")
	if len(got) != 1 || got[0].Version != "1.27" {
		t.Fatalf("Filter(generic): got %+v", got)
	}
	got = Filter(all, "hpke")
	if len(got) != 1 || got[0].Version != "1.26" || got[0].Sections[0].Items[0].ID != "hpke" {
		t.Fatalf("Filter(hpke): got %+v", got)
	}
	if got := Filter(all, "nothing-matches-this"); len(got) != 0 {
		t.Fatalf("expected no matches, got %+v", got)
	}
	if got := Filter(all, ""); len(got) != 2 {
		t.Fatalf("empty query must return input, got %d", len(got))
	}
}
