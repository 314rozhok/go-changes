// Command changes is an interactive, visual tour through the new features of
// every Go version (minor releases and patch releases) from Go 1.26 up to the
// current one.
package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/314rozhok/go-changes/data"
	"github.com/314rozhok/go-changes/demos"
	"github.com/314rozhok/go-changes/internal/changes"
)

const (
	ansiReset   = "[0m"
	ansiBold    = "[1m"
	ansiDim     = "[2m"
	ansiCyan    = "[36m"
	ansiGreen   = "[32m"
	ansiYellow  = "[33m"
	ansiMagenta = "[35m"
)

// style wraps s into an ANSI sequence when colors are enabled.
func style(on bool, code, s string) string {
	if !on {
		return s
	}
	return code + s + ansiReset
}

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

// progress renders a bar for step i (1-based) out of n.
func progress(i, n, width int) string {
	if n <= 0 {
		return ""
	}
	filled := i * width / n
	if filled > width {
		filled = width
	}
	return strings.Repeat("▓", filled) + strings.Repeat("░", width-filled)
}

// demoCode returns the demo program for a release item, if one exists.
func demoCode(version, anchor string) (string, bool) {
	if anchor == "" {
		return "", false
	}
	b, err := demos.FS.ReadFile("go" + version + "/" + anchor + "/main.go")
	if err != nil {
		return "", false
	}
	return string(b), true
}

// findGo locates the go toolchain.
func findGo() string {
	if p, err := exec.LookPath("go"); err == nil {
		return p
	}
	for _, p := range []string{"/home/node/.local/go/bin/go", "/usr/local/go/bin/go"} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// runDemo executes the demo program for a release item and returns its output.
func runDemo(version, anchor string) (string, error) {
	code, ok := demoCode(version, anchor)
	if !ok {
		return "", errors.New("для этого изменения демо нет")
	}
	goBin := findGo()
	if goBin == "" {
		return "", errors.New("не найден go в PATH (установи Go 1.27+)")
	}
	dir, err := os.MkdirTemp("", "go-changes-demo-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.27\n"), 0o644); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, goBin, "run", ".")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return strings.TrimSpace(out.String()), fmt.Errorf("запуск демо: %w", err)
	}
	return strings.TrimSpace(out.String()), nil
}

func printMenu(w io.Writer, color bool, releases []changes.Release) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, style(color, ansiBold, "Что нового в Go — выбери версию:"))
	fmt.Fprintln(w)
	for i, r := range releases {
		note := ""
		if r.Kind == "release" {
			note = fmt.Sprintf("· %d изменений", countItems(r))
			if r.Current {
				note += " · " + style(color, ansiGreen, "текущая ветка")
			}
			if r.Latest != "" && r.Latest != r.Version+".0" {
				note += " · патчи до " + r.Latest
			}
		} else {
			note = "· патч"
		}
		label := versionLabel(r)
		if r.Kind == "release" {
			label = style(color, ansiBold, label)
		}
		fmt.Fprintf(w, "  %2d. %-18s %s  %s\n", i+1, label, dateRu(r.Released), note)
	}
	fmt.Fprintln(w)
}

func renderStep(w io.Writer, color bool, r changes.Release, st []step, i int, width int) {
	s := st[i]
	fmt.Fprintln(w)
	fmt.Fprintln(w, style(color, ansiDim, strings.Repeat("─", 64)))
	extra := ""
	if r.Current && r.Kind == "release" {
		extra = " · " + style(color, ansiGreen, "текущая ветка")
	}
	fmt.Fprintf(w, "%s · %s%s\n", style(color, ansiBold, versionLabel(r)), s.Section, extra)
	fmt.Fprintf(w, "%s %s %s\n", style(color, ansiCyan, progress(i+1, len(st), 24)), fmt.Sprintf("%d/%d", i+1, len(st)), "")
	fmt.Fprintln(w)
	fmt.Fprintln(w, style(color, ansiBold, s.Title))
	fmt.Fprintln(w)
	for _, line := range wrap(s.Summary, width) {
		if line != "" {
			fmt.Fprintln(w, "  "+line)
		}
	}
	if code, ok := demoCode(r.Version, s.Anchor); ok {
		fmt.Fprintln(w)
		fmt.Fprintln(w, style(color, ansiYellow, "  Пример (нажми d, чтобы запустить):"))
		for _, line := range strings.Split(strings.TrimRight(code, "\n"), "\n") {
			if _, err := os.Stdout.Stat(); err == nil {
				// no-op: keep output stable for non-terminal writers
			}
			fmt.Fprintln(w, style(color, ansiDim, "    "+line))
		}
	}
	for _, l := range s.Links {
		fmt.Fprintf(w, "\n  → %s\n    %s\n", l.Title, l.URL)
	}
	if s.Anchor != "" {
		fmt.Fprintf(w, "\n  Подробнее: %s#%s\n", r.URL, s.Anchor)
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

func walk(r changes.Release, in *bufio.Reader, out io.Writer, color, clear bool) {
	st := stepsOf(r)
	if len(st) == 0 {
		fmt.Fprintln(out, "Нет данных по этой версии.")
		return
	}
	i := 0
	for {
		if clear {
			fmt.Fprint(out, "\x1b[2J\x1b[H")
		}
		renderStep(out, color, r, st, i, 76)
		fmt.Fprint(out, "\n"+style(color, ansiDim, "[Enter] далее · [b] назад · [d] запустить пример · [q] выход: "))
		line, ok := readLine(in)
		if !ok {
			fmt.Fprintln(out)
			return
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "q":
			return
		case "b":
			if i > 0 {
				i--
			}
		case "d":
			if _, has := demoCode(r.Version, st[i].Anchor); !has {
				fmt.Fprintln(out, "  Для этого изменения примера нет.")
				continue
			}
			fmt.Fprintln(out, style(color, ansiDim, "  Запускаю пример…"))
			res, err := runDemo(r.Version, st[i].Anchor)
			if res != "" {
				for _, l := range strings.Split(res, "\n") {
					fmt.Fprintln(out, "  "+l)
				}
			}
			if err != nil {
				fmt.Fprintln(out, style(color, ansiYellow, "  Ошибка: "+err.Error()))
			}
			fmt.Fprint(out, style(color, ansiDim, "  [Enter] — дальше: "))
			if _, ok := readLine(in); !ok {
				return
			}
		default:
			if i < len(st)-1 {
				i++
			} else {
				fmt.Fprintf(out, "\nЭто все изменения для %s.\n", versionLabel(r))
				return
			}
		}
	}
}

func dump(r changes.Release, out io.Writer, color bool) {
	st := stepsOf(r)
	for i := range st {
		renderStep(out, color, r, st, i, 76)
	}
	fmt.Fprintf(out, "\nЭто все изменения для %s (%d).\n", versionLabel(r), len(st))
}

func main() {
	version := flag.String("version", "", "print a version non-interactively (e.g. 1.27 or 1.27.5)")
	list := flag.Bool("list", false, "print the list of versions and exit")
	noColor := flag.Bool("no-color", false, "disable ANSI colors")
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

	isTTY := false
	if st, err := os.Stdout.Stat(); err == nil {
		isTTY = st.Mode()&os.ModeCharDevice != 0
	}
	color := isTTY && !*noColor

	if *list {
		printMenu(os.Stdout, color, all)
		return
	}
	if *version != "" {
		v := strings.TrimPrefix(strings.TrimSpace(*version), "go")
		for _, r := range all {
			if r.Version == v {
				dump(r, os.Stdout, color)
				return
			}
		}
		fmt.Fprintf(os.Stderr, "неизвестная версия %q\n", *version)
		os.Exit(1)
	}

	in := bufio.NewReader(os.Stdin)
	for {
		if isTTY {
			fmt.Fprint(os.Stdout, "\x1b[2J\x1b[H")
		}
		printMenu(os.Stdout, color, all)
		fmt.Fprint(os.Stdout, "Номер версии (0 — выход): ")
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
		walk(all[n-1], in, os.Stdout, color, isTTY)
	}
}
