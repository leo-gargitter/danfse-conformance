package rules

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

type testPage struct {
	mediaBox  string
	rotate    string
	resources string
	content   string
}

func buildTestDoc(t *testing.T, pages ...testPage) *pdf.Document {
	t.Helper()
	if len(pages) == 0 {
		t.Fatal("nenhuma página de teste")
	}
	type refs struct{ page, content int }
	pageRefs := make([]refs, len(pages))
	next := 3
	for i := range pages {
		pageRefs[i] = refs{page: next, content: next + 1}
		next += 2
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")

	kids := make([]string, len(pageRefs))
	for i, r := range pageRefs {
		kids[i] = fmt.Sprintf("%d 0 R", r.page)
	}
	fmt.Fprintf(&buf, "1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	fmt.Fprintf(&buf, "2 0 obj\n<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n",
		strings.Join(kids, " "), len(pageRefs))
	for i, p := range pages {
		r := pageRefs[i]
		mb := p.mediaBox
		if mb == "" {
			mb = "0 0 595 842"
		}
		rot := ""
		if p.rotate != "" {
			rot = " /Rotate " + p.rotate
		}
		res := p.resources
		if res == "" {
			res = defaultTestResources()
		}
		fmt.Fprintf(&buf, "%d 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [%s]%s /Resources %s /Contents %d 0 R >>\nendobj\n",
			r.page, mb, rot, res, r.content)
		fmt.Fprintf(&buf, "%d 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n",
			r.content, len(p.content), p.content)
	}
	buf.WriteString("trailer\n<< /Root 1 0 R >>\n%%EOF\n")
	doc, err := pdf.Parse(buf.Bytes())
	if err != nil {
		t.Fatalf("parse do PDF sintético: %v", err)
	}
	return doc
}

func defaultTestResources() string {
	return strings.Join([]string{
		"<<",
		"/Font <<",
		"/F1 << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F2 << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F3 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F4 << /Type /Font /Subtype /Type1 /BaseFont /MicrosoftSansSerif-Bold /FontDescriptor << /FontFile2 99 0 R >> >>",
		">>",
		">>",
	}, " ")
}

func validContent() string {
	return strings.Join([]string{
		"q",
		"0.95 g",
		"5 785 585 45 re f",
		"0.95 g",
		"5 495 300 18 re f",
		"0.95 g",
		"5 475 300 18 re f",
		"0.95 g",
		"5 295 300 18 re f",
		"Q",
		"1 w",
		"5 5 585 832 re S",
		"0.5 w",
		"5 400 m 590 400 l S",
		"BT /F1 9 Tf 20 810 Td (DANFSe v2.1) Tj ET",
		"BT /F1 9 Tf 20 798 Td (Documento Auxiliar da NFS-e) Tj ET",
		"BT /F1 7 Tf 20 505 Td (IDENTIFICACAO) Tj ET",
		"BT /F1 7 Tf 20 485 Td (EMITENTE DA NFS-E) Tj ET",
		"BT /F1 7 Tf 20 305 Td (VALOR LIQUIDO DA NFS-E + IBS/CBS) Tj ET",
		"BT /F1 6 Tf 20 465 Td (CNPJ/CPF:) Tj ET",
		"BT /F3 7 Tf 20 455 Td (62626262000113) Tj ET",
		"BT /F1 7 Tf 20 440 Td (CHAVE DE ACESSO:) Tj ET",
		"BT /F3 7 Tf 20 430 Td (35503082262626262000113000000000010326110000001035) Tj ET",
		"BT /F3 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA) Tj ET",
	}, "\n")
}

func ruleByID(t *testing.T, id string) Rule {
	t.Helper()
	for _, r := range Catalog() {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("regra %s não encontrada", id)
	return Rule{}
}

func assertStatus(t *testing.T, res report.RuleResult, want report.Status) {
	t.Helper()
	if res.Status != want {
		t.Fatalf("%s: status = %s, esperado %s (evidência: %s)", res.ID, res.Status, want, res.Evidence)
	}
	if want == report.StatusFail && strings.TrimSpace(res.Evidence) == "" {
		t.Fatalf("%s: falha sem evidência", res.ID)
	}
}

func TestR001PageCount(t *testing.T) {
	r := ruleByID(t, "R-001")
	ok := buildTestDoc(t, testPage{content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	bad := buildTestDoc(t,
		testPage{content: ""},
		testPage{content: ""},
	)
	res := r.Evaluate(bad, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "2") {
		t.Errorf("evidência sem contagem: %s", res.Evidence)
	}
}

func TestR002PortraitA4(t *testing.T) {
	r := ruleByID(t, "R-002")
	ok := buildTestDoc(t, testPage{mediaBox: "0 0 595 842", content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	a4pt := buildTestDoc(t, testPage{mediaBox: "0 0 595.28 841.89", content: validContent()})
	assertStatus(t, r.Evaluate(a4pt, nil), report.StatusPass)

	rotated := buildTestDoc(t, testPage{mediaBox: "0 0 842 595", rotate: "90", content: validContent()})
	assertStatus(t, r.Evaluate(rotated, nil), report.StatusPass)

	landscape := buildTestDoc(t, testPage{mediaBox: "0 0 842 595", content: validContent()})
	assertStatus(t, r.Evaluate(landscape, nil), report.StatusFail)

	small := buildTestDoc(t, testPage{mediaBox: "0 0 500 700", content: validContent()})
	assertStatus(t, r.Evaluate(small, nil), report.StatusFail)
}

func TestR003Margins(t *testing.T) {
	r := ruleByID(t, "R-003")
	ok := buildTestDoc(t, testPage{content: "20 g 5 5 585 832 re f"})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	bad := buildTestDoc(t, testPage{content: "20 g 20 20 555 802 re f"})
	res := r.Evaluate(bad, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "margem") {
		t.Errorf("evidência sem margem: %s", res.Evidence)
	}
}

func TestR004BorderAndDividers(t *testing.T) {
	r := ruleByID(t, "R-004")
	ok := buildTestDoc(t, testPage{content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	thickBorder := buildTestDoc(t, testPage{content: strings.Replace(validContent(), "1 w\n5 5 585 832 re S", "2 w\n5 5 585 832 re S", 1)})
	res := r.Evaluate(thickBorder, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "borda") {
		t.Errorf("evidência sem borda: %s", res.Evidence)
	}

	thickDivider := buildTestDoc(t, testPage{content: strings.Replace(validContent(), "0.5 w\n5 400 m 590 400 l S", "1 w\n5 400 m 590 400 l S", 1)})
	res = r.Evaluate(thickDivider, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "divisória") {
		t.Errorf("evidência sem divisória: %s", res.Evidence)
	}

	noBorder := buildTestDoc(t, testPage{content: "0.5 w 5 400 m 590 400 l S"})
	assertStatus(t, r.Evaluate(noBorder, nil), report.StatusFail)
}

func TestR005GrayBackgrounds(t *testing.T) {
	r := ruleByID(t, "R-005")
	ok := buildTestDoc(t, testPage{content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	noHeaderBG := buildTestDoc(t, testPage{content: strings.Replace(validContent(), "0.95 g\n5 785 585 45 re f\n", "", 1)})
	assertStatus(t, r.Evaluate(noHeaderBG, nil), report.StatusFail)

	noLabelBG := buildTestDoc(t, testPage{content: strings.Replace(validContent(), "0.95 g\n5 475 300 18 re f\n", "", 1)})
	assertStatus(t, r.Evaluate(noLabelBG, nil), report.StatusFail)

	noTitleBG := buildTestDoc(t, testPage{content: strings.Replace(validContent(), "0.95 g\n5 495 300 18 re f\n", "", 1)})
	assertStatus(t, r.Evaluate(noTitleBG, nil), report.StatusFail)
}

func TestCatalogHasChecksForM4ThroughM8(t *testing.T) {
	for _, id := range []string{
		"R-001", "R-002", "R-003", "R-004", "R-005",
		"R-006", "R-007", "R-008", "R-009", "R-010", "R-011",
		"R-012", "R-013", "R-014",
		"R-015", "R-016", "R-017",
		"R-018",
	} {
		r := ruleByID(t, id)
		if r.Check == nil {
			t.Errorf("%s sem função de checagem", id)
		}
	}
	for _, r := range Catalog() {
		if r.ID > "R-018" && r.Check != nil {
			t.Errorf("%s deveria ficar para marco posterior", r.ID)
		}
	}
}

func TestR012BlockTitleFonts(t *testing.T) {
	r := ruleByID(t, "R-012")
	ok := buildTestDoc(t, testPage{content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	wrongSize := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 7 Tf 20 505 Td (IDENTIFICACAO)", "BT /F1 6 Tf 20 505 Td (IDENTIFICACAO)", 1)})
	res := r.Evaluate(wrongSize, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "7 pt") {
		t.Errorf("evidência sem tamanho esperado: %s", res.Evidence)
	}

	notBold := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 7 Tf 20 505 Td (IDENTIFICACAO)", "BT /F2 7 Tf 20 505 Td (IDENTIFICACAO)", 1)})
	assertStatus(t, r.Evaluate(notBold, nil), report.StatusFail)

	wrongFont := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 7 Tf 20 505 Td (IDENTIFICACAO)", "BT /F4 7 Tf 20 505 Td (IDENTIFICACAO)", 1)})
	assertStatus(t, r.Evaluate(wrongFont, nil), report.StatusFail)

	notUpper := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 7 Tf 20 505 Td (IDENTIFICACAO)", "BT /F1 7 Tf 20 505 Td (Identificacao)", 1)})
	res = r.Evaluate(notUpper, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "caixa alta") {
		t.Errorf("evidência sem caixa alta: %s", res.Evidence)
	}

	wrongColor := buildTestDoc(t, testPage{content: "0 0 1 rg\n" + validContent()})
	assertStatus(t, r.Evaluate(wrongColor, nil), report.StatusFail)
}

func TestR013FieldLabelFonts(t *testing.T) {
	r := ruleByID(t, "R-013")
	ok := buildTestDoc(t, testPage{content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	wrongSize := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 6 Tf 20 465 Td (CNPJ/CPF:)", "BT /F1 7 Tf 20 465 Td (CNPJ/CPF:)", 1)})
	res := r.Evaluate(wrongSize, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "CNPJ/CPF") {
		t.Errorf("evidência sem label: %s", res.Evidence)
	}

	notBold := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 6 Tf 20 465 Td (CNPJ/CPF:)", "BT /F2 6 Tf 20 465 Td (CNPJ/CPF:)", 1)})
	assertStatus(t, r.Evaluate(notBold, nil), report.StatusFail)

	wrongFont := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 6 Tf 20 465 Td (CNPJ/CPF:)", "BT /F3 6 Tf 20 465 Td (CNPJ/CPF:)", 1)})
	assertStatus(t, r.Evaluate(wrongFont, nil), report.StatusFail)

	specialWrongSize := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 7 Tf 20 440 Td (CHAVE DE ACESSO:)", "BT /F1 6 Tf 20 440 Td (CHAVE DE ACESSO:)", 1)})
	assertStatus(t, r.Evaluate(specialWrongSize, nil), report.StatusFail)

	specialNotUpper := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F1 7 Tf 20 440 Td (CHAVE DE ACESSO:)", "BT /F1 7 Tf 20 440 Td (Chave de Acesso:)", 1)})
	res = r.Evaluate(specialNotUpper, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "2.1.2") {
		t.Errorf("evidência sem bloco 2.1.2: %s", res.Evidence)
	}

	wrongColor := buildTestDoc(t, testPage{content: "0 0 1 rg\n" + validContent()})
	assertStatus(t, r.Evaluate(wrongColor, nil), report.StatusFail)
}

func TestR014ContentFonts(t *testing.T) {
	r := ruleByID(t, "R-014")
	ok := buildTestDoc(t, testPage{content: validContent()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	wrongSize := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F3 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA)", "BT /F3 6 Tf 20 415 Td (PRESTADORA FICTICIA LTDA)", 1)})
	res := r.Evaluate(wrongSize, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "PRESTADORA") {
		t.Errorf("evidência sem conteúdo: %s", res.Evidence)
	}

	wrongFont := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F3 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA)", "BT /F2 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA)", 1)})
	res = r.Evaluate(wrongFont, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Microsoft Sans Serif") {
		t.Errorf("evidência sem fonte esperada: %s", res.Evidence)
	}

	boldContent := buildTestDoc(t, testPage{content: strings.Replace(validContent(),
		"BT /F3 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA)", "BT /F4 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA)", 1)})
	res = r.Evaluate(boldContent, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "normal") {
		t.Errorf("evidência sem formato normal: %s", res.Evidence)
	}

	wrongColor := buildTestDoc(t, testPage{content: "0 0 1 rg\n" + validContent()})
	assertStatus(t, r.Evaluate(wrongColor, nil), report.StatusFail)
}

func TestR014IgnoresQRComplementAndAcceptsMSSansSerif(t *testing.T) {
	r := ruleByID(t, "R-014")
	complement := strings.Join([]string{
		"BT /F3 6 Tf 250 760 Td (A autenticidade desta NFS-e pode ser verificada) Tj ET",
		"BT /F3 6 Tf 250 752 Td (pela leitura deste codigo QR ou pela consulta da) Tj ET",
		"BT /F3 6 Tf 250 744 Td (chave de acesso no portal nacional da NFS-e) Tj ET",
	}, "\n")
	withComplement := buildTestDoc(t, testPage{content: validContent() + "\n" + complement})
	assertStatus(t, r.Evaluate(withComplement, nil), report.StatusPass)

	msSansRes := strings.Join([]string{
		"<<",
		"/Font <<",
		"/F1 << /Type /Font /Subtype /Type1 /BaseFont /Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F2 << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >>",
		"/F3 << /Type /Font /Subtype /Type1 /BaseFont /MS#20Sans#20Serif /FontDescriptor << /FontFile2 99 0 R >> >>",
		">>",
		">>",
	}, " ")
	msSansContent := "BT /F3 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA) Tj ET"
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{resources: msSansRes, content: msSansContent}), nil), report.StatusPass)
}
