package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

const m6LocalTypographyResources = `<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >> /F2 << /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Arial /FontDescriptor << /FontFile2 99 0 R >> >> /F3 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif /FontDescriptor << /FontFile2 99 0 R >> >> /F4 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Bold /FontDescriptor << /FontFile2 99 0 R >> >> >> >>`

func m6LocalTypographyContent(parts ...string) string {
	return strings.Join(parts, "\n")
}

func TestLocalM6R012Typography(t *testing.T) {
	r := ruleByID(t, "R-012")
	title := "BT /F1 7 Tf 20 810 Td (IDENTIFICACAO) Tj ET"
	base := m6LocalTypographyContent(
		title,
		"BT /F1 6 Tf 20 780 Td (CNPJ) Tj ET",
		"BT /F3 7 Tf 20 750 Td (Prestadora Ficticia Ltda) Tj ET",
	)
	ok := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: base})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	badSize := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F1 7 Tf 20 810", "/F1 8 Tf 20 810", 1)})
	assertStatus(t, r.Evaluate(badSize, nil), report.StatusFail)

	badFont := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F1 7 Tf 20 810", "/F2 7 Tf 20 810", 1)})
	assertStatus(t, r.Evaluate(badFont, nil), report.StatusFail)

	notBold := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F1 7 Tf 20 810", "/F2 7 Tf 20 810", 1)})
	res := r.Evaluate(notBold, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "negrito") {
		t.Errorf("evidência sem negrito: %s", res.Evidence)
	}

	lower := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "(IDENTIFICACAO)", "(Identificacao)", 1)})
	assertStatus(t, r.Evaluate(lower, nil), report.StatusFail)

	red := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "BT /F1 7 Tf 20 810", "1 0 0 rg BT /F1 7 Tf 20 810", 1)})
	res = r.Evaluate(red, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "cor preta") {
		t.Errorf("evidência sem preto: %s", res.Evidence)
	}

	none := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: "BT /F3 7 Tf 20 750 Td (Prestadora) Tj ET"})
	assertStatus(t, r.Evaluate(none, nil), report.StatusFail)
}

func TestLocalM6R013Typography(t *testing.T) {
	r := ruleByID(t, "R-013")
	base := m6LocalTypographyContent(
		"BT /F1 7 Tf 20 810 Td (IDENTIFICACAO) Tj ET",
		"BT /F1 6 Tf 20 780 Td (CNPJ) Tj ET",
		"BT /F1 7 Tf 20 750 Td (NUMERO DA NFS-E) Tj ET",
		"BT /F3 7 Tf 20 720 Td (Prestadora Ficticia Ltda) Tj ET",
	)
	ok := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: base})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	badSize := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F1 6 Tf 20 780", "/F1 7 Tf 20 780", 1)})
	assertStatus(t, r.Evaluate(badSize, nil), report.StatusFail)

	notBold := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F1 6 Tf 20 780", "/F2 6 Tf 20 780", 1)})
	res := r.Evaluate(notBold, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "negrito") {
		t.Errorf("evidência sem negrito: %s", res.Evidence)
	}

	badBlock212Size := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F1 7 Tf 20 750", "/F1 6 Tf 20 750", 1)})
	assertStatus(t, r.Evaluate(badBlock212Size, nil), report.StatusFail)

	badBlock212Case := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "(NUMERO DA NFS-E)", "(Numero da NFS-e)", 1)})
	assertStatus(t, r.Evaluate(badBlock212Case, nil), report.StatusFail)

	red := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "BT /F1 6 Tf 20 780", "1 0 0 rg BT /F1 6 Tf 20 780", 1)})
	res = r.Evaluate(red, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "cor preta") {
		t.Errorf("evidência sem preto: %s", res.Evidence)
	}

	none := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: "BT /F3 7 Tf 20 720 Td (Prestadora) Tj ET"})
	assertStatus(t, r.Evaluate(none, nil), report.StatusFail)
}

func TestLocalM6R014Typography(t *testing.T) {
	r := ruleByID(t, "R-014")
	base := m6LocalTypographyContent(
		"BT /F1 7 Tf 20 810 Td (IDENTIFICACAO) Tj ET",
		"BT /F1 6 Tf 20 780 Td (CNPJ) Tj ET",
		"BT /F3 7 Tf 20 750 Td (Prestadora Ficticia Ltda) Tj ET",
	)
	ok := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: base})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	badSize := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F3 7 Tf 20 750", "/F3 8 Tf 20 750", 1)})
	assertStatus(t, r.Evaluate(badSize, nil), report.StatusFail)

	badFont := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F3 7 Tf 20 750", "/F2 7 Tf 20 750", 1)})
	assertStatus(t, r.Evaluate(badFont, nil), report.StatusFail)

	bold := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "/F3 7 Tf 20 750", "/F4 7 Tf 20 750", 1)})
	res := r.Evaluate(bold, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "normal") {
		t.Errorf("evidência sem normal: %s", res.Evidence)
	}

	red := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: strings.Replace(base, "BT /F3 7 Tf 20 750", "1 0 0 rg BT /F3 7 Tf 20 750", 1)})
	res = r.Evaluate(red, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "cor preta") {
		t.Errorf("evidência sem preto: %s", res.Evidence)
	}

	none := buildTestDoc(t, testPage{resources: m6LocalTypographyResources, content: "BT /F1 7 Tf 20 810 Td (IDENTIFICACAO) Tj ET"})
	assertStatus(t, r.Evaluate(none, nil), report.StatusFail)
}
