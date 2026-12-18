package zet

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const isosecLayout = "20060102150405"

var tagPattern = regexp.MustCompile(`^#[\p{L}\p{N}_][^#]*$`)

type Note struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Date    string   `json:"date,omitempty"`
	Tags    []string `json:"tags"`
	Path    string   `json:"path"`
	Matches []Match  `json:"matches,omitempty"`
	Content string   `json:"content,omitempty"`

	text    string
	created time.Time
	score   int
}

type Match struct {
	Line   int      `json:"line"`
	Text   string   `json:"text"`
	Before []string `json:"before,omitempty"`
	After  []string `json:"after,omitempty"`
}

type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

func loadNotes() ([]Note, error) {
	z := new(Zet)
	if err := z.ChangeDir(Repo); err != nil {
		return nil, err
	}
	ids, err := z.ReadDir(".")
	if err != nil {
		return nil, err
	}
	notes := make([]Note, 0, len(ids))
	for _, id := range ids {
		note, err := loadNote(id)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}

func loadNote(id string) (Note, error) {
	path := new(Zet).GetReadme(filepath.Join(Repo, id))
	content, err := os.ReadFile(path)
	if err != nil {
		return Note{}, err
	}
	note := parseNote(id, string(content))
	note.Path = path
	return note, nil
}

func parseNote(id, text string) Note {
	note := Note{ID: id, Title: parseTitle(text), Tags: parseTags(text), text: text}
	if len(id) >= len(isosecLayout) {
		if created, err := time.Parse(isosecLayout, id[:len(isosecLayout)]); err == nil {
			note.created = created
			note.Date = created.Format(time.RFC3339)
		}
	}
	return note
}

func parseTitle(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(strings.TrimLeft(line, "#"))
}

func parseTags(text string) []string {
	tags := []string{}
	for line := range strings.Lines(text) {
		line = strings.TrimLeft(line, "> \t")
		words := strings.Fields(strings.ReplaceAll(line, ",", " "))
		if slices.ContainsFunc(words, func(w string) bool { return !tagPattern.MatchString(w) }) {
			continue
		}
		for _, w := range words {
			tag := strings.TrimPrefix(w, "#")
			if !hasTag(tags, tag) {
				tags = append(tags, tag)
			}
		}
	}
	return tags
}

func hasTag(tags []string, tag string) bool {
	tag = strings.TrimPrefix(tag, "#")
	return slices.ContainsFunc(tags, func(t string) bool { return strings.EqualFold(t, tag) })
}

func countTags(notes []Note) []TagCount {
	totals := map[string]int{}
	for _, n := range notes {
		for _, tag := range n.Tags {
			totals[strings.ToLower(tag)]++
		}
	}
	counts := make([]TagCount, 0, len(totals))
	for tag, count := range totals {
		counts = append(counts, TagCount{tag, count})
	}
	slices.SortFunc(counts, func(a, b TagCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Tag, b.Tag)
	})
	return counts
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func printNotes(notes []Note, asJSON bool) error {
	if asJSON {
		if notes == nil {
			notes = []Note{}
		}
		return printJSON(notes)
	}
	for _, n := range notes {
		fmt.Println(n.ID, n.Title)
		printMatches(n.Matches)
	}
	return nil
}

func printMatches(matches []Match) {
	lines := map[int]string{}
	for _, m := range matches {
		for i, text := range m.Before {
			lines[m.Line-len(m.Before)+i] = "-" + text
		}
		for i, text := range m.After {
			lines[m.Line+1+i] = "-" + text
		}
	}
	for _, m := range matches {
		lines[m.Line] = ":" + m.Text
	}
	numbers := make([]int, 0, len(lines))
	for number := range lines {
		numbers = append(numbers, number)
	}
	slices.Sort(numbers)
	for i, number := range numbers {
		withContext := len(lines) > len(matches)
		if withContext && i > 0 && number > numbers[i-1]+1 {
			fmt.Println("  --")
		}
		fmt.Printf("  %d%s\n", number, lines[number])
	}
}
