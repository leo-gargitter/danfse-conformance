package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR011IgnoresWhiteAndOutsideMediaBoxText(t *testing.T) {
	r := ruleByID(t, "R-011")

	whiteOnly := buildTestDoc(t, testPage{
		content: fmt.Sprintf("1 1 1 rg\nBT /F1 7 Tf 20 700 Td (Chave: %s) Tj ET", testChave),
	})
	res := r.Evaluate(whiteOnly, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "branco") {
		t.Errorf("evidência sem texto branco ignorado: %s", res.Evidence)
	}

	outsideOnly := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 750 900 Td (%s) Tj ET", testChave),
	})
	res = r.Evaluate(outsideOnly, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "fora da MediaBox") {
		t.Errorf("evidência sem texto fora da MediaBox: %s", res.Evidence)
	}

	visibleWithOutside := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET\nBT /F1 7 Tf 750 900 Td (texto oculto) Tj ET", testChave),
	})
	res = r.Evaluate(visibleWithOutside, testXML("2"))
	assertStatus(t, res, report.StatusPass)
	if !strings.Contains(res.Evidence, "fora da MediaBox") {
		t.Errorf("evidência não reporta texto fora da MediaBox: %s", res.Evidence)
	}
}

func TestR017IgnoresWhiteAndOutsideMediaBoxText(t *testing.T) {
	r := ruleByID(t, "R-017")
	xmlData := homologacaoXML(t)

	var withoutTotal []string
	for _, line := range r017PassLines() {
		if line == "R$ 9.839,76" {
			continue
		}
		withoutTotal = append(withoutTotal, line)
	}

	whiteTotal := buildTestDoc(t, testPage{
		content: linesContent(withoutTotal) + "\n1 1 1 rg\nBT /F1 7 Tf 20 700 Td (R$ 9.839,76) Tj ET",
	})
	res := r.Evaluate(whiteTotal, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vTotNF") {
		t.Errorf("evidência sem valor divergente: %s", res.Evidence)
	}
	if !strings.Contains(res.Evidence, "branco") {
		t.Errorf("evidência sem texto branco ignorado: %s", res.Evidence)
	}

	outsideTotal := buildTestDoc(t, testPage{
		content: linesContent(withoutTotal) + "\nBT /F1 7 Tf 750 900 Td (R$ 9.839,76) Tj ET",
	})
	res = r.Evaluate(outsideTotal, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vTotNF") {
		t.Errorf("evidência sem valor divergente: %s", res.Evidence)
	}
	if !strings.Contains(res.Evidence, "fora da MediaBox") {
		t.Errorf("evidência sem texto fora da MediaBox: %s", res.Evidence)
	}

	hiddenBogus := buildTestDoc(t, testPage{
		content: linesContent(r017PassLines()) +
			"\n1 1 1 rg\nBT /F1 7 Tf 20 700 Td (CNPJ 99.999.999/9999-99) Tj ET" +
			"\n0 g\nBT /F1 7 Tf 750 900 Td (01/01/2000) Tj ET",
	})
	res = r.Evaluate(hiddenBogus, xmlData)
	assertStatus(t, res, report.StatusPass)
	if !strings.Contains(res.Evidence, "branco") || !strings.Contains(res.Evidence, "fora da MediaBox") {
		t.Errorf("evidência não reporta textos ocultos ignorados: %s", res.Evidence)
	}
}
