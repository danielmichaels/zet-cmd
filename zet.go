// Copyright 2022 zet-cmd Authors
// SPDX-License-Identifier: Apache-2.0

package zet

import (
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"errors"
	"fmt"
	"github.com/danielmichaels/zet-cmd/internal/term"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const zetWordWrap = 73

var zetPattern = regexp.MustCompile("^[0-9]{14,}$")

var (
	Pager       = os.Getenv("PAGER")
	Editor      = os.Getenv("EDITOR")
	GitUser     = os.Getenv("GITUSER")
	RepoName    = "zet"
	Repo        = filepath.Join(os.Getenv("ZETDIR"))
	Pictures    = filepath.Join(os.Getenv("HOME"), "Pictures", "zet")
	Screenshots = filepath.Join(os.Getenv("HOME"), "Pictures", "zet")
	Downloads   = filepath.Join(os.Getenv("HOME"), "Downloads")
)

// Zet is the struct to hang methods from which are used to create, edit, find
// and delete Zet's.
type Zet struct {
	Title string
	Path  string
}

func render(text string) error {
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle(renderStyle()), glamour.WithWordWrap(zetWordWrap),
	)
	if err != nil {
		return err
	}
	out, err := r.Render(text)
	if err != nil {
		return err
	}
	_, err = lipgloss.Print(out)
	return err
}

func renderStyle() string {
	if !term.DetectInteractive() {
		return styles.NoTTYStyle
	}
	if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
		return styles.DarkStyle
	}
	return styles.LightStyle
}

// GetReadme returns a filepath with README.md appended using a filepath join. This
// is used to retrieve the full path to the README.md being written to or read from.
func (z *Zet) GetReadme(path string) string { return filepath.Join(path, "README.md") }

// GetTitle inspects the Zet README.md from the z.Path and retrieves the
// h1 title. This ensures that the title is up-to-date as it may have been
// altered after its initial creation.
func (z *Zet) GetTitle() error {
	c, err := os.ReadFile(z.GetReadme(z.Path))
	if err != nil {
		return err
	}
	z.Title = parseTitle(string(c))
	return nil
}

func validateTitle(title string) error {
	if strings.Contains(title, "/") {
		return fmt.Errorf("title %q cannot contain %q", title, "/")
	}
	return nil
}

// CreateReadme builds the zet README.md file structure, sets the permissions
// and the path to the file on a Zet struct.
func (z *Zet) CreateReadme(path string) error {
	f := fmt.Appendf(nil, "# %s\n\n", z.Title)
	if err := os.WriteFile(z.GetReadme(path), f, 0664); err != nil {
		return err
	}
	z.Path = path
	return nil
}

// ReadDir reads all files within a given path excluding the .git repo
func (z *Zet) ReadDir(path string) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range entries {
		if zetPattern.MatchString(f.Name()) {
			files = append(files, f.Name())
		}
	}
	return files, nil
}

// CreateDir creates a directory inside the zet repository using the Isosec
// function to create the directory using the returned timestamp.
func (z *Zet) CreateDir() (string, error) {
	if err := z.ChangeDir(Repo); err != nil {
		return "", err
	}
	path := filepath.Join(Repo, Isosec())
	if err := os.MkdirAll(path, 0755); err != nil {
		return "", err
	}
	return path, nil
}

// ChangeDir must be called during any git operation otherwise the git command
// cannot be called within the zet repo reliably
func (z *Zet) ChangeDir(path string) error {
	if path == "" {
		return errors.New("ZETDIR is not set")
	}
	if err := os.Chdir(path); err != nil {
		return fmt.Errorf("file does not exist %q", path)
	}
	return nil
}

// Last inspects the Zet repo directories (Isosec folders) and returns the
// most recently created directory.
func (z *Zet) Last() (string, error) {
	files, err := z.ReadDir(Repo)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", errors.New("no zets found")
	}
	last := slices.Max(files)
	// Set path on Zet now as its used everywhere
	z.Path = filepath.Join(Repo, last)
	return last, nil
}

// CheckZetConfig outputs important information about the executable's
// configuration such as environment variables and directory paths. This is
// useful for debugging issues with the host system or failures for the exe
// to commit to GitHub successfully.
func (z *Zet) CheckZetConfig() error {
	heading := func(color, text string) { fmt.Println(term.U + color + text + term.Reset) }
	field := func(label, value string) { fmt.Println(term.Blue + label + term.Reset + value) }
	failed := term.Red + "false" + term.Reset

	heading(term.Green, "Checking Zet Config")
	// System variables
	field("Editor: ", Editor)
	field("Pager: ", Pager)
	// Git/Repo variables
	heading(term.Yellow, "Repository Variables")
	field("RepoName: ", RepoName)
	zetdir := os.Getenv("ZETDIR")
	if zetdir == "" {
		zetdir = term.Red + "Variable not set. Must point to the `zet` git repo locally." + term.Reset
	}
	field("ZETDIR: ", zetdir)
	field("GitUser: ", GitUser)
	field("Repo: ", Repo)
	field("System Zet Repo: ", Repo)
	// Future use case info
	heading(term.Yellow, "Utility Directories")
	field("Pictures Directory: ", Pictures)
	field("Screenshots Directory: ", Screenshots)
	field("Downloads Directory: ", Downloads)
	// Check directories exist
	heading(term.Yellow, "Directories Exist")
	if _, err := os.Stat(Repo); err != nil {
		field("Zet Git Repo Exists: ", failed)
		field("Zet GitHub Remote: ", term.Red+"Zet repo does not exist on host"+term.Reset)
		return nil
	}
	field("Zet Git Repo Exists: ", "true")
	if err := z.ChangeDir(Repo); err != nil {
		return err
	}
	remote := "true"
	if err := z.GitRemote(); err != nil {
		remote = failed
	}
	field("Zet GitHub Remote: ", remote)
	return nil
}

// Isosec returns the GMT current time in ISO8601 (RFC3339) without
// any punctuation or the T.  This is frequently a very good unique
// suffix that has the added advantage of being chronologically sortable
// and more readable than the epoch.
func Isosec() string {
	return time.Now().UTC().Format(isosecLayout)
}
