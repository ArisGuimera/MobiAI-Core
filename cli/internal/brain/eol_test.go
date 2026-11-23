package brain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// assertLineEndings fails when the file's lines don't all end with eol.
func assertLineEndings(t *testing.T, path, eol string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	crlf := strings.Count(s, "\r\n")
	lf := strings.Count(s, "\n")
	switch eol {
	case "\r\n":
		if crlf == 0 || crlf != lf {
			t.Errorf("%s: want CRLF on every line, got %d CRLF of %d lines", filepath.Base(path), crlf, lf)
		}
	default:
		if crlf != 0 {
			t.Errorf("%s: want LF only, got %d CRLF", filepath.Base(path), crlf)
		}
	}
}

// With core.autocrlf=true (the Git for Windows default) git checks text
// files out with CRLF: cards written with LF made `git add` warn about each
// one (0.3 field test). Cards follow what git would check out.
func TestCards_FollowCheckoutLineEndings(t *testing.T) {
	root, p := gitBrain(t)
	gitRun(t, root, "config", "core.autocrlf", "true")

	id := save(t, p, &SaveEntry{Type: SaveTypeDecision, Title: "Use Koin for DI", Body: "Line one.\nLine two.", Files: []string{"app/Module.kt"}})
	card := filepath.Join(p.MemoriesDir, "decisions", id+".md")
	assertLineEndings(t, card, "\r\n")

	if _, err := VerifyEntry(p, id, []string{"app/Di.kt"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	assertLineEndings(t, card, "\r\n")
	if _, err := UpdateEntry(p, id, UpdateOptions{Status: StatusDeprecated}); err != nil {
		t.Fatal(err)
	}
	assertLineEndings(t, card, "\r\n")

	// The files init wrote before core.autocrlf was switched on may warn;
	// the card must not.
	if out := gitRun(t, root, "add", "-A"); strings.Contains(out, "memories/decisions/"+id) {
		t.Errorf("git add must not warn about the card's line endings:\n%s", out)
	}
}

func TestCards_KeepLFWithoutAutocrlf(t *testing.T) {
	_, p := gitBrain(t) // gitRepo sets core.autocrlf=false
	id := save(t, p, &SaveEntry{Type: SaveTypeDecision, Title: "Use Koin for DI", Body: "b"})
	assertLineEndings(t, filepath.Join(p.MemoriesDir, "decisions", id+".md"), "\n")
}

func TestMigrate_CardsFollowCheckoutLineEndings(t *testing.T) {
	root := gitRepo(t)
	gitRun(t, root, "config", "core.autocrlf", "true")
	p := oldBrain(t, root, map[string]string{"decisions.md": oldDecision})
	if _, err := Migrate(p); err != nil {
		t.Fatal(err)
	}
	assertLineEndings(t, filepath.Join(p.MemoriesDir, "decisions", "use-koin-as-di-20260510-123045.md"), "\r\n")
}
