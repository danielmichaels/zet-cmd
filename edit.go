package zet

import (
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/term"
	"os"
	"strconv"
)

func (z *Zet) editAndCommit(zet string) error {
	if err := term.Exec(Editor, z.GetReadme(zet)); err != nil {
		return err
	}
	return z.scanAndCommit(zet)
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

	choice, _ := strconv.Atoi(prompt)
	if choice < 0 || choice >= len(results) {
		fmt.Println("Key entered does not match, or zet could not be found")
		os.Exit(0)
	}
	z.Path = results[choice].Id
	z.Title = results[choice].Title
	return nil
}
