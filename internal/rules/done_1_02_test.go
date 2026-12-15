package rules

import (
	"strings"
	"testing"
)

func TestDone102MarkerAndReport(t *testing.T) {
	next := mustReadFile(t, "../../NEXT.md")
	if !strings.Contains(next, "- [x] DONE-1.02 — todos os marcos da NT 1.02 marcados, `go test ./...` verde e relatório completo") {
		t.Error("NEXT.md não marca DONE-1.02 como concluído")
	}
	if strings.Contains(next, "- [ ] DONE-1.02") {
		t.Error("NEXT.md ainda tem DONE-1.02 pendente")
	}
	for _, m := range []string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9"} {
		if !strings.Contains(next, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", m)
		}
	}

	report := mustReadFile(t, "../../docs/done-1.02.md")
	for _, want := range []string{
		"DONE-1.02",
		"R-001",
		"R-018",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"grep -q '^- \\[x\\] DONE-1.02' NEXT.md",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("docs/done-1.02.md sem %q", want)
		}
	}

	readme := mustReadFile(t, "../../README.md")
	if !strings.Contains(readme, "(docs/done-1.02.md)") {
		t.Error("README.md não referencia docs/done-1.02.md")
	}
}
