package rules

import (
	"strconv"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR012AccentedAndColonBlockTitles(t *testing.T) {
	r := ruleByID(t, "R-012")
	content := strings.Join([]string{
		"BT /F1 7 Tf 20 760 Td (IDENTIFICA\xc7\xc3O:) Tj ET",
		"BT /F1 7 Tf 20 740 Td (SERVI\xc7O) Tj ET",
		"BT /F1 7 Tf 20 720 Td (VALOR L\xcdQUIDO DA NFS-E + IBS/CBS) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{resources: m6Resources(false), content: content})
	res := r.Evaluate(doc, nil)
	assertStatus(t, res, report.StatusPass)
	if !strings.Contains(res.Evidence, "3 título(s)") {
		t.Errorf("evidência %q não contou os três títulos", res.Evidence)
	}
}

func TestR013AccentedFieldLabels(t *testing.T) {
	r := ruleByID(t, "R-013")
	general := buildTestDoc(t, testPage{
		resources: m6Resources(false),
		content:   "BT /F1 6 Tf 20 700 Td (INSCRI\xc7\xc3O MUNICIPAL:) Tj ET",
	})
	assertStatus(t, r.Evaluate(general, nil), report.StatusPass)

	block212 := buildTestDoc(t, testPage{
		resources: m6Resources(false),
		content:   "BT /F1 7 Tf 20 700 Td (COMPET\xcaNCIA:) Tj ET",
	})
	assertStatus(t, r.Evaluate(block212, nil), report.StatusPass)

	lower := buildTestDoc(t, testPage{
		resources: m6Resources(false),
		content:   "BT /F1 7 Tf 20 700 Td (Compet\xeancia:) Tj ET",
	})
	res := r.Evaluate(lower, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "caixa alta") {
		t.Errorf("evidência %q sem \"caixa alta\"", res.Evidence)
	}
}

func TestR014IgnoresQRComplementText(t *testing.T) {
	r := ruleByID(t, "R-014")
	lines := []string{
		"A autenticidade desta NFS-e pode ser verificada",
		"pela leitura deste c\xf3digo QR ou pela consulta da",
		"chave de acesso no portal nacional da NFS-e",
	}
	content := []string{"BT /F3 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET"}
	for i, line := range lines {
		content = append(content, "BT /F3 6 Tf 20 "+strconv.Itoa(680-i*10)+" Td ("+line+") Tj ET")
	}
	doc := buildTestDoc(t, testPage{resources: m6Resources(false), content: strings.Join(content, "\n")})
	res := r.Evaluate(doc, nil)
	assertStatus(t, res, report.StatusPass)
}
