// Package changes loads and filters Go release highlights.
package changes

import (
	"encoding/json"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

// Link is a link that appears in a release note item.
type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Item is one notable change in a release.
type Item struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Links   []Link `json:"links,omitempty"`
}

// Section groups items of a release (language, tools, runtime, ...).
type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Items []Item `json:"items"`
}

// Patch is a minor revision (1.27.1, 1.27.2, ...).
type Patch struct {
	Version  string `json:"version"`
	Released string `json:"released"`
}

// Release is one Go version: either a minor release with its highlights or a
// patch release with a short summary of the fixes.
type Release struct {
	Kind     string    `json:"kind"`
	Version  string    `json:"version"`
	Released string    `json:"released"`
	URL      string    `json:"url"`
	Latest   string    `json:"latest,omitempty"`
	Current  bool      `json:"current,omitempty"`
	Summary  string    `json:"summary,omitempty"`
	Patches  []Patch   `json:"patches,omitempty"`
	Sections []Section `json:"sections,omitempty"`
}

// Load reads every *.json file in fsys (one file per Go minor version) and
// returns the releases in chronological order.
func Load(fsys fs.FS) ([]Release, error) {
	names, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return nil, err
	}
	releases := make([]Release, 0, len(names))
	for _, name := range names {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		var r Release
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, err
		}
		releases = append(releases, r)
	}
	Sort(releases)
	return releases, nil
}

// Sort orders releases chronologically by version.
func Sort(releases []Release) {
	sort.Slice(releases, func(i, j int) bool { return VersionLess(releases[i].Version, releases[j].Version) })
}

// VersionLess compares versions like "1.26" and "1.27.3" numerically.
func VersionLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, _ := strconv.Atoi(pa[i])
		nb, _ := strconv.Atoi(pb[i])
		if na != nb {
			return na < nb
		}
	}
	return len(pa) < len(pb)
}

// Filter returns releases whose items match q (case-insensitive substring of
// the item title, summary or link title). Empty sections and releases are
// dropped. With an empty q the input is returned unchanged.
func Filter(releases []Release, q string) []Release {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return releases
	}
	var out []Release
	for _, r := range releases {
		var sections []Section
		for _, s := range r.Sections {
			var items []Item
			for _, it := range s.Items {
				if itemMatches(it, q) {
					items = append(items, it)
				}
			}
			if len(items) > 0 {
				sections = append(sections, Section{ID: s.ID, Title: s.Title, Items: items})
			}
		}
		if len(sections) > 0 {
			r.Sections = sections
			out = append(out, r)
		}
	}
	return out
}

func itemMatches(it Item, q string) bool {
	if strings.Contains(strings.ToLower(it.Title), q) || strings.Contains(strings.ToLower(it.Summary), q) {
		return true
	}
	for _, l := range it.Links {
		if strings.Contains(strings.ToLower(l.Title), q) {
			return true
		}
	}
	return false
}
