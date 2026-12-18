package zet

import (
	"errors"
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/term"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strings"
)

type SyncCmd struct {
	Yes bool `short:"y" env:"-" help:"Commit and push without asking"`
}

func (c *SyncCmd) Help() string {
	return `Commits each zet with uncommitted changes separately, then pulls and pushes.
Files outside zet directories are left alone.`
}

func (c *SyncCmd) Run() error {
	z := new(Zet)
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	ids, err := uncommittedZets()
	if err != nil {
		return err
	}
	titles := make([]string, len(ids))
	var invalid []error
	for i, id := range ids {
		note, err := loadNote(id)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		titles[i] = note.Title
		if _, err := os.Stat(id); errors.Is(err, fs.ErrNotExist) {
			titles[i] = "Delete " + id
		}
		if err := validateTitle(titles[i]); err != nil {
			invalid = append(invalid, fmt.Errorf("fix with `zet edit search %s`: %w", id, err))
		}
		fmt.Println(id, titles[i])
	}
	if len(invalid) > 0 {
		return errors.Join(invalid...)
	}
	if len(ids) > 0 && !c.Yes && term.Prompt("Commit and push %d zet(s)? (y/N) ", len(ids)) != "y" {
		fmt.Println("nothing committed")
		return nil
	}
	for i, id := range ids {
		if err := (&Zet{Path: id, Title: titles[i]}).commitPath(); err != nil {
			return err
		}
	}
	return z.pullPush()
}

type DeleteCmd struct {
	ID  string `arg:"" name:"isosec" help:"Isosec of the zet to delete e.g. 20220424000235"`
	Yes bool   `short:"y" env:"-" help:"Delete without asking"`
}

func (c *DeleteCmd) Run() error {
	if !zetPattern.MatchString(c.ID) {
		return fmt.Errorf("%q is not an isosec, use `zet find` to look one up", c.ID)
	}
	z := new(Zet)
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	if _, err := os.Stat(c.ID); err != nil {
		return fmt.Errorf("zet %q not found: %w", c.ID, err)
	}
	note, err := loadNote(c.ID)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tracked, err := gitOutput("ls-files", "--", c.ID)
	if err != nil {
		return err
	}
	uncommitted, err := uncommittedZets()
	if err != nil {
		return err
	}
	if slices.Contains(uncommitted, c.ID) {
		fmt.Println("This zet has uncommitted changes that cannot be recovered.")
	}
	if !c.Yes && term.Prompt("Delete %s %q? (y/N) ", c.ID, note.Title) != "y" {
		fmt.Println("nothing deleted")
		return nil
	}
	if err := os.RemoveAll(c.ID); err != nil {
		return err
	}
	if tracked == "" {
		fmt.Printf("Deleted %q\n", c.ID)
		return nil
	}
	z.Path = c.ID
	z.Title = strings.TrimSpace("Delete " + c.ID + " " + note.Title)
	if err := z.commitPath(); err != nil {
		return err
	}
	return z.pullPush()
}

func uncommittedZets() ([]string, error) {
	out, err := gitOutput("status", "--porcelain", "-z", "--no-renames", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	var ids []string
	for entry := range strings.SplitSeq(out, "\x00") {
		if len(entry) < 4 {
			continue
		}
		id, _, nested := strings.Cut(entry[3:], "/")
		if nested && zetPattern.MatchString(id) && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids, nil
}

func gitOutput(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s failed: %w", args[0], err)
	}
	return string(out), nil
}
