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
		"/F1 << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F2 << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F3 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F4 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Italic /FontDescriptor << /FontFile2 99 0 R >> >>",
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
