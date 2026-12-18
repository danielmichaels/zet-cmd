package zet

import (
	"errors"
	"fmt"
)

type CreateCmd struct {
	Title string `arg:"" help:"Title of the zet to create"`
}

func (c *CreateCmd) Run() error {
	if err := validateTitle(c.Title); err != nil {
		return err
	}
	z := Zet{Title: c.Title}
	if _, err := editorCommand(); err != nil {
		return err
	}

	dir, err := z.CreateDir()
	if err != nil {
		return err
	}
	if err := z.CreateReadme(dir); err != nil {
		return err
	}
	return z.editAndCommit(z.Path)
}

type LastCmd struct{}

func (c *LastCmd) Run() error {
	last, err := lastID()
	if err != nil {
		return err
	}
	fmt.Print(last)
	return nil
}

func lastID() (string, error) {
	z := new(Zet)
	if err := z.ChangeDir(Repo); err != nil {
		return "", err
	}
	return z.Last()
}

type EditCmd struct {
	Search EditSearchCmd `cmd:"" help:"Search for a zet note to edit"`
	Last   EditLastCmd   `cmd:"" help:"Open most recent zet using system editor"`
}

type EditSearchCmd struct {
	Search string `arg:"" optional:"" help:"Title text or isosec of a zet. Omit to pick from every zet"`
}

func (c *EditSearchCmd) Run() error {
	id, err := resolveID(c.Search)
	if err != nil {
		return err
	}
	return new(Zet).editAndCommit(id)
}

type EditLastCmd struct{}

func (c *EditLastCmd) Run() error {
	last, err := lastID()
	if err != nil {
		return err
	}
	return new(Zet).editAndCommit(last)
}

type TagsCmd struct {
	Query string `arg:"" optional:"" help:"Tag to look up. Omit to list every tag with its number of zets"`
	JSON  bool   `name:"json" help:"Print JSON"`
}

func (c *TagsCmd) Run() error {
	notes, err := loadNotes()
	if err != nil {
		return err
	}
	if c.Query != "" {
		results, err := (&FindCmd{Tag: []string{c.Query}}).search(notes)
		if err != nil {
			return err
		}
		return printNotes(results, c.JSON)
	}
	counts := countTags(notes)
	if c.JSON {
		return printJSON(counts)
	}
	for _, t := range counts {
		fmt.Printf("%4d %s\n", t.Count, t.Tag)
	}
	return nil
}

type ViewCmd struct {
	Search ViewSearchCmd `cmd:"" help:"View a zet by searching for strings or isosec e.g. 20220424000235"`
	Last   ViewLastCmd   `cmd:"" help:"View the most recent zet"`
	All    ViewAllCmd    `cmd:"" help:"List all zets"`
}

type ViewFormat struct {
	JSON bool `name:"json" xor:"format" help:"Print JSON, including the full text"`
	Raw  bool `xor:"format" help:"Print the markdown without rendering it"`
}

func (f ViewFormat) show(id string) error {
	note, err := loadNote(id)
	if err != nil {
		return err
	}
	switch {
	case f.JSON:
		note.Content = note.text
		return printJSON(note)
	case f.Raw:
		fmt.Print(note.text)
		return nil
	default:
		return render(note.text)
	}
}

type ViewSearchCmd struct {
	ViewFormat
	Search string `arg:"" optional:"" help:"Title text or isosec of a zet. Omit to pick from every zet"`
}

func (c *ViewSearchCmd) Run() error {
	if (c.JSON || c.Raw) && !zetPattern.MatchString(c.Search) {
		return errors.New("--json and --raw need an isosec, use `zet find` to look one up")
	}
	id, err := resolveID(c.Search)
	if err != nil {
		return err
	}
	return c.show(id)
}

type ViewLastCmd struct {
	ViewFormat
}

func (c *ViewLastCmd) Run() error {
	last, err := lastID()
	if err != nil {
		return err
	}
	return c.show(last)
}

type ViewAllCmd struct {
	JSON bool `name:"json" help:"Print JSON"`
}

func (c *ViewAllCmd) Run() error {
	notes, err := loadNotes()
	if err != nil {
		return err
	}
	return printNotes(notes, c.JSON)
}

type CheckCmd struct{}

func (c *CheckCmd) Run() error {
	return new(Zet).CheckZetConfig()
}
