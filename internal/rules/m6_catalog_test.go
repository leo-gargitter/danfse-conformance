package rules

import "testing"

func TestM6RulesRegistered(t *testing.T) {
	want := map[string]string{
		"R-012": "2.4",
		"R-013": "2.4.2",
		"R-014": "2.4.3/2.4.4",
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
