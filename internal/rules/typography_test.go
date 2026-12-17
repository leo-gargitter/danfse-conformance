package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func m6Resources(italicMS bool) string {
	if italicMS {
		return strings.Join([]string{
			"<<",
			"/Font <<",
			"/F1 << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
			"/F2 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Italic /FontDescriptor << /FontFile2 99 0 R >> >>",
			">>",
			">>",
		}, " ")
	}
	return strings.Join([]string{
		"<<",
		"/Font <<",
		"/F1 << /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F2 << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F3 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif /FontDescriptor << /FontFile2 99 0 R >> >>",
		">>",
		">>",
	}, " ")
}

func TestR012BlockTitleTypographyEdgeCases(t *testing.T) {
	r := ruleByID(t, "R-012")
	assertStatus(t, r.Evaluate(nil, nil), report.StatusFail)

	title := "BT /F1 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET"
	ok := buildTestDoc(t, testPage{resources: m6Resources(false), content: title})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	notUpper := buildTestDoc(t, testPage{resources: m6Resources(false), content: "BT /F1 7 Tf 20 700 Td (Identificacao) Tj ET"})
	res := r.Evaluate(notUpper, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "caixa alta") {
		t.Errorf("evidência sem caixa alta: %s", res.Evidence)
	}

	notBold := buildTestDoc(t, testPage{resources: m6Resources(false), content: "BT /F2 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET"})
	assertStatus(t, r.Evaluate(notBold, nil), report.StatusFail)

	wrongFont := buildTestDoc(t, tPage("BT /F3 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET"))
	res = r.Evaluate(wrongFont, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Arial") {
		t.Errorf("evidência sem Arial: %s", res.Evidence)
	}

	wrongSize := buildTestDoc(t, testPage{resources: m6Resources(false), content: "BT /F1 8 Tf 20 700 Td (IDENTIFICACAO) Tj ET"})
	res = r.Evaluate(wrongSize, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "7 pt") {
		t.Errorf("evidência sem 7 pt: %s", res.Evidence)
	}

	wrongColor := buildTestDoc(t, testPage{resources: m6Resources(false), content: "0 0 1 rg\n" + title})
	res = r.Evaluate(wrongColor, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "cor preta") {
		t.Errorf("evidência sem cor preta: %s", res.Evidence)
	}
}

func tPage(content string) testPage {
	return testPage{resources: m6Resources(false), content: content}
}

func TestR013FieldLabelTypographyEdgeCases(t *testing.T) {
	r := ruleByID(t, "R-013")
	assertStatus(t, r.Evaluate(nil, nil), report.StatusFail)

	okID := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F1 7 Tf 20 700 Td (DATA DE EMISSAO:) Tj ET"})
	assertStatus(t, r.Evaluate(okID, nil), report.StatusPass)

	idWrongSize := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F1 6 Tf 20 700 Td (DATA DE EMISSAO:) Tj ET"})
	res := r.Evaluate(idWrongSize, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "7 pt") {
		t.Errorf("evidência sem 7 pt: %s", res.Evidence)
	}

	idNotUpper := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F1 7 Tf 20 700 Td (Data de Emissao:) Tj ET"})
	res = r.Evaluate(idNotUpper, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "2.1.2") {
		t.Errorf("evidência sem bloco 2.1.2: %s", res.Evidence)
	}

	okLabel := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F1 6 Tf 20 700 Td (CNPJ:) Tj ET"})
	assertStatus(t, r.Evaluate(okLabel, nil), report.StatusPass)

	wrongLabelSize := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F1 7 Tf 20 700 Td (CNPJ:) Tj ET"})
	res = r.Evaluate(wrongLabelSize, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "6 pt") {
		t.Errorf("evidência sem 6 pt: %s", res.Evidence)
	}
}

func TestR014ContentTypographyEdgeCases(t *testing.T) {
	r := ruleByID(t, "R-014")
	assertStatus(t, r.Evaluate(nil, nil), report.StatusFail)

	ok := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F3 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET"})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	italic := buildTestDoc(t, testPage{resources: m6Resources(true),
		content: "BT /F2 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET"})
	res := r.Evaluate(italic, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "normal") {
		t.Errorf("evidência sem formato normal: %s", res.Evidence)
	}

	withQR := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F3 7 Tf 20 700 Td (PRESTADORA FICTICIA LTDA) Tj ET\n" +
			"BT /F3 6 Tf 20 680 Td (https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=x) Tj ET"})
	assertStatus(t, r.Evaluate(withQR, nil), report.StatusPass)
}

func TestR013Block212LabelTypography(t *testing.T) {
	r := ruleByID(t, "R-013")
	label := "BT /F1 7 Tf 20 700 Td (NUMERO DA NFS-E:) Tj ET"
	ok := buildTestDoc(t, testPage{resources: m6Resources(false), content: label})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	notBold := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F2 7 Tf 20 700 Td (NUMERO DA NFS-E:) Tj ET"})
	res := r.Evaluate(notBold, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "negrito") {
		t.Errorf("evidência sem negrito: %s", res.Evidence)
	}

	wrongFont := buildTestDoc(t, testPage{resources: m6Resources(false),
		content: "BT /F3 7 Tf 20 700 Td (NUMERO DA NFS-E:) Tj ET"})
	res = r.Evaluate(wrongFont, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Arial") {
		t.Errorf("evidência sem Arial: %s", res.Evidence)
	}
}
