package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6RulesFailClosedWithoutTextRuns(t *testing.T) {
	for _, id := range []string{"R-012", "R-013", "R-014"} {
		t.Run(id, func(t *testing.T) {
			r := ruleByID(t, id)
			empty := buildTestDoc(t, testPage{content: "q Q"})
			res := r.Evaluate(empty, nil)
			assertStatus(t, res, report.StatusFail)
		})
	}
}
