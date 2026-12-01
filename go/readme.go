package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	startMarker = "<!-- AOC_GO:START -->"
	endMarker   = "<!-- AOC_GO:END -->"
	iconPass    = "✅"
	iconFail    = "❌"
	iconUnknown = "❓"
)

type event struct {
	Action  string `json:"Action"`
	Package string `json:"Package"`
	Test    string `json:"Test"`
}

type key struct{ year, day int }

var (
	dirRe = regexp.MustCompile(`^\d+$`)
	pkgRe = regexp.MustCompile(`(\d{4})/(\d{1,2})(?:/|$)`)
)

func main() {
	prefix := flag.String("prefix", "./go", "préfixe des liens dans le README")
	root := flag.String("root", "go", "dossier contenant les années en Go")
	report := flag.String("json", "report.json", "sortie de go test -json")
	readme := flag.String("readme", "README.md", "fichier README à mettre à jour")
	flag.Parse()

	links, err := scanYears(*root, *prefix)
	if err != nil {
		fatal(err)
	}
	status, err := readReport(*report)
	if err != nil {
		fatal(err)
	}

	table := buildTable(links, status)
	if err := updateReadme(*readme, table); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "erreur:", err)
	os.Exit(1)
}

func scanYears(root, prefix string) (map[int]map[int]string, error) {
	years, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	out := map[int]map[int]string{}
	for _, y := range years {
		if !y.IsDir() || len(y.Name()) != 4 || !dirRe.MatchString(y.Name()) {
			continue
		}
		year, _ := strconv.Atoi(y.Name())
		days, err := os.ReadDir(filepath.Join(root, y.Name()))
		if err != nil {
			return nil, err
		}
		for _, d := range days {
			if !d.IsDir() || len(d.Name()) != 2 || !dirRe.MatchString(d.Name()) {
				continue
			}
			day, _ := strconv.Atoi(d.Name())
			dir := filepath.Join(root, y.Name(), d.Name())
			link := dir
			file := filepath.Join(dir, "day"+d.Name()+".go")
			if _, err := os.Stat(file); err == nil {
				link = file
			}
			// chemin relatif à root, puis préfixé
			rel, _ := filepath.Rel(root, link)
			if out[year] == nil {
				out[year] = map[int]string{}
			}
			out[year][day] = prefix + "/" + filepath.ToSlash(rel)
		}
	}
	return out, nil
}

func readReport(path string) (map[key]string, error) {
	status := map[key]string{}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return status, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	for sc.Scan() {
		var ev event
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev.Test != "" || (ev.Action != "pass" && ev.Action != "fail") {
			continue
		}
		m := pkgRe.FindStringSubmatch(ev.Package)
		if m == nil {
			continue
		}
		year, _ := strconv.Atoi(m[1])
		day, _ := strconv.Atoi(m[2])
		k := key{year, day}
		if ev.Action == "fail" {
			status[k] = "fail"
		} else if status[k] != "fail" {
			status[k] = "pass"
		}
	}
	return status, sc.Err()
}

func buildTable(links map[int]map[int]string, status map[key]string) string {
	var years []int
	maxDay := 0
	for y, days := range links {
		years = append(years, y)
		for d := range days {
			if d > maxDay {
				maxDay = d
			}
		}
	}
	sort.Ints(years)

	var b strings.Builder

	b.WriteString("|        |")
	for _, y := range years {
		fmt.Fprintf(&b, " %d |", y)
	}
	b.WriteString("\n|--------|")
	for range years {
		b.WriteString(":----:|")
	}
	b.WriteString("\n")

	for day := 1; day <= maxDay; day++ {
		fmt.Fprintf(&b, "| **%02d** |", day)
		for _, y := range years {
			link, ok := links[y][day]
			if !ok {
				b.WriteString(" |")
				continue
			}
			icon := iconUnknown
			switch status[key{y, day}] {
			case "pass":
				icon = iconPass
			case "fail":
				icon = iconFail
			}
			fmt.Fprintf(&b, " [%s](%s) |", icon, link)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func updateReadme(path, table string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(raw)

	s := strings.Index(content, startMarker)
	e := strings.Index(content, endMarker)
	if s == -1 || e == -1 || e < s {
		return fmt.Errorf("marqueurs %s / %s introuvables dans %s", startMarker, endMarker, path)
	}

	updated := content[:s+len(startMarker)] + "\n\n" + table + "\n" + content[e:]
	if updated == content {
		return nil
	}
	return os.WriteFile(path, []byte(updated), 0o644)
}