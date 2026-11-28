package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeCardFile(t *testing.T, root, dir, id, content string) {
	t.Helper()
	path := filepath.Join(root, ".mobiai", "brain", "memories", dir, id+".md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const oldVerifiedCard = "## Use Koin\n\n- id: use-koin-20260101-000000\n- type: architecture_decision\n- status: active\n- date: 2026-01-01\n- verified: 2026-01-01\n\nUse Koin.\n"

func TestBrainVerify_UpdatesCard(t *testing.T) {
	root := setupKMPProject(t)
	_ = runBrain(t, []string{"init", "--root", root})
	writeCardFile(t, root, "decisions", "use-koin-20260101-000000", oldVerifiedCard)

	out := runBrain(t, []string{"verify", "use-koin-20260101-000000", "--root", root, "--files", "composeApp/src/Module.kt"})
	today := time.Now().UTC().Format("2006-01-02")
	if !strings.Contains(out, "verified: 2026-01-01 → "+today) {
		t.Errorf("verify output:\n%s", out)
	}
	got, err := readSectionCards(root, "decisions")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "- verified: "+today) || !strings.Contains(string(got), "### Files\n- composeApp/src/Module.kt") {
		t.Errorf("card after verify:\n%s", got)
	}
}

// verify alone can't clear "no longer exists": the review must say how,
// and only when a file is missing.
func TestBrainReview_PointsToVerifyFilesWhenAFileIsMissing(t *testing.T) {
	root := setupKMPProject(t)
	_ = runBrain(t, []string{"init", "--root", root})
	writeCardFile(t, root, "decisions", "use-koin-20260101-000000", oldVerifiedCard)
	if out := runBrain(t, []string{"review", "--root", root}); strings.Contains(out, "--files") {
		t.Errorf("no file is missing, so no hint about --files:\n%s", out)
	}

	card := strings.Replace(oldVerifiedCard, "Use Koin.\n", "Use Koin.\n\n### Files\n- app/Gone.kt\n", 1)
	card = strings.Replace(card, "- verified: 2026-01-01", "- verified: 2099-01-01", 1)
	writeCardFile(t, root, "decisions", "use-koin-20260101-000000", card)
	out := runBrain(t, []string{"review", "--root", root})
	if !strings.Contains(out, "Gone.kt no longer exists") || !strings.Contains(out, "mobiai brain verify <id> --files") {
		t.Errorf("the review must point to verify --files:\n%s", out)
	}
}

func TestBrainReview_ListsStaleNotesWithoutFailing(t *testing.T) {
	root := setupKMPProject(t)
	_ = runBrain(t, []string{"init", "--root", root})
	writeCardFile(t, root, "decisions", "use-koin-20260101-000000", oldVerifiedCard)

	// No --no-fail: stale notes alone must not make review exit 1 (that
	// would kill this test process).
	out := runBrain(t, []string{"review", "--root", root})
	for _, want := range []string{"may be out of date", "Use Koin", "⚠ not verified in 3+ months", "use-koin-20260101-000000"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in review output:\n%s", want, out)
		}
	}
}
