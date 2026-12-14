package rules

import (
	"fmt"
	"testing"
)

func TestCatalogCompleteAndUnique(t *testing.T) {
	catalog := Catalog()
	if len(catalog) != 18 {
		t.Fatalf("catálogo tem %d regras, esperado 18", len(catalog))
	}
	seen := make(map[string]bool)
	for _, r := range catalog {
		if r.ID == "" || r.Section == "" || r.Description == "" {
			t.Errorf("regra incompleta: %+v", r)
		}
		if r.Severity != "erro" && r.Severity != "aviso" {
			t.Errorf("severidade inválida em %s: %s", r.ID, r.Severity)
		}
		if seen[r.ID] {
			t.Errorf("ID duplicado: %s", r.ID)
		}
		seen[r.ID] = true
	}
	for i := 1; i <= 18; i++ {
		id := fmt.Sprintf("R-%03d", i)
		if !seen[id] {
			t.Errorf("regra %s ausente", id)
		}
	}
}
