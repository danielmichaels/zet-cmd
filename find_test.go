package zet

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func capture(t *testing.T, run func() error) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdout")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = f
	err = run()
	os.Stdout = old
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func noteIDs(notes []Note) []string {
	ids := []string{}
	for _, n := range notes {
		ids = append(ids, n.ID)
	}
	return ids
}

func day(t *testing.T, value string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func searchFixture() []Note {
	return []Note{
		parseNote("20220101120000", "# NATS basics\n\nStreams and consumers\n\n    #nats #golang\n"),
		parseNote("20230615120000", "# Golang tips\n\nUse NATS from Go\nnats again\nthe end\n\n    #golang\n"),
		parseNote("20240101235959", "# Postgres\n\nnothing here\n\n    #sql\n"),
	}
}

func TestFind(t *testing.T) {
	const nats, golang, postgres = "20220101120000", "20230615120000", "20240101235959"
	for name, tc := range map[string]struct {
		cmd  FindCmd
		want []string
	}{
		"title only":            {FindCmd{Query: []string{"nats"}}, []string{nats}},
		"ignores case":          {FindCmd{Query: []string{"GoLang"}}, []string{golang}},
		"body":                  {FindCmd{Query: []string{"nats"}, Body: true}, []string{nats, golang}},
		"all terms":             {FindCmd{Query: []string{"nats", "consumers"}, Body: true}, []string{nats}},
		"any term":              {FindCmd{Query: []string{"consumers", "postgres"}, Body: true, Any: true}, []string{nats, postgres}},
		"phrase":                {FindCmd{Query: []string{"from go"}, Body: true}, []string{golang}},
		"literal punctuation":   {FindCmd{Query: []string{"nats.*"}}, []string{}},
		"regex":                 {FindCmd{Query: []string{"^(nats|post)"}, Regex: true}, []string{nats, postgres}},
		"tag":                   {FindCmd{Tag: []string{"golang"}}, []string{nats, golang}},
		"all tags":              {FindCmd{Tag: []string{"#golang", "NATS"}}, []string{nats}},
		"since includes day":    {FindCmd{Since: day(t, "2023-06-15")}, []string{golang, postgres}},
		"until includes day":    {FindCmd{Until: day(t, "2024-01-01")}, []string{nats, golang, postgres}},
		"until excludes later":  {FindCmd{Until: day(t, "2023-12-31")}, []string{nats, golang}},
		"newest with limit":     {FindCmd{Sort: "newest", Limit: 1}, []string{postgres}},
		"relevance title first": {FindCmd{Query: []string{"golang"}, Body: true, Sort: "relevance"}, []string{golang, nats}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := tc.cmd.search(searchFixture())
			if err != nil {
				t.Fatal(err)
			}
			if ids := noteIDs(got); !slices.Equal(ids, tc.want) {
				t.Errorf("got %v, want %v", ids, tc.want)
			}
		})
	}
}

func TestRelevanceRanksTitleAboveRepeatedBodyMatches(t *testing.T) {
	notes := []Note{
		parseNote(alphaID, "# NATS\n"),
		parseNote(gammaID, "# Other\n"+strings.Repeat("nats\n", 50)),
	}
	got, err := (&FindCmd{Query: []string{"nats"}, Body: true, Sort: "relevance"}).search(notes)
	if err != nil {
		t.Fatal(err)
	}
	if ids := noteIDs(got); !slices.Equal(ids, []string{alphaID, gammaID}) {
		t.Errorf("order = %v", ids)
	}
}

func TestFindRejectsInvalidRegex(t *testing.T) {
	if _, err := (&FindCmd{Query: []string{"("}, Regex: true}).search(nil); err == nil {
		t.Fatal("expected an error")
	}
}

func TestFindReportsLinesAndContext(t *testing.T) {
	got, err := (&FindCmd{Query: []string{"again"}, Body: true, Context: 1}).search(searchFixture())
	if err != nil || len(got) != 1 || len(got[0].Matches) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	m := got[0].Matches[0]
	if m.Line != 4 || m.Text != "nats again" || !slices.Equal(m.Before, []string{"Use NATS from Go"}) || !slices.Equal(m.After, []string{"the end"}) {
		t.Errorf("match = %+v", m)
	}
	want := "20230615120000 Golang tips\n  3-Use NATS from Go\n  4:nats again\n  5-the end\n"
	if out := capture(t, func() error { return printNotes(got, false) }); out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFindJSON(t *testing.T) {
	newRepo(t)
	out := capture(t, (&FindCmd{Query: []string{"alpha"}, JSON: true, Content: true}).Run)
	var got []map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got) != 1 {
		t.Fatalf("err = %v, output = %s", err, out)
	}
	for field, want := range map[string]any{
		"id": alphaID, "title": "Alpha Note", "date": "2022-01-01T00:00:00Z",
		"path":    filepath.Join(Repo, alphaID, "README.md"),
		"content": "# Alpha Note\n\nbody\n\n#golang\n",
	} {
		if got[0][field] != want {
			t.Errorf("%s = %v, want %v", field, got[0][field], want)
		}
	}
	if out := capture(t, (&FindCmd{Query: []string{"missing"}, JSON: true}).Run); out != "[]\n" {
		t.Errorf("no results = %q", out)
	}
}

func TestListingToleratesMissingAndEmptyReadmes(t *testing.T) {
	newRepo(t)
	if err := os.Mkdir(filepath.Join(Repo, "20220404000000"), 0755); err != nil {
		t.Fatal(err)
	}
	writeZet(t, "20220505000000", "")
	want := alphaID + " Alpha Note\n" + csharpID + " C# tips\n" + gammaID + " Gamma note\n20220505000000 \n"
	if out := capture(t, (&ViewAllCmd{}).Run); out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestParseTags(t *testing.T) {
	text := "# Title\n\n#!/usr/bin/env bash\n#include <stdio.h>\nbackground: #1f1f1f;\nan inline #mention here\n" +
		"## Heading\n\n    #go #c++ #multi-word\n> #quoted, #Go\n"
	if got := parseTags(text); !slices.Equal(got, []string{"go", "c++", "multi-word", "quoted"}) {
		t.Errorf("tags = %v", got)
	}
}

func TestTags(t *testing.T) {
	newRepo(t)
	writeZet(t, "20220505000000", "# More\n\n#GO\n")
	if out := capture(t, (&TagsCmd{}).Run); !strings.HasPrefix(out, "   2 go\n   1 c++\n") {
		t.Errorf("counts = %q", out)
	}
	want := csharpID + " C# tips\n20220505000000 More\n"
	if out := capture(t, (&TagsCmd{Query: "go"}).Run); out != want {
		t.Errorf("lookup = %q, want %q", out, want)
	}
}

func TestPickNoteRejectsInvalidInput(t *testing.T) {
	notes := searchFixture()
	for _, input := range []string{"abc", "", "-1", "3", "1x"} {
		if got, ok := pickNote(input, notes); ok {
			t.Errorf("pickNote(%q) = %v", input, got)
		}
	}
	if got, ok := pickNote("1", notes); !ok || got.ID != notes[1].ID {
		t.Errorf("pickNote(1) = %v, %v", got, ok)
	}
}

func TestViewLastRaw(t *testing.T) {
	newRepo(t)
	cmd := ViewLastCmd{ViewFormat{Raw: true}}
	if out := capture(t, cmd.Run); out != "# Gamma note\n\nbody\n\n#nats\n" {
		t.Errorf("output = %q", out)
	}
}

func TestViewJSONNeedsAnIsosec(t *testing.T) {
	newRepo(t)
	cmd := ViewSearchCmd{ViewFormat: ViewFormat{JSON: true}, Search: "alpha"}
	if err := cmd.Run(); err == nil {
		t.Fatal("expected an error")
	}
}
