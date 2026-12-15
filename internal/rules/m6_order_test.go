package rules

import "testing"

func TestM6RulesCatalogOrder(t *testing.T) {
	want := []string{"R-012", "R-013", "R-014"}
	idx := 0
	for _, r := range Catalog() {
		if idx >= len(want) {
			break
		}
		if r.ID == want[idx] {
			idx++
		}
	}
	if idx != len(want) {
		t.Fatalf("regras M6 fora de ordem ou ausentes no catálogo: esperado %v", want)
	}
}
