package zet

import (
	"errors"
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/term"
	"os"
	"os/exec"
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

// searchScanner searches for zet notes matching the provided search term, displays matching results,
// and prompts the user to select a specific zet note. It updates the Zet struct with the selected
// note's path and title. If no matching notes are found or an invalid selection is made, the program exits.
func (z *Zet) searchScanner(query string) error {
	titles, err := z.allTitles()
	if err != nil {
		return err
	}
	results := z.SearchTitles(query, titles)
	if len(results) == 0 {
		fmt.Printf("No entries found for %q\n", query)
		os.Exit(0)
	}
	for i, t := range results {
		fmt.Printf("%d) %s %s\n", i, t.Id, t.Title)
	}
	prompt := term.Prompt("#> ")
	if prompt == "" {
		fmt.Println("exiting. did not provide valid entry.")
		os.Exit(0)
	}

	choice, ok := pickTitle(prompt, results)
	if !ok {
		fmt.Println("Key entered does not match, or zet could not be found")
		os.Exit(0)
	}
	z.Path = choice.Id
	z.Title = choice.Title
	return nil
}

func pickTitle(input string, titles []Title) (Title, bool) {
	i, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil || i < 0 || i >= len(titles) {
		return Title{}, false
	}
	return titles[i], true
}
