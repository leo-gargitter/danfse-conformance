package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5HeaderQRRulesRejectEmptyDocument(t *testing.T) {
	for _, id := range []string{"R-006", "R-007", "R-008", "R-009", "R-010", "R-011"} {
		r := ruleByID(t, id)
		res := r.Evaluate(nil, nil)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "PDF sem páginas") {
			t.Errorf("%s: evidência inesperada para documento nil: %s", id, res.Evidence)
		}
		empty := buildTestDoc(t, testPage{content: ""})
		empty.Pages = nil
		res = r.Evaluate(empty, nil)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "PDF sem páginas") {
			t.Errorf("%s: evidência inesperada para documento sem páginas: %s", id, res.Evidence)
		}
	}
}
