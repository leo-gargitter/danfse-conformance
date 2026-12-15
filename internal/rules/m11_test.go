package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func ruleForNT(t *testing.T, v Version, id string) Rule {
	t.Helper()
	for _, r := range CatalogFor(v) {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("regra %s não encontrada no perfil %s", id, v)
	return Rule{}
}

func simplesXML(op string) []byte {
	return []byte(fmt.Sprintf(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>%s</opSimpNac></regTrib></prest></infDPS></DPS></infNFSe></NFSe>`, op))
}

func simplesLines() []string {
	return []string{
		"SIMPLES NACIONAL",
		"RECEITA BRUTA NO SIMPLES NACIONAL",
		"ALIQ. TOTAL DO IBS NO SIMPLES NACIONAL",
		"VALOR APURADO DO IBS NO SIMPLES NACIONAL",
		"ALIQ. DA CBS NO SIMPLES NACIONAL",
		"VALOR APURADO DA CBS NO SIMPLES NACIONAL",
	}
}

func TestM11SimplesNacionalBlockRequiredInNT103(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")

	suppressed := buildTestDoc(t, testPage{content: linesContent(r015PassLines())})
	assertStatus(t, r.Evaluate(suppressed, simplesXML("1")), report.StatusPass)

	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(r015PassLines())}), simplesXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Simples Nacional") {
		t.Errorf("evidência sem o bloco Simples Nacional: %s", res.Evidence)
	}

	withSimples := append(append([]string{}, r015PassLines()...), simplesLines()...)
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(withSimples)}), simplesXML("2")), report.StatusPass)

	partial := append(append([]string{}, r015PassLines()...), "SIMPLES NACIONAL", "RECEITA BRUTA NO SIMPLES NACIONAL")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(partial)}), simplesXML("1"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Simples Nacional") {
		t.Errorf("evidência sem campo ausente do Simples Nacional: %s", res.Evidence)
	}
}

func TestM11NT102DoesNotRequireSimplesNacional(t *testing.T) {
	r := ruleForNT(t, Version102, "R-015")
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(r015PassLines())}), simplesXML("2")), report.StatusPass)
}

func TestM11Suppression233WhenOpSimpNacIs1(t *testing.T) {
	r := ruleForNT(t, Version103, "R-016")
	base := []string{
		"DESTINATARIO",
		"NAO INFORMADO",
		"INTERMEDIARIO",
		"NAO INFORMADO",
	}

	noSimples := buildTestDoc(t, testPage{content: linesContent(base)})
	assertStatus(t, r.Evaluate(noSimples, simplesXML("1")), report.StatusPass)

	res := r.Evaluate(noSimples, simplesXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Simples Nacional") {
		t.Errorf("evidência sem bloco obrigatório: %s", res.Evidence)
	}

	withSimples := buildTestDoc(t, testPage{content: linesContent(append(base, "SIMPLES NACIONAL", "RECEITA BRUTA NO SIMPLES NACIONAL"))})
	assertStatus(t, r.Evaluate(withSimples, simplesXML("2")), report.StatusPass)
	assertStatus(t, r.Evaluate(withSimples, simplesXML("1")), report.StatusPass)

	r102 := ruleForNT(t, Version102, "R-016")
	assertStatus(t, r102.Evaluate(noSimples, simplesXML("2")), report.StatusPass)
}

func TestM11SimplesNacionalBlockTypographyAndBackground(t *testing.T) {
	r012 := ruleForNT(t, Version103, "R-012")
	okContent := "BT /F1 7 Tf 20 505 Td (SIMPLES NACIONAL) Tj ET"
	assertStatus(t, r012.Evaluate(buildTestDoc(t, testPage{content: okContent}), nil), report.StatusPass)
	badContent := "BT /F2 7 Tf 20 505 Td (SIMPLES NACIONAL) Tj ET"
	assertStatus(t, r012.Evaluate(buildTestDoc(t, testPage{content: badContent}), nil), report.StatusFail)

	r005 := ruleForNT(t, Version103, "R-005")
	withGray := validContent() + "\n0.95 g\n5 360 300 18 re f\nBT /F1 7 Tf 20 370 Td (SIMPLES NACIONAL) Tj ET"
	assertStatus(t, r005.Evaluate(buildTestDoc(t, testPage{content: withGray}), nil), report.StatusPass)
	withoutGray := validContent() + "\nBT /F1 7 Tf 20 370 Td (SIMPLES NACIONAL) Tj ET"
	res := r005.Evaluate(buildTestDoc(t, testPage{content: withoutGray}), nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "SIMPLES NACIONAL") {
		t.Errorf("evidência sem título do Simples Nacional: %s", res.Evidence)
	}
}

func TestM11R017ChecksSimplesNacionalValues(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	xmlData := []byte(`<NFSe><infNFSe><IBSCBS><valores>` +
		`<vReceitaBrutaSN>12345.67</vReceitaBrutaSN>` +
		`<pIBSSN>1.50</pIBSSN><vIBSSN>185.19</vIBSSN>` +
		`<pCBSSN>0.90</pCBSSN><vCBSSN>111.11</vCBSSN>` +
		`</valores></IBSCBS></infNFSe></NFSe>`)
	lines := []string{
		"R$ 12.345,67",
		"1,50%",
		"R$ 185,19",
		"0,90%",
		"R$ 111,11",
	}
	ok := buildTestDoc(t, testPage{content: linesContent(lines)})
	assertStatus(t, r.Evaluate(ok, xmlData), report.StatusPass)

	bad := buildTestDoc(t, testPage{content: linesContent(lines[:4])})
	res := r.Evaluate(bad, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vCBSSN") {
		t.Errorf("evidência sem valor divergente: %s", res.Evidence)
	}
}

func TestM11CatalogProfiles(t *testing.T) {
	if DefaultVersion != Version103 {
		t.Fatalf("DefaultVersion = %q", DefaultVersion)
	}
	r16 := ruleForNT(t, Version103, "R-016")
	if !strings.Contains(r16.Description, "2.3.3") {
		t.Errorf("descrição de R-016 em 1.03 sem 2.3.3: %s", r16.Description)
	}
	r15 := ruleForNT(t, Version103, "R-015")
	for _, want := range []string{"Simples Nacional", "2.1.11", "2.1.12", "2.1.13", "2.1.14"} {
		if !strings.Contains(r15.Description, want) {
			t.Errorf("descrição de R-015 em 1.03 sem %q: %s", want, r15.Description)
		}
	}
}

func TestM11R015AcceptsRenumberedValorTotalTitle(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	for _, title := range []string{"VALOR TOTAL DA NFS-E", "DADOS DO VALOR TOTAL DA NFS-E"} {
		lines := make([]string, 0, len(r015PassLines()))
		for _, line := range r015PassLines() {
			if line == "TOTAIS" {
				line = title
			}
			lines = append(lines, line)
		}
		doc := buildTestDoc(t, testPage{content: linesContent(lines)})
		assertStatus(t, r.Evaluate(doc, simplesXML("1")), report.StatusPass)
	}
}

func TestM11R017NT102IgnoresSimplesNacionalValues(t *testing.T) {
	xmlData := []byte(`<NFSe><infNFSe><IBSCBS><valores>` +
		`<vReceitaBrutaSN>12345.67</vReceitaBrutaSN>` +
		`<pIBSSN>1.50</pIBSSN><vIBSSN>185.19</vIBSSN>` +
		`<pCBSSN>0.90</pCBSSN><vCBSSN>111.11</vCBSSN>` +
		`</valores></IBSCBS></infNFSe></NFSe>`)
	doc := buildTestDoc(t, testPage{content: linesContent([]string{"SEM VALORES SIMPLES"})})
	assertStatus(t, ruleForNT(t, Version102, "R-017").Evaluate(doc, xmlData), report.StatusPass)
	res := ruleForNT(t, Version103, "R-017").Evaluate(doc, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vReceitaBrutaSN") && !strings.Contains(res.Evidence, "pIBSSN") {
		t.Errorf("evidência sem valor do Simples Nacional: %s", res.Evidence)
	}
}
