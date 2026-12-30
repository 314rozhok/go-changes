// Command gen builds data/releases.json from the official Go release notes.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const site = "https://go.dev"

type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Item struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Links   []Link `json:"links,omitempty"`
}

type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Items []Item `json:"items"`
}

type Patch struct {
	Version  string `json:"version"`
	Released string `json:"released"`
}

type Release struct {
	Version  string    `json:"version"`
	Released string    `json:"released"`
	URL      string    `json:"url"`
	Latest   string    `json:"latest"`
	Current  bool      `json:"current,omitempty"`
	Patches  []Patch   `json:"patches,omitempty"`
	Sections []Section `json:"sections"`
}

var (
	reTag   = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace = regexp.MustCompile(`\s+`)
	reH2    = regexp.MustCompile(`(?s)<h2 id="([^"]+)"[^>]*>(.*?)</h2>`)
	reH3    = regexp.MustCompile(`(?s)<h3 id="([^"]+)"[^>]*>(.*?)</h3>`)
	reP     = regexp.MustCompile(`(?s)<p>(.*?)</p>`)
	reLI    = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	reLink  = regexp.MustCompile(`(?s)<a[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
	reRel   = regexp.MustCompile(`go1\.(\d+)\.(\d+)\s*\(released\s+(\d{4}-\d{2}-\d{2})\)`)
	reMinor = regexp.MustCompile(`^1\.(\d+)$`)
)

func fetch(url string) (string, error) {
	cl := &http.Client{Timeout: 40 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "go-changes-gen/1.0")
	resp, err := cl.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func stripTags(s string) string {
	s = reTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(s, " "))
}

func shorten(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	k := -1
	for _, sep := range []string{". ", "! ", "? "} {
		if i := strings.LastIndex(cut, sep); i > k {
			k = i
		}
	}
	if k > 120 {
		return cut[:k+1]
	}
	if sp := strings.LastIndex(cut, " "); sp > 0 {
		return cut[:sp] + "…"
	}
	return cut + "…"
}

func linksOf(block string) []Link {
	var out []Link
	for _, m := range reLink.FindAllStringSubmatch(block, -1) {
		href, text := m[1], stripTags(m[2])
		if text == "" || strings.HasPrefix(href, "#") {
			continue
		}
		if strings.HasPrefix(href, "/") {
			href = site + href
		}
		if len(text) > 80 {
			text = text[:80]
		}
		out = append(out, Link{Title: text, URL: href})
		if len(out) == 3 {
			break
		}
	}
	return out
}

func summaryOf(block string) string {
	var parts []string
	for _, m := range reP.FindAllStringSubmatch(block, -1) {
		if t := stripTags(m[1]); t != "" {
			parts = append(parts, t)
		}
		if len(parts) == 2 {
			break
		}
	}
	sum := strings.Join(parts, " ")
	if len(sum) < 140 {
		for _, m := range reLI.FindAllStringSubmatch(block, -1) {
			if t := stripTags(m[1]); t != "" {
				sum += " " + t
			}
			if len(sum) >= 140 {
				break
			}
		}
	}
	return shorten(strings.TrimSpace(sum), 420)
}

// parseNotes extracts the significant sections and their highlights from a
// go.dev/doc/go1.NN page. Minor library changes and ports are kept short.
func parseNotes(page string) []Section {
	page = regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(page, "")
	if i := strings.Index(page, `<div class="Article Article--releaseNotes">`); i >= 0 {
		page = page[i:]
	}
	if i := strings.Index(page, `<div class="Site-footer`); i >= 0 {
		page = page[:i]
	}
	h2 := reH2.FindAllStringSubmatchIndex(page, -1)
	var sections []Section
	for i, h := range h2 {
		id := page[h[2]:h[3]]
		title := stripTags(page[h[4]:h[5]])
		start := h[1]
		end := len(page)
		if i+1 < len(h2) {
			end = h2[i+1][0]
		}
		content := page[start:end]
		if id == "introduction" {
			continue
		}
		s := Section{ID: id, Title: title}
		h3 := reH3.FindAllStringSubmatchIndex(content, -1)
		if len(h3) == 0 {
			s.Items = append(s.Items, Item{ID: id, Title: title, Summary: summaryOf(content), Links: linksOf(content)})
		} else {
			for j, hh := range h3 {
				fid := content[hh[2]:hh[3]]
				if fid == "minor_library_changes" {
					continue
				}
				ftitle := stripTags(content[hh[4]:hh[5]])
				fstart := hh[1]
				fend := len(content)
				if j+1 < len(h3) {
					fend = h3[j+1][0]
				}
				block := content[fstart:fend]
				s.Items = append(s.Items, Item{ID: fid, Title: ftitle, Summary: summaryOf(block), Links: linksOf(block)})
			}
			if len(s.Items) == 0 {
				continue
			}
		}
		if len(s.Items) > 0 {
			sections = append(sections, s)
		}
	}
	return sections
}

// parseReleases groups the release dates from go.dev/doc/devel/release by minor version.
func parseReleases(page string) map[string]struct {
	Released string
	Patches  []Patch
} {
	page = reTag.ReplaceAllString(regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(page, ""), " ")
	page = html.UnescapeString(page)
	out := map[string]struct {
		Released string
		Patches  []Patch
	}{}
	for _, m := range reRel.FindAllStringSubmatch(page, -1) {
		minor, _ := strconv.Atoi(m[1])
		patch, _ := strconv.Atoi(m[2])
		v := fmt.Sprintf("1.%d", minor)
		entry := out[v]
		if patch == 0 {
			entry.Released = m[3]
		} else {
			entry.Patches = append(entry.Patches, Patch{Version: fmt.Sprintf("1.%d.%d", minor, patch), Released: m[3]})
		}
		out[v] = entry
	}
	for v, e := range out {
		sort.Slice(e.Patches, func(i, j int) bool { return versionLess(e.Patches[i].Version, e.Patches[j].Version) })
		out[v] = e
	}
	return out
}

func versionLess(a, b string) bool {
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

func main() {
	from := flag.String("from", "1.26", "first Go version to include (1.NN)")
	outDir := flag.String("out", "data", "directory for the per-version files")
	flag.Parse()

	relPage, err := fetch(site + "/doc/devel/release")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dates := parseReleases(relPage)
	if len(dates) == 0 {
		fmt.Fprintln(os.Stderr, "no release dates found")
		os.Exit(1)
	}
	start, err := strconv.Atoi(strings.TrimPrefix(*from, "1."))
	if err != nil {
		fmt.Fprintln(os.Stderr, "bad -from:", *from)
		os.Exit(1)
	}
	minors := make([]int, 0, len(dates))
	for v := range dates {
		if m := reMinor.FindStringSubmatch(v); m != nil {
			n, _ := strconv.Atoi(m[1])
			minors = append(minors, n)
		}
	}
	sort.Ints(minors)
	latest := fmt.Sprintf("1.%d", minors[len(minors)-1])

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var written []string
	for _, n := range minors {
		if n < start {
			continue
		}
		v := fmt.Sprintf("1.%d", n)
		page, err := fetch(site + "/doc/go" + v)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		rel := Release{Version: v, URL: site + "/doc/go" + v, Sections: parseNotes(page)}
		if d, ok := dates[v]; ok {
			rel.Released = d.Released
			rel.Patches = d.Patches
			if len(d.Patches) > 0 {
				rel.Latest = d.Patches[len(d.Patches)-1].Version
			} else {
				rel.Latest = v + ".0"
			}
		}
		if v == latest {
			rel.Current = true
		}
		b, err := json.MarshalIndent(rel, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		file := filepath.Join(*outDir, "go"+v+".json")
		if err := os.WriteFile(file, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		written = append(written, file)
	}
	fmt.Printf("wrote %d files: %s\n", len(written), strings.Join(written, ", "))
}
