package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDone102AceiteNextERelatorio(t *testing.T) {
	next, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(next)
	for _, m := range []string{
		"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9", "DONE-1.02",
	} {
		if !strings.Contains(content, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", m)
		}
		if strings.Contains(content, "- [ ] "+m+" ") {
			t.Errorf("NEXT.md ainda tem %s pendente", m)
		}
	}
	if !strings.Contains(content, "- [x] M12 ") {
		t.Error("NEXT.md não marca M12 como concluído")
	}
	if !strings.Contains(content, "- [x] M13 ") {
		t.Error("NEXT.md não marca M13 como concluído")
	}
	for _, m := range []string{"DONE-1.03"} {
		if !strings.Contains(content, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", m)
		}
		if strings.Contains(content, "- [ ] "+m+" ") {
			t.Errorf("NEXT.md ainda mantém %s pendente", m)
		}
	}

	report, err := os.ReadFile("../../docs/done-1.02-relatorio.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.02-relatorio.md: %v", err)
	}
	reportContent := string(report)
	for _, r := range Catalog() {
		if !strings.Contains(reportContent, "| "+r.ID+" |") {
			t.Errorf("docs/done-1.02-relatorio.md sem a regra %s", r.ID)
		}
	}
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
}
