// Command changes is an interactive tour through the new features of every Go
// version (minor releases and patch releases) from Go 1.26 up to the current one.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/314rozhok/go-changes/data"
	"github.com/314rozhok/go-changes/internal/changes"
)

// step is one screen of the tour.
type step struct {
	Section string
	Title   string
	Summary string
	Links   []changes.Link
	Anchor  string
}

func stepsOf(r changes.Release) []step {
	if r.Kind == "patch" {
		return []step{{
			Section: "Патч-релиз",
			Title:   "Что исправлено в Go " + r.Version,
			Summary: r.Summary,
		}}
	}
	var out []step
	for _, s := range r.Sections {
		for _, it := range s.Items {
			out = append(out, step{
				Section: s.Title,
				Title:   it.Title,
				Summary: it.Summary,
				Links:   it.Links,
				Anchor:  it.ID,
			})
		}
	}
	return out
}

func countItems(r changes.Release) int {
	if r.Kind == "patch" {
		return 1
	}
	n := 0
	for _, s := range r.Sections {
		n += len(s.Items)
	}
	return n
}

// dateRu turns 2026-08-19 into 19.08.2026.
func dateRu(s string) string {
	p := strings.Split(s, "-")
	if len(p) != 3 {
		return s
	}
	return p[2] + "." + p[1] + "." + p[0]
}

func versionLabel(r changes.Release) string {
	label := "Go " + r.Version
	if r.Kind == "patch" {
		return label + " (патч)"
	}
	return label
}

// wrap breaks text into lines of at most width runes.
func wrap(text string, width int) []string {
	var lines []string
	for _, para := range strings.Split(text, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		cur := ""
		curLen := 0
		for _, w := range words {
			wl := utf8.RuneCountInString(w)
			if curLen > 0 && curLen+1+wl > width {
				lines = append(lines, cur)
				cur, curLen = w, wl
				continue
			}
			if curLen == 0 {
				cur, curLen = w, wl
			} else {
				cur += " " + w
				curLen += 1 + wl
			}
		}
		lines = append(lines, cur)
	}
	return lines
}

func printMenu(releases []changes.Release) {
	fmt.Println("Что нового в Go — выбери версию:")
	fmt.Println()
	for i, r := range releases {
		note := ""
		if r.Kind == "release" {
			note = fmt.Sprintf("· %d изменений", countItems(r))
			if r.Current {
				note += " · текущая ветка"
			}
			if r.Latest != "" && r.Latest != r.Version+".0" {
				note += " · патчи до " + r.Latest
			}
		} else {
			note = "· патч"
		}
		fmt.Printf("  %2d. %-18s %s  %s\n", i+1, versionLabel(r), dateRu(r.Released), note)
	}
	fmt.Println()
}

func printStep(r changes.Release, st []step, i int) {
	s := st[i]
	fmt.Println()
	fmt.Println(strings.Repeat("─", 64))
	extra := ""
	if r.Current && r.Kind == "release" {
		extra = " · текущая ветка"
	}
	fmt.Printf("%s · %s%s · шаг %d из %d\n", versionLabel(r), s.Section, extra, i+1, len(st))
	fmt.Println()
	fmt.Println(s.Title)
	fmt.Println()
	for _, line := range wrap(s.Summary, 76) {
		if line != "" {
			fmt.Println("  " + line)
		}
	}
	for _, l := range s.Links {
		fmt.Printf("\n  → %s\n    %s\n", l.Title, l.URL)
	}
	if s.Anchor != "" {
		fmt.Printf("\n  Подробнее: %s#%s\n", r.URL, s.Anchor)
	}
}

// readLine reads one line from the reader; ok=false means end of input.
func readLine(in *bufio.Reader) (string, bool) {
	line, err := in.ReadString('\n')
	line = strings.TrimRight(line, "\r\n")
	if err != nil && line == "" {
		return "", false
	}
	return line, true
}

func walk(r changes.Release, in *bufio.Reader) {
	st := stepsOf(r)
	if len(st) == 0 {
		fmt.Println("Нет данных по этой версии.")
		return
	}
	i := 0
	for {
		printStep(r, st, i)
		fmt.Print("\n[Enter] далее · [b] назад · [q] выход: ")
		line, ok := readLine(in)
		if !ok {
			fmt.Println()
			return
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "q":
			return
		case "b":
			if i > 0 {
				i--
			}
		default:
			if i < len(st)-1 {
				i++
			} else {
				fmt.Printf("\nЭто все изменения для %s.\n", versionLabel(r))
				return
			}
		}
	}
}

func dump(r changes.Release) {
	st := stepsOf(r)
	for i := range st {
		printStep(r, st, i)
	}
	fmt.Printf("\nЭто все изменения для %s (%d).\n", versionLabel(r), len(st))
}

func main() {
	version := flag.String("version", "", "print a version non-interactively (e.g. 1.27 or 1.27.5)")
	list := flag.Bool("list", false, "print the list of versions and exit")
	flag.Parse()

	all, err := changes.Load(data.FS)
	if err != nil {
		fmt.Fprintln(os.Stderr, "load release data:", err)
		os.Exit(1)
	}
	if len(all) == 0 {
		fmt.Fprintln(os.Stderr, "no release data")
		os.Exit(1)
	}

	if *list {
		printMenu(all)
		return
	}
	if *version != "" {
		v := strings.TrimPrefix(strings.TrimSpace(*version), "go")
		for _, r := range all {
			if r.Version == v {
				dump(r)
				return
			}
		}
		fmt.Fprintf(os.Stderr, "неизвестная версия %q\n", *version)
		os.Exit(1)
	}

	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Println()
		printMenu(all)
		fmt.Print("Номер версии (0 — выход): ")
		line, ok := readLine(in)
		if !ok {
			fmt.Println()
			return
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			continue
		}
		if n == 0 {
			return
		}
		if n < 1 || n > len(all) {
			continue
		}
		walk(all[n-1], in)
	}
}
