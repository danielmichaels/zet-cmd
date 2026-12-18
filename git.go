package zet

import (
	"errors"
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/term"
	"os"
	"path/filepath"
)

type GitCmd struct {
	Operation string `arg:"" help:"git command to run" enum:"pull,status,push,log,stash,stash-pop,lazygit,lg"`
}

func (c *GitCmd) Run() error {
	if err := new(Zet).ChangeDir(Repo); err != nil {
		return err
	}
	switch c.Operation {
	case "pull", "status", "push", "log", "stash":
		return term.Exec("git", c.Operation)
	case "stash-pop":
		return term.Exec("git", "stash", "pop")
	case "lazygit", "lg":
		return term.Exec("lazygit")
	default:
		return errors.New("invalid git command")
	}
}

// scanAndCommit checks that the user wants to commit their work to the VCS
// and pushes the commit if they accept.
func (z *Zet) scanAndCommit(zet string) error {
	if term.Prompt("Commit? (y/N) ") != "y" {
		fmt.Printf("%q not committed, run `zet sync` to publish it later\n", zet)
		os.Exit(0)
	}
	return z.AddCommitPullPush()
}

// AddCommitPullPush is a helper method which flows through a Git workflow
// and is called often in Commands such as `create` and `edit`.
func (z *Zet) AddCommitPullPush() error {
	if err := z.GetTitle(); err != nil {
		return fmt.Errorf("failed to ascertain zet title: %w", err)
	}
	if err := validateTitle(z.Title); err != nil {
		return fmt.Errorf("zet saved but not committed, fix it with `zet edit search %s`: %w", filepath.Base(z.Path), err)
	}
	if err := z.commitPath(); err != nil {
		return err
	}
	return z.pullPush()
}

func (z *Zet) commitPath() error {
	if z.Title == "" {
		z.Title = filepath.Base(z.Path)
	}
	if err := z.Add(); err != nil {
		return fmt.Errorf("failed to add files to git: %w", err)
	}
	if err := z.Commit(); err != nil {
		return fmt.Errorf("failed to commit files to git: %w", err)
	}
	return nil
}

func (z *Zet) pullPush() error {
	if err := z.Pull(); err != nil {
		return fmt.Errorf("changes are committed locally but failed to pull from git remote: %w", err)
	}
	if err := z.Push(); err != nil {
		return fmt.Errorf("changes are committed locally but failed to push to git remote: %w", err)
	}
	return nil
}

// GitRemote checks for the existence of a non-empty `git remote -v` response.
func (z *Zet) GitRemote() error {
	if os.Getenv("GIT_REMOTE") != "" {
		return nil
	}
	if term.Out("git", "remote", "-v") == "" {
		return errors.New("no git remote found")
	}
	return nil
}

// Pull changes the current directory to the repository, verifies the git remote, and rebases local commits
// onto the latest changes from the remote repository with quiet output.
func (z *Zet) Pull() error {
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	if err := z.GitRemote(); err != nil {
		return err
	}
	return term.Exec("git", "pull", "-q", "--rebase", "--autostash")
}

// Add stages all files in the Zet's path to the git repository by changing to the repository directory
// and executing a git add command with the all (-A) flag.
func (z *Zet) Add() error {
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	return term.Exec("git", "add", "-A", "--", z.Path)
}

// Commit commits only the changes under the Zet's path with the Zet's title as the commit message.
// It changes the current directory to the repository, executes a git commit command, and prints a confirmation message.
func (z *Zet) Commit() error {
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	if err := term.Exec("git", "commit", "-m", z.Title, "--", z.Path); err != nil {
		return err
	}
	fmt.Printf("Committed %q\n", z.Title)
	return nil
}

// Push changes the current directory to the repository, verifies the git remote, and pushes the current branch
// to the remote repository with quiet output.
func (z *Zet) Push() error {
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	if err := z.GitRemote(); err != nil {
		return err
	}
	return term.Exec("git", "push", "--quiet")
}
