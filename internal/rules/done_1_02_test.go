package rules

import (
	"os"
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

func TestDone102NextMarkers(t *testing.T) {
	data, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "- [x] DONE-1.02 — ") {
		t.Error("NEXT.md não marca DONE-1.02 como concluído")
	}
	for _, m := range []string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9"} {
		if !strings.Contains(content, "- [x] "+m+" — ") {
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
}

func TestDone102CompleteReport(t *testing.T) {
	data, err := os.ReadFile("../../docs/done-1.02-relatorio.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.02-relatorio.md: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"DONE-1.02",
		"NT 008 v1.02",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"grep -q '^- \\[x\\] DONE-1.02' NEXT.md",
		"18 regras",
		"M10–M13",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/done-1.02-relatorio.md sem %q", want)
		}
	}
	for _, r := range Catalog() {
		if !strings.Contains(content, "| "+r.ID+" | "+r.Section+" |") {
			t.Errorf("docs/done-1.02-relatorio.md sem entrada completa para %s", r.ID)
		}
	}
	if !strings.Contains(mustReadFile(t, "../../README.md"), "(docs/done-1.02-relatorio.md)") {
		t.Error("README.md não referencia docs/done-1.02-relatorio.md")
	}
	if !strings.Contains(mustReadFile(t, "../../Taskfile.yml"), "grep -q '^- \\[x\\] DONE-1.02' NEXT.md") {
		t.Error("Taskfile.yml não verifica a marcação de DONE-1.02")
	}
}
