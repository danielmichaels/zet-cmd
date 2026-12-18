package zet

import (
	"errors"
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/term"
	"github.com/ktr0731/go-fuzzyfinder"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

func (z *Zet) editAndCommit(zet string) error {
	editor, err := editorCommand()
	if err != nil {
		return err
	}
	if _, err := os.Stat(zet); err != nil {
		return fmt.Errorf("zet %q not found: %w", zet, err)
	}
	z.Path = zet
	if err := term.Exec(append(editor, z.GetReadme(zet))...); err != nil {
		return err
	}
	return z.scanAndCommit(zet)
}

func editorCommand() ([]string, error) {
	if _, err := exec.LookPath(Editor); err == nil {
		return []string{Editor}, nil
	}
	parts := strings.Fields(Editor)
	if len(parts) == 0 {
		return nil, errors.New("EDITOR is not set")
	}
	if _, err := exec.LookPath(parts[0]); err != nil {
		return nil, fmt.Errorf("EDITOR cannot be run: %w", err)
	}
	return parts, nil
}

func resolveID(search string) (string, error) {
	if zetPattern.MatchString(search) {
		if err := new(Zet).ChangeDir(Repo); err != nil {
			return "", err
		}
		return search, nil
	}
	notes, err := loadNotes()
	if err != nil {
		return "", err
	}
	find := FindCmd{}
	if search != "" {
		find.Query = []string{search}
	}
	results, err := find.search(notes)
	if err != nil {
		return "", err
	}
	if len(results) == 0 {
		fmt.Printf("No entries found for %q\n", search)
		os.Exit(0)
	}
	choice, ok := selectNote(results)
	if !ok {
		fmt.Println("exiting. did not provide valid entry.")
		os.Exit(0)
	}
	return choice.ID, nil
}

func selectNote(notes []Note) (Note, bool) {
	if term.CanPrompt() {
		newest := slices.Clone(notes)
		slices.Reverse(newest)
		i, err := fuzzyfinder.Find(newest,
			func(i int) string { return pickerLabel(newest[i]) },
			fuzzyfinder.WithPreviewWindow(func(i, _, _ int) string {
				if i < 0 {
					return ""
				}
				return strings.ReplaceAll(newest[i].text, "\t", "    ")
			}),
		)
		if err == nil {
			return newest[i], true
		}
		if errors.Is(err, fuzzyfinder.ErrAbort) {
			return Note{}, false
		}
	}
	for i, n := range notes {
		fmt.Printf("%d) %s %s\n", i, n.ID, n.Title)
	}
	return pickNote(term.Prompt("#> "), notes)
}

func pickerLabel(n Note) string {
	label := n.ID + " " + n.Title
	for _, tag := range n.Tags {
		label += " #" + tag
	}
	return label
}

func pickNote(input string, notes []Note) (Note, bool) {
	i, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil || i < 0 || i >= len(notes) {
		return Note{}, false
	}
	return notes[i], true
}
