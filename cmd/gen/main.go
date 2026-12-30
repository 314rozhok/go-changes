// Command gen builds the per-version JSON files under data/ from the official
// Go release notes and release index on go.dev.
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

// site is a variable so tests can point it at a local test server.
var site = "https://go.dev"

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

type patchInfo struct {
	Version   string
	Released  string
	Summary   string
	Milestone string
}

var (
	reComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reTag     = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpace   = regexp.MustCompile(`\s+`)
	reH2      = regexp.MustCompile(`(?s)<h2 id="([^"]+)"[^>]*>(.*?)</h2>`)
	reH3      = regexp.MustCompile(`(?s)<h3 id="([^"]+)"[^>]*>(.*?)</h3>`)
	reP       = regexp.MustCompile(`(?s)<p>(.*?)</p>`)
	reLI      = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
	reLink    = regexp.MustCompile(`(?s)<a[^>]*href="([^"]+)"[^>]*>(.*?)</a>`)
	reMinor   = regexp.MustCompile(`^1\.\d+$`)
	reDate    = regexp.MustCompile(`\(released\s+(\d{4}-\d{2}-\d{2})\)`)
	rePatchP  = regexp.MustCompile(`(?s)<p id="(go1\.\d+\.\d+)">(.*?)</p>`)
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
// go.dev/doc/go1.NN page. The huge "Minor changes to the library" list is skipped.
func parseNotes(page string) []Section {
	page = reComment.ReplaceAllString(page, "")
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

// parseIndex extracts minor release dates and the patch releases with their
// fix summaries from go.dev/doc/devel/release.
func parseIndex(page string) (map[string]string, map[string]patchInfo) {
	page = reComment.ReplaceAllString(page, "")
	clean := stripTags(page)
	minorDate := map[string]string{}
	for _, m := range regexp.MustCompile(`go1\.(\d+)\.0 \(released (\d{4}-\d{2}-\d{2})\)`).FindAllStringSubmatch(clean, -1) {
		minorDate["1."+m[1]] = m[2]
	}
	patches := map[string]patchInfo{}
	for _, m := range rePatchP.FindAllStringSubmatch(page, -1) {
		id, block := m[1], m[2]
		dm := reDate.FindStringSubmatch(block)
		if dm == nil {
			continue
		}
		pi := patchInfo{Version: strings.TrimPrefix(id, "go"), Released: dm[1]}
		text := stripTags(block)
		// keep the part between the release date and "See the ..."
		if i := strings.Index(text, ") "); i >= 0 {
			text = text[i+2:]
		}
		if i := strings.Index(text, "See the"); i >= 0 {
			text = text[:i]
		}
		text = strings.TrimSpace(text)
		text = strings.TrimPrefix(text, "includes ")
		pi.Summary = shorten(text, 600)
		if lm := reLink.FindStringSubmatch(block); lm != nil && strings.Contains(lm[1], "github.com") {
			pi.Milestone = lm[1]
		}
		patches[pi.Version] = pi
	}
	return minorDate, patches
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

func minorOf(v string) int {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(parts[1])
	return n
}

func writeFile(dir string, r Release) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	name := filepath.Join(dir, "go"+r.Version+".json")
	return os.WriteFile(name, append(b, '\n'), 0o644)
}

func main() {
	from := flag.String("from", "1.26", "first Go minor version to include (1.NN)")
	outDir := flag.String("out", "data", "output directory (one JSON file per version)")
	flag.Parse()

	start := minorOf(*from)
	if start == 0 {
		fmt.Fprintln(os.Stderr, "bad -from:", *from)
		os.Exit(1)
	}
	page, err := fetch(site + "/doc/devel/release")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	minorDate, patches := parseIndex(page)
	if len(minorDate) == 0 {
		fmt.Fprintln(os.Stderr, "no release dates found")
		os.Exit(1)
	}

	var minors []int
	latestMinor := 0
	for v := range minorDate {
		n := minorOf(v)
		minors = append(minors, n)
		if n > latestMinor {
			latestMinor = n
		}
	}
	sort.Ints(minors)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// drop stale per-version files in the range we regenerate
	old, _ := filepath.Glob(filepath.Join(*outDir, "go1.*.json"))
	for _, f := range old {
		base := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "go"), ".json")
		if minorOf(base) >= start {
			_ = os.Remove(f)
		}
	}

	var written []string
	for _, n := range minors {
		if n < start {
			continue
		}
		v := fmt.Sprintf("1.%d", n)
		notesPage, err := fetch(site + "/doc/go" + v)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		rel := Release{
			Kind:     "release",
			Version:  v,
			Released: minorDate[v],
			URL:      site + "/doc/go" + v,
			Current:  n == latestMinor,
			Sections: parseNotes(notesPage),
		}
		// patches of this minor, in order
		var pv []string
		for k := range patches {
			if minorOf(k) == n {
				pv = append(pv, k)
			}
		}
		sort.Slice(pv, func(i, j int) bool { return versionLess(pv[i], pv[j]) })
		for _, p := range pv {
			rel.Patches = append(rel.Patches, Patch{Version: p, Released: patches[p].Released})
		}
		rel.Latest = v + ".0"
		if len(pv) > 0 {
			rel.Latest = pv[len(pv)-1]
		}
		if err := writeFile(*outDir, rel); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		written = append(written, "go"+v+".json")

		for _, p := range pv {
			pi := patches[p]
			pr := Release{
				Kind:     "patch",
				Version:  pi.Version,
				Released: pi.Released,
				URL:      site + "/doc/devel/release#go" + pi.Version,
				Summary:  pi.Summary,
			}
			if err := writeFile(*outDir, pr); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			written = append(written, "go"+pi.Version+".json")
		}
	}
	fmt.Printf("wrote %d files: %s\n", len(written), strings.Join(written, ", "))
}
