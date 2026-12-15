package rules

import "testing"

func TestM5RulesContiguousInCatalog(t *testing.T) {
	want := []string{"R-006", "R-007", "R-008", "R-009", "R-010", "R-011"}
	catalog := Catalog()
	for i, id := range want {
		idx := -1
		for j, r := range catalog {
			if r.ID == id {
				idx = j
				break
			}
		}
		if idx < 0 {
			t.Fatalf("%s ausente do catálogo", id)
		}
		if idx > 0 && catalog[idx-1].ID >= id {
			t.Errorf("%s fora de ordem no catálogo", id)
		}
		if i == 0 && idx == 0 {
			t.Errorf("catálogo não deve começar em %s", id)
		}
	}
}
