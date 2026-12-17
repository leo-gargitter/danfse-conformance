package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6TypographyRejectsNonBlackColor(t *testing.T) {
	cases := []struct {
		id      string
		content string
	}{
		{"R-012", "BT /F1 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET"},
		{"R-013", "BT /F1 6 Tf 20 700 Td (CNPJ:) Tj ET"},
		{"R-014", "BT /F3 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET"},
	}
	for _, tc := range cases {
		r := ruleByID(t, tc.id)
		bad := buildTestDoc(t, testPage{
			resources: m6Resources(false),
			content:   "0.2 0.2 0.2 rg\n" + tc.content,
		})
		res := r.Evaluate(bad, nil)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "cor preta") {
			t.Errorf("%s: evidência %q sem \"cor preta\"", tc.id, res.Evidence)
		}
	}
}

func TestR014RejectsObliqueContent(t *testing.T) {
	r := ruleByID(t, "R-014")
	obliqueRes := strings.Join([]string{
		"<<",
		"/Font <<",
		"/F2 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Oblique /FontDescriptor << /FontFile2 99 0 R >> >>",
		">>",
		">>",
	}, " ")
	bad := buildTestDoc(t, testPage{
		resources: obliqueRes,
		content:   "BT /F2 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET",
	})
	res := r.Evaluate(bad, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "normal") {
		t.Errorf("evidência %q sem \"normal\"", res.Evidence)
	}
}
