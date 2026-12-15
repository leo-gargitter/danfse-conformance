package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5RulesSeverityAndDescription(t *testing.T) {
	want := []string{"R-006", "R-007", "R-008", "R-009", "R-010", "R-011"}
	found := make(map[string]bool, len(want))
	for _, r := range Catalog() {
		if r.ID < "R-006" || r.ID > "R-011" {
			continue
		}
		found[r.ID] = true
		if r.Severity != report.SeverityError {
			t.Errorf("%s com severidade %q, esperado %q", r.ID, r.Severity, report.SeverityError)
		}
		if strings.TrimSpace(r.Description) == "" {
			t.Errorf("%s sem descrição", r.ID)
		}
		if r.Check == nil {
			t.Errorf("%s sem função de checagem", r.ID)
		}
	}
	for _, id := range want {
		if !found[id] {
			t.Errorf("regra %s ausente do catálogo", id)
		}
	}
}
