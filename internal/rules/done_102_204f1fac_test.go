package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDone102Aceite204f1fac(t *testing.T) {
	next, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(next)
	if !strings.Contains(content, "- [x] DONE-1.02 — ") {
		t.Error("NEXT.md não marca DONE-1.02 como concluído")
	}
	for _, m := range []string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9"} {
		if !strings.Contains(content, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", m)
		}
	}

	report, err := os.ReadFile("../../docs/done-1.02-relatorio.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.02-relatorio.md: %v", err)
	}
	reportContent := string(report)
	for _, want := range []string{
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"grep -q '^- \\[x\\] DONE-1.02' NEXT.md",
	} {
		if !strings.Contains(reportContent, want) {
			t.Errorf("docs/done-1.02-relatorio.md sem %q", want)
		}
	}
	for _, r := range Catalog() {
		if !strings.Contains(reportContent, "| "+r.ID+" | "+r.Section+" |") {
			t.Errorf("docs/done-1.02-relatorio.md sem entrada completa para %s", r.ID)
		}
	}
}
