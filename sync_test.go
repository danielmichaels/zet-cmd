package zet

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pushedSubjects(t *testing.T, remote string) string {
	t.Helper()
	return git(t, remote, "log", "--reverse", "--format=%s", "main")
}

func TestSyncCommitsEachZetAndNothingElse(t *testing.T) {
	remote := newRepo(t)
	writeZet(t, alphaID, "# Alpha edited\n")
	writeZet(t, "20250101000000", "# New zet\n")
	writeFile(t, filepath.Join(Repo, "20250101000000", "image one.png"), "png", 0644)
	writeFile(t, filepath.Join(Repo, "unrelated.txt"), "private\n", 0644)
	if err := os.RemoveAll(filepath.Join(Repo, gammaID)); err != nil {
		t.Fatal(err)
	}
	if err := (&SyncCmd{Yes: true}).Run(); err != nil {
		t.Fatal(err)
	}
	want := "init\nAlpha edited\nDelete " + gammaID + "\nNew zet"
	if got := pushedSubjects(t, remote); got != want {
		t.Errorf("pushed = %q, want %q", got, want)
	}
	if got := git(t, Repo, "status", "--short"); got != "?? unrelated.txt" {
		t.Errorf("status = %q", got)
	}
}

func TestSyncPushesEarlierCommits(t *testing.T) {
	remote := newRepo(t)
	writeZet(t, alphaID, "# Committed earlier\n")
	git(t, Repo, "commit", "-qam", "Committed earlier")
	if err := (&SyncCmd{}).Run(); err != nil {
		t.Fatal(err)
	}
	if got := pushedSubjects(t, remote); got != "init\nCommitted earlier" {
		t.Errorf("pushed = %q", got)
	}
}

func TestSyncDeclinedCommitsNothing(t *testing.T) {
	remote := newRepo(t)
	setInput(t, "n\n")
	writeZet(t, alphaID, "# Alpha edited\n")
	if err := (&SyncCmd{}).Run(); err != nil {
		t.Fatal(err)
	}
	if got := pushedSubjects(t, remote); got != "init" {
		t.Errorf("pushed = %q", got)
	}
}

func TestSyncStopsBeforeCommittingWhenATitleIsInvalid(t *testing.T) {
	newRepo(t)
	writeZet(t, alphaID, "# Fine\n")
	writeZet(t, gammaID, "# Not/fine\n")
	err := (&SyncCmd{Yes: true}).Run()
	if err == nil || !strings.Contains(err.Error(), gammaID) {
		t.Fatalf("err = %v", err)
	}
	if got := git(t, Repo, "log", "-1", "--format=%s"); got != "init" {
		t.Errorf("committed %q", got)
	}
}

func TestDeleteRemovesAndPushes(t *testing.T) {
	remote := newRepo(t)
	if err := (&DeleteCmd{ID: alphaID}).Run(); err != nil {
		t.Fatal(err)
	}
	assertPushed(t, remote, "Delete "+alphaID+" Alpha Note", alphaID+"/README.md")
	if _, err := os.Stat(filepath.Join(Repo, alphaID)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat = %v", err)
	}
}

func TestDeleteUncommittedZetDoesNotCommit(t *testing.T) {
	remote := newRepo(t)
	writeZet(t, "20250101000000", "# Draft\n")
	if err := (&DeleteCmd{ID: "20250101000000", Yes: true}).Run(); err != nil {
		t.Fatal(err)
	}
	if got := git(t, Repo, "status", "--short"); got != "" {
		t.Errorf("status = %q", got)
	}
	if got := pushedSubjects(t, remote); got != "init" {
		t.Errorf("pushed = %q", got)
	}
}

func TestDeleteKeepsZetUnlessConfirmed(t *testing.T) {
	newRepo(t)
	for _, input := range []string{"n\n", "", "yes please\n"} {
		setInput(t, input)
		if err := (&DeleteCmd{ID: alphaID}).Run(); err != nil {
			t.Fatal(err)
		}
	}
	if got := git(t, Repo, "status", "--short"); got != "" {
		t.Errorf("status = %q", got)
	}
}

func TestDeleteRejectsAnythingButAnIsosec(t *testing.T) {
	newRepo(t)
	for _, id := range []string{"README.md", ".", "..", "../" + alphaID, alphaID + "/..", "Alpha", "20990101000000"} {
		if err := (&DeleteCmd{ID: id, Yes: true}).Run(); err == nil {
			t.Errorf("DeleteCmd(%q) succeeded", id)
		}
	}
	if got := git(t, Repo, "status", "--short"); got != "" {
		t.Errorf("status = %q", got)
	}
}
