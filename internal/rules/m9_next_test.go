package rules

import (
	"os"
	"strings"
	"testing"
)

func TestM9NextMarker(t *testing.T) {
	data, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "- [x] M9 — README/docs finais e release v0.1.0") {
		t.Error("NEXT.md não marca M9 como concluído")
	}
	if strings.Contains(content, "- [ ] M9 ") {
		t.Error("NEXT.md ainda tem M9 pendente")
	}
	if !strings.Contains(content, "- [x] M10 ") {
		t.Error("NEXT.md não marca M10 como concluído")
	}
	if !strings.Contains(content, "- [x] M11 ") {
		t.Error("NEXT.md não marca M11 como concluído")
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
