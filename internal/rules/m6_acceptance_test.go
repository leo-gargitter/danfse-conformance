package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6AcceptanceRulesRegistered(t *testing.T) {
	want := map[string]bool{"R-012": false, "R-013": false, "R-014": false}
	for _, r := range Catalog() {
		if _, ok := want[r.ID]; !ok {
			continue
		}
		want[r.ID] = true
		if r.Check == nil {
			t.Errorf("%s sem função de checagem", r.ID)
			continue
		}
		res := r.Evaluate(nil, nil)
		if res.Status != report.StatusFail {
			t.Errorf("%s com PDF nulo: status = %s, esperado %s", r.ID, res.Status, report.StatusFail)
		}
		if res.Evidence == "" {
			t.Errorf("%s com PDF nulo: falha sem evidência", r.ID)
		}
	}
	for id, found := range want {
		if !found {
			t.Errorf("regra %s ausente do catálogo", id)
		}
	}
}
