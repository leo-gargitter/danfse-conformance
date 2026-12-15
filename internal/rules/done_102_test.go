package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDone102NextMarker(t *testing.T) {
	data, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "- [x] DONE-1.02 — ") {
		t.Error("NEXT.md não marca DONE-1.02 como concluído")
	}
	if strings.Contains(content, "- [ ] DONE-1.02 ") {
		t.Error("NEXT.md ainda tem DONE-1.02 pendente")
	}
	for _, m := range []string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9"} {
		if !strings.Contains(content, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", m)
		}
	}
}

func TestDone102ReportDocs(t *testing.T) {
	data, err := os.ReadFile("../../docs/done-1-02.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1-02.md: %v", err)
	}
	content := string(data)
	for _, r := range Catalog() {
		if !strings.Contains(content, "| "+r.ID+" | "+r.Section+" |") {
			t.Errorf("docs/done-1-02.md sem linha para %s (seção %s)", r.ID, r.Section)
		}
	}
	for _, want := range []string{"M1", "M9", "go build ./...", "go vet ./...", "go test -count=1 ./..."} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/done-1-02.md sem %q", want)
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("lendo README.md: %v", err)
	}
	if !strings.Contains(string(readme), "docs/done-1-02.md") {
		t.Error("README.md não referencia docs/done-1-02.md")
	}
}
