package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5AcceptanceRulesR006ToR011(t *testing.T) {
	for _, id := range []string{"R-006", "R-007", "R-008", "R-009", "R-010", "R-011"} {
		r := ruleByID(t, id)
		if r.Check == nil {
			t.Fatalf("%s sem função de checagem", id)
		}
		if r.Severity != report.SeverityError {
			t.Errorf("%s com severidade %s, esperado %s", id, r.Severity, report.SeverityError)
		}
		if r.Section == "" || r.Description == "" {
			t.Errorf("%s com metadados incompletos", id)
		}
	}
}
