package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDone102AcceptanceD56b2839(t *testing.T) {
	root := "../.."

	next, err := os.ReadFile(root + "/NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	nextContent := string(next)
	if !strings.Contains(nextContent, "- [x] DONE-1.02 — ") {
		t.Error("NEXT.md não marca DONE-1.02 como concluído")
	}
	for _, m := range []string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9"} {
		if !strings.Contains(nextContent, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", m)
		}
	}

	report, err := os.ReadFile(root + "/docs/done-1.02.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.02.md: %v", err)
	}
	content := string(report)
	for _, want := range []string{
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"grep -q '^- \\[x\\] DONE-1.02' NEXT.md",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/done-1.02.md sem %q", want)
		}
	}
	reportFull, err := os.ReadFile(root + "/docs/done-1-02.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1-02.md: %v", err)
	}
	full := string(reportFull)
	for _, r := range Catalog() {
		if !strings.Contains(full, "| "+r.ID+" | "+r.Section+" |") {
			t.Errorf("docs/done-1-02.md sem linha para %s (seção %s)", r.ID, r.Section)
		}
	}
}
