package rules

import "testing"

func TestM5RulesRegistered(t *testing.T) {
	want := map[string]string{
		"R-006": "2.4.3",
		"R-007": "2.4.3",
		"R-008": "2.4.3",
		"R-009": "2.4.3",
		"R-010": "2.4.3",
		"R-011": "2.1.1/2.4.5",
	}
	for _, r := range Catalog() {
		section, ok := want[r.ID]
		if !ok {
			continue
		}
		if r.Check == nil {
			t.Errorf("%s sem função de checagem", r.ID)
		}
		if r.Section != section {
			t.Errorf("%s seção %q, esperado %q", r.ID, r.Section, section)
		}
		delete(want, r.ID)
	}
	for id := range want {
		t.Errorf("regra %s ausente do catálogo", id)
	}
}
