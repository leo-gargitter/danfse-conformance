package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR014RejectsItalicContent(t *testing.T) {
	r := ruleByID(t, "R-014")
	resources := strings.Join([]string{
		"<<",
		"/Font <<",
		"/F1 << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT >>",
		"/F2 << /Type /Font /Subtype /Type1 /BaseFont /ArialMT >>",
		"/F3 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif >>",
		"/F4 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Italic >>",
		">>",
		">>",
	}, " ")
	content := "BT /F4 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA) Tj ET"
	res := r.Evaluate(buildTestDoc(t, testPage{resources: resources, content: content}), nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "normal") {
		t.Errorf("evidência sem formato normal: %s", res.Evidence)
	}
}
