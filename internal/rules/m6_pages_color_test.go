package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6AcceptsCMYKBlackAndChecksAllPages(t *testing.T) {
	cases := []struct {
		id      string
		content string
	}{
		{"R-012", "0 0 0 1 k\nBT /F1 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET"},
		{"R-013", "0 0 0 1 k\nBT /F1 6 Tf 20 700 Td (CNPJ:) Tj ET"},
		{"R-014", "0 0 0 1 k\nBT /F3 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET"},
	}
	for _, tc := range cases {
		r := ruleByID(t, tc.id)
		ok := buildTestDoc(t, testPage{resources: m6Resources(false), content: tc.content})
		assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)
	}
}

func TestM6DetectsViolationOnSecondPage(t *testing.T) {
	valid := map[string]string{
		"R-012": "BT /F1 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET",
		"R-013": "BT /F1 6 Tf 20 700 Td (CNPJ:) Tj ET",
		"R-014": "BT /F3 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET",
	}
	invalid := map[string]string{
		"R-012": "BT /F1 9 Tf 20 700 Td (IDENTIFICACAO) Tj ET",
		"R-013": "BT /F1 7 Tf 20 700 Td (CNPJ:) Tj ET",
		"R-014": "BT /F2 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET",
	}
	for id, good := range valid {
		r := ruleByID(t, id)
		doc := buildTestDoc(t,
			testPage{resources: m6Resources(false), content: good},
			testPage{resources: m6Resources(false), content: invalid[id]},
		)
		res := r.Evaluate(doc, nil)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "PRESTADORA") &&
			!strings.Contains(res.Evidence, "IDENTIFICACAO") &&
			!strings.Contains(res.Evidence, "CNPJ") {
			t.Errorf("%s: evidência sem o texto violador: %s", id, res.Evidence)
		}
	}
}
