package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR013RejectsLabelWithoutArial(t *testing.T) {
	r := ruleByID(t, "R-013")
	resources := strings.Join([]string{
		"<<",
		"/Font <<",
		"/F1 << /Type /Font /Subtype /Type1 /BaseFont /Times-Bold /FontDescriptor << /FontFile2 99 0 R >> >>",
		">>",
		">>",
	}, " ")
	bad := buildTestDoc(t, testPage{
		resources: resources,
		content:   "BT /F1 6 Tf 20 700 Td (CNPJ:) Tj ET",
	})
	res := r.Evaluate(bad, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Arial") {
		t.Errorf("evidência %q sem \"Arial\"", res.Evidence)
	}
}
