package zet

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	alphaID  = "20220101000000"
	csharpID = "20220202000000"
	gammaID  = "20220303000000"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func writeZet(t *testing.T, id, content string) {
	t.Helper()
	writeFile(t, filepath.Join(Repo, id, "README.md"), content, 0644)
}

func setRepo(t *testing.T, path string) {
	t.Helper()
	old := Repo
	Repo = path
	t.Cleanup(func() { Repo = old })
}

func setEditor(t *testing.T, script, args string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "editor")
	writeFile(t, path, "#!/bin/sh\n"+script+"\n", 0755)
	old := Editor
	Editor = path + args
	t.Cleanup(func() { Editor = old })
}

func setInput(t *testing.T, input string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	writeFile(t, path, input, 0644)
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		_ = f.Close()
	})
}

func newRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "gitconfig")
	writeFile(t, config, "[user]\n\tname = tester\n\temail = tester@example.invalid\n[init]\n\tdefaultBranch = main\n", 0644)
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_REMOTE", "")
	t.Chdir(root)

	remote := filepath.Join(root, "remote.git")
	git(t, root, "init", "-q", "--bare", remote)
	git(t, root, "clone", "-q", remote, "zet")
	setRepo(t, filepath.Join(root, "zet"))
	writeFile(t, filepath.Join(Repo, "README.md"), "# Repo root\n", 0644)
	writeZet(t, alphaID, "# Alpha Note\n\nbody\n\n#golang\n")
	writeZet(t, csharpID, "# C# tips\n\nbody\n\n#go #c++\n")
	writeZet(t, gammaID, "# Gamma note\n\nbody\n\n#nats\n")
	git(t, Repo, "add", "-A")
	git(t, Repo, "commit", "-qm", "init")
	git(t, Repo, "push", "-q", "origin", "main")
	setEditor(t, `echo edited >> "$1"`, "")
	setInput(t, "y\n")
	return remote
}

func assertPushed(t *testing.T, remote, subject string, files ...string) {
	t.Helper()
	if got := git(t, remote, "log", "-1", "--format=%s", "main"); got != subject {
		t.Errorf("pushed subject = %q, want %q", got, subject)
	}
	got := strings.Fields(git(t, remote, "show", "--name-only", "--format=", "main"))
	if !slices.Equal(got, files) {
		t.Errorf("pushed files = %v, want %v", got, files)
	}
}

func ids(titles []Title) []string {
	var out []string
	for _, v := range titles {
		out = append(out, v.Id)
	}
	return out
}

func TestEditByIDCommitsThatZet(t *testing.T) {
	remote := newRepo(t)
	if err := (&EditSearchCmd{Search: alphaID}).Run(); err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Alpha Note", alphaID+"/README.md")
}

func TestEditUnknownIDFails(t *testing.T) {
	newRepo(t)
	if err := (&EditSearchCmd{Search: "20990101000000"}).Run(); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEditCommitsWithPullRebaseConfigured(t *testing.T) {
	remote := newRepo(t)
	git(t, Repo, "config", "pull.rebase", "true")
	if err := (&EditLastCmd{}).Run(); err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Gamma note", gammaID+"/README.md")
}

func TestEditPushesWhenRemoteIsAheadAndTreeIsDirty(t *testing.T) {
	remote := newRepo(t)
	other := filepath.Join(t.TempDir(), "other")
	git(t, Repo, "clone", "-q", remote, other)
	writeFile(t, filepath.Join(other, "elsewhere.md"), "other machine\n", 0644)
	git(t, other, "add", "-A")
	git(t, other, "commit", "-qm", "other machine")
	git(t, other, "push", "-q", "origin", "main")

	root := filepath.Join(Repo, "README.md")
	writeFile(t, root, "# Unsaved work\n", 0644)
	if err := (&EditLastCmd{}).Run(); err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Gamma note", gammaID+"/README.md")
	if got, _ := os.ReadFile(root); string(got) != "# Unsaved work\n" {
		t.Errorf("unrelated edit was changed to %q", got)
	}
}

func TestCommitLeavesUnrelatedStagedFiles(t *testing.T) {
	remote := newRepo(t)
	writeFile(t, filepath.Join(Repo, "unrelated.txt"), "private\n", 0644)
	git(t, Repo, "add", "unrelated.txt")
	if err := (&EditLastCmd{}).Run(); err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Gamma note", gammaID+"/README.md")
	if got := git(t, Repo, "status", "--short"); got != "A  unrelated.txt" {
		t.Errorf("status = %q", got)
	}
}

func TestCreateUsesTitleFromEditor(t *testing.T) {
	remote := newRepo(t)
	setEditor(t, `printf '# Renamed\n' > "$2"`, " --wait")
	if err := (&CreateCmd{Title: "Original"}).Run(); err != nil {
		t.Fatal(err)
	}
	last, err := new(Zet).Last()
	if err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Renamed", last+"/README.md")
}

func TestCreateWithUnusableEditorLeavesNothingBehind(t *testing.T) {
	newRepo(t)
	for _, editor := range []string{"", "no-such-editor-binary --wait"} {
		Editor = editor
		if err := (&CreateCmd{Title: "Orphan"}).Run(); err == nil {
			t.Errorf("EDITOR=%q: expected an error", editor)
		}
	}
	if got := git(t, Repo, "status", "--short"); got != "" {
		t.Errorf("status = %q", got)
	}
}

func TestEditorPathMayContainSpaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my editor")
	writeFile(t, path, "#!/bin/sh\n", 0755)
	old := Editor
	Editor = path
	t.Cleanup(func() { Editor = old })
	got, err := editorCommand()
	if err != nil || !slices.Equal(got, []string{path}) {
		t.Errorf("editorCommand() = %v, %v", got, err)
	}
}

func TestCreateWithoutZetdirWritesNothing(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	setRepo(t, "")
	setEditor(t, "true", "")
	if err := (&CreateCmd{Title: "Lost"}).Run(); err == nil {
		t.Fatal("expected an error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("entries = %v, err = %v", entries, err)
	}
}

func TestListingToleratesMissingAndEmptyReadmes(t *testing.T) {
	newRepo(t)
	if err := os.Mkdir(filepath.Join(Repo, "20220404000000"), 0755); err != nil {
		t.Fatal(err)
	}
	writeZet(t, "20220505000000", "")
	got, err := new(Zet).allTitles()
	if err != nil {
		t.Fatal(err)
	}
	want := []Title{
		{alphaID, "Alpha Note"},
		{csharpID, "C# tips"},
		{gammaID, "Gamma note"},
		{"20220505000000", ""},
	}
	if !slices.Equal(got, want) {
		t.Errorf("titles = %v, want %v", got, want)
	}
	if _, err := new(Zet).FindTags("go", []string{"20220404000000"}); err != nil {
		t.Error(err)
	}
}

func TestSearchTitlesIgnoresCase(t *testing.T) {
	titles := []Title{{alphaID, "Alpha Note"}, {gammaID, "Gamma"}}
	for _, query := range []string{"alpha", "Alpha", "ALPHA"} {
		if got := ids(new(Zet).SearchTitles(query, titles)); !slices.Equal(got, []string{alphaID}) {
			t.Errorf("SearchTitles(%q) = %v", query, got)
		}
	}
}

func TestFindTagsMatchesWholeTags(t *testing.T) {
	newRepo(t)
	z := new(Zet)
	files, err := z.repoZets()
	if err != nil {
		t.Fatal(err)
	}
	for tag, want := range map[string][]string{
		"go":     {csharpID},
		"#go":    {csharpID},
		"Golang": {alphaID},
		"c++":    {csharpID},
		"c(":     nil,
	} {
		titles, err := z.FindTags(tag, files)
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(titles); !slices.Equal(got, want) {
			t.Errorf("FindTags(%q) = %v, want %v", tag, got, want)
		}
	}
}

func TestSearchTagsHandlesPunctuation(t *testing.T) {
	setRepo(t, t.TempDir())
	writeZet(t, alphaID, "# Title\n\n> (#one) #two,#three. #multi-word\n")
	z := &Zet{Path: filepath.Join(Repo, alphaID)}
	for tag, want := range map[string]bool{
		"one": true, "two": true, "three": true, "multi-word": true, "multi": false, "Title": false,
	} {
		if got, err := z.SearchTags(tag); err != nil || got != want {
			t.Errorf("SearchTags(%q) = %v, %v", tag, got, err)
		}
	}
}

func TestPickTitleRejectsInvalidInput(t *testing.T) {
	titles := []Title{{alphaID, "Alpha"}, {gammaID, "Gamma"}}
	for _, input := range []string{"abc", "", "-1", "2", "1x"} {
		if got, ok := pickTitle(input, titles); ok {
			t.Errorf("pickTitle(%q) = %v", input, got)
		}
	}
	if got, ok := pickTitle("1", titles); !ok || got != titles[1] {
		t.Errorf("pickTitle(1) = %v, %v", got, ok)
	}
}

func TestLastUsesIDRatherThanModificationTime(t *testing.T) {
	newRepo(t)
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(Repo, alphaID), future, future); err != nil {
		t.Fatal(err)
	}
	if got, err := new(Zet).Last(); err != nil || got != gammaID {
		t.Errorf("Last() = %q, %v", got, err)
	}
}

func TestLastFailsWithoutZets(t *testing.T) {
	setRepo(t, t.TempDir())
	if _, err := new(Zet).Last(); err == nil {
		t.Fatal("expected an error")
	}
}

func TestCreateRejectsSlashInTitle(t *testing.T) {
	newRepo(t)
	if err := (&CreateCmd{Title: "Go database/sql tips"}).Run(); err == nil {
		t.Fatal("expected an error")
	}
	if got := git(t, Repo, "status", "--short"); got != "" {
		t.Errorf("status = %q", got)
	}
}

func TestCommitRejectsSlashAddedInEditor(t *testing.T) {
	remote := newRepo(t)
	setEditor(t, `printf '# Install/upgrade\n\na/b\n' > "$1"`, "")
	err := (&EditSearchCmd{Search: alphaID}).Run()
	if err == nil || !strings.Contains(err.Error(), "zet edit search "+alphaID) {
		t.Fatalf("err = %v, want the command to fix the title", err)
	}
	if got := git(t, remote, "log", "-1", "--format=%s", "main"); got != "init" {
		t.Errorf("pushed %q", got)
	}

	setEditor(t, `printf '# Install and upgrade\n\na/b\n' > "$1"`, "")
	setInput(t, "y\n")
	if err := (&EditSearchCmd{Search: alphaID}).Run(); err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Install and upgrade", alphaID+"/README.md")
}
