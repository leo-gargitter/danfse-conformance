package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

const m6BaseResources = `<< /Font << /FT << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >> /FL << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >> /FLR << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >> /FC << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif /FontDescriptor << /FontFile2 99 0 R >> >> /FCB << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Bold /FontDescriptor << /FontFile2 99 0 R >> >> /FCW << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >> >> >>`

func m6ValidContent() string {
	return strings.Join([]string{
		"q",
		"0.95 g",
		"15 690 200 20 re f",
		"0.95 g",
		"15 640 200 20 re f",
		"Q",
		"BT /FT 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET",
		"BT /FL 6 Tf 20 680 Td (CNPJ/CPF) Tj ET",
		"BT /FL 6 Tf 150 680 Td (Nome/Nome Empresarial:) Tj ET",
		"BT /FL 7 Tf 20 650 Td (DATA DE EMISSAO) Tj ET",
		"BT /FC 7 Tf 20 620 Td (PRESTADORA FICTICIA LTDA) Tj ET",
		"BT /FC 7 Tf 20 600 Td (12345678000195) Tj ET",
	}, "\n")
}

func evalM6Res(t *testing.T, id, content, resources string) report.RuleResult {
	t.Helper()
	r := ruleByID(t, id)
	doc := buildTestDoc(t, testPage{content: content, resources: resources})
	return r.Evaluate(doc, nil)
}

func evalM6(t *testing.T, id, content string) report.RuleResult {
	t.Helper()
	return evalM6Res(t, id, content, m6BaseResources)
}

func TestR012BlockTitles(t *testing.T) {
	r := ruleByID(t, "R-012")
	if r.Check == nil {
		t.Fatal("R-012 sem função de checagem")
	}
	ok := evalM6(t, "R-012", m6ValidContent())
	assertStatus(t, ok, report.StatusPass)

	wrongSize := evalM6(t, "R-012", strings.Replace(m6ValidContent(), "/FT 7 Tf", "/FT 9 Tf", 1))
	assertStatus(t, wrongSize, report.StatusFail)

	notBoldRes := strings.Replace(m6BaseResources,
		"/FT << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/FT << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >>", 1)
	res := evalM6Res(t, "R-012", m6ValidContent(), notBoldRes)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "negrito") {
		t.Errorf("evidência sem negrito: %s", res.Evidence)
	}

	notArialRes := strings.Replace(m6BaseResources,
		"/FT << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/FT << /Type /Font /Subtype /Type1 /BaseFont /Times-Bold /FontDescriptor << /FontFile2 99 0 R >> >>", 1)
	res = evalM6Res(t, "R-012", m6ValidContent(), notArialRes)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Arial") {
		t.Errorf("evidência sem Arial: %s", res.Evidence)
	}

	lower := evalM6(t, "R-012", strings.Replace(m6ValidContent(), "(IDENTIFICACAO)", "(Identificacao)", 1))
	res = lower
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "caixa alta") {
		t.Errorf("evidência sem caixa alta: %s", res.Evidence)
	}

	none := evalM6(t, "R-012", "BT /FC 7 Tf 20 620 Td (VALOR) Tj ET")
	assertStatus(t, none, report.StatusFail)
}

func TestR013FieldLabels(t *testing.T) {
	r := ruleByID(t, "R-013")
	if r.Check == nil {
		t.Fatal("R-013 sem função de checagem")
	}
	ok := evalM6(t, "R-013", m6ValidContent())
	assertStatus(t, ok, report.StatusPass)

	wrongSize := evalM6(t, "R-013", strings.Replace(m6ValidContent(), "/FL 6 Tf 150 680", "/FL 7 Tf 150 680", 1))
	assertStatus(t, wrongSize, report.StatusFail)

	notBoldRes := strings.Replace(m6BaseResources,
		"/FL << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/FL << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >>", 1)
	res := evalM6Res(t, "R-013", m6ValidContent(), notBoldRes)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "negrito") {
		t.Errorf("evidência sem negrito: %s", res.Evidence)
	}

	none := evalM6(t, "R-013", "BT /FC 7 Tf 20 620 Td (12345678000195) Tj ET")
	assertStatus(t, none, report.StatusFail)
}

func TestR014ContentTypography(t *testing.T) {
	r := ruleByID(t, "R-014")
	if r.Check == nil {
		t.Fatal("R-014 sem função de checagem")
	}
	ok := evalM6(t, "R-014", m6ValidContent())
	assertStatus(t, ok, report.StatusPass)

	wrongSize := evalM6(t, "R-014", strings.Replace(m6ValidContent(), "/FC 7 Tf 20 620", "/FC 8 Tf 20 620", 1))
	assertStatus(t, wrongSize, report.StatusFail)

	bold := evalM6(t, "R-014", strings.Replace(m6ValidContent(), "/FC 7 Tf 20 620", "/FCB 7 Tf 20 620", 1))
	res := bold
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "normal") {
		t.Errorf("evidência sem normal: %s", res.Evidence)
	}

	wrongFont := evalM6(t, "R-014", strings.Replace(m6ValidContent(), "/FC 7 Tf 20 620", "/FCW 7 Tf 20 620", 1))
	res = wrongFont
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Microsoft Sans Serif") {
		t.Errorf("evidência sem Microsoft Sans Serif: %s", res.Evidence)
	}

	none := evalM6(t, "R-014", "BT /FT 7 Tf 20 700 Td (IDENTIFICACAO) Tj ET")
	assertStatus(t, none, report.StatusFail)
}
