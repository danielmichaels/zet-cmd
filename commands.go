package zet

import (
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
	z := new(Zet)
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	last, err := z.Last()
	if err != nil {
		return err
	}
	fmt.Print(last)
	return nil
}

type EditCmd struct {
	Search EditSearchCmd `cmd:"" help:"Search for a zet note to edit"`
	Last   EditLastCmd   `cmd:"" help:"Open most recent zet using system editor"`
}

type EditSearchCmd struct {
	Search string `arg:"" help:"Search for a zet note"`
}

func (c *EditSearchCmd) Run() error {
	z := new(Zet)
	if !zetPattern.MatchString(c.Search) {
		if err := z.searchScanner(c.Search); err != nil {
			return err
		}
		return z.editAndCommit(z.Path)
	}
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	return z.editAndCommit(c.Search)
}

type EditLastCmd struct{}

func (c *EditLastCmd) Run() error {
	z := new(Zet)
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	last, err := z.Last()
	if err != nil {
		return err
	}
	return z.editAndCommit(last)
}

type FindCmd struct {
	Query string `arg:"" help:"Query to search"`
}

func (c *FindCmd) Run() error {
	z := new(Zet)
	titles, err := z.allTitles()
	if err != nil {
		return err
	}
	printTitles(z.SearchTitles(c.Query, titles))
	return nil
}

type TagsCmd struct {
	Query string `arg:"" help:"Query to search"`
}

func (c *TagsCmd) Run() error {
	z := new(Zet)
	files, err := z.repoZets()
	if err != nil {
		return err
	}
	titles, err := z.FindTags(c.Query, files)
	if err != nil {
		return err
	}
	printTitles(titles)
	return nil
}

type ViewCmd struct {
	Search ViewSearchCmd `cmd:"" help:"View a zet by searching for strings or isosec e.g. 20220424000235"`
	All    ViewAllCmd    `cmd:"" help:"View all zets"`
}

type ViewSearchCmd struct {
	Search string `arg:"" help:"View a zet by searching for strings or isosec e.g. 20220424000235"`
}

func (c *ViewSearchCmd) Run() error {
	z := new(Zet)
	if !zetPattern.MatchString(c.Search) {
		if err := z.searchScanner(c.Search); err != nil {
			return err
		}
		return z.render(z.Path)
	}
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	return z.render(c.Search)
}

type ViewAllCmd struct{}

func (c *ViewAllCmd) Run() error {
	titles, err := new(Zet).allTitles()
	if err != nil {
		return err
	}
	printTitles(titles)
	return nil
}

type CheckCmd struct{}

func (c *CheckCmd) Run() error {
	return new(Zet).CheckZetConfig()
}

func printTitles(titles []Title) {
	for _, t := range titles {
		fmt.Println(t.Id, t.Title)
	}
}
