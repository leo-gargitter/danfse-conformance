package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR011RejectsKeyPrintedOnlyInsideQRURL(t *testing.T) {
	r := ruleByID(t, "R-011")
	doc := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s%s) Tj ET", qrURLPrefix, testChave),
	})
	res := r.Evaluate(doc, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "bloco único") {
		t.Errorf("evidência sem bloco único: %s", res.Evidence)
	}
}

func TestR011RejectsKeyWithWrongDigits(t *testing.T) {
	r := ruleByID(t, "R-011")
	wrong := strings.Repeat("9", 50)
	doc := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (Chave de Acesso: %s) Tj ET", wrong),
	})
	res := r.Evaluate(doc, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "diverge") {
		t.Errorf("evidência sem divergência: %s", res.Evidence)
	}
}
