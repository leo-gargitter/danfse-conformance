package rules

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func linesContent(lines []string) string {
	var b strings.Builder
	y := 800
	for _, line := range lines {
		escaped := strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)").Replace(line)
		b.WriteString("BT /F1 7 Tf 20 ")
		b.WriteString(strconv.Itoa(y))
		b.WriteString(" Td (")
		b.WriteString(escaped)
		b.WriteString(") Tj ET\n")
		y -= 12
	}
	return b.String()
}

func homologacaoXML(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../fixtures/homologacao.xml")
	if err != nil {
		t.Fatalf("lendo fixture homologacao.xml: %v", err)
	}
	return data
}

func r015PassLines() []string {
	return []string{
		"IDENTIFICACAO",
		"CHAVE DE ACESSO",
		"NFS-E NUMERO",
		"COMPETENCIA",
		"DATA",
		"PRESTADOR DE SERVICOS",
		"CNPJ",
		"NOME",
		"TOMADOR DE SERVICOS",
		"CNPJ",
		"NOME",
		"DESTINATARIO",
		"CNPJ",
		"NOME",
		"INTERMEDIARIO",
		"CNPJ",
		"NOME",
		"SERVICO",
		"DESCRICAO",
		"CODIGO DE TRIBUTACAO NACIONAL",
		"NBS",
		"ISSQN",
		"BASE DE CALCULO",
		"ALIQUOTA",
		"VALOR DO ISSQN",
		"TOTAL DE AJUSTES (DEDUCOES/REDUCOES)",
		"TRIBUTOS FEDERAIS",
		"PIS",
		"COFINS",
		"IRRF",
		"CONTRIBUICOES SOCIAIS - RETIDAS",
		"PIS - DEBITO APURACAO PROPRIA",
		"COFINS - DEBITO APURACAO PROPRIA",
		"IBS/CBS",
		"IBS",
		"CBS",
		"TOTAIS",
		"VALOR DO SERVICO",
		"VALOR LIQUIDO",
		"INFORMACOES COMPLEMENTARES",
		"TOTAIS APROXIMADOS DOS TRIBUTOS cfe. Lei 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 0,00; Municipais: R$ 10,00",
	}
}

func TestR015RequiredFields(t *testing.T) {
	r := ruleByID(t, "R-015")
	xmlData := homologacaoXML(t)

	ok := buildTestDoc(t, testPage{content: linesContent(r015PassLines())})
	res := r.Evaluate(ok, xmlData)
	assertStatus(t, res, report.StatusPass)

	var withoutChave []string
	for _, line := range r015PassLines() {
		if line == "CHAVE DE ACESSO" {
			continue
		}
		withoutChave = append(withoutChave, line)
	}
	bad := buildTestDoc(t, testPage{content: linesContent(withoutChave)})
	res = r.Evaluate(bad, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Chave de acesso") {
		t.Errorf("evidência sem campo ausente: %s", res.Evidence)
	}

	// Sem destinatário/intermediário no XML, esses blocos podem ser suprimidos.
	minimalXML := []byte(`<NFSe><infNFSe><emit><CNPJ>1</CNPJ></emit><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest></infDPS></DPS></infNFSe></NFSe>`)
	var onlyRequired []string
	for _, line := range r015PassLines() {
		switch line {
		case "DESTINATARIO", "INTERMEDIARIO":
			continue
		}
		onlyRequired = append(onlyRequired, line)
	}
	optDoc := buildTestDoc(t, testPage{content: linesContent(onlyRequired)})
	assertStatus(t, r.Evaluate(optDoc, minimalXML), report.StatusPass)
}

func TestR016Suppressions(t *testing.T) {
	r := ruleByID(t, "R-016")
	noOptionalXML := []byte(`<NFSe><infNFSe><emit><CNPJ>1</CNPJ></emit><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest></infDPS></DPS></infNFSe></NFSe>`)

	okLines := []string{
		"DESTINATARIO",
		"NAO INFORMADO",
		"INTERMEDIARIO",
		"NAO INFORMADO",
	}
	ok := buildTestDoc(t, testPage{content: linesContent(okLines)})
	assertStatus(t, r.Evaluate(ok, noOptionalXML), report.StatusPass)

	withCanhoto := buildTestDoc(t, testPage{content: linesContent(append(append([]string{}, okLines...), "CANHOTO"))})
	assertStatus(t, r.Evaluate(withCanhoto, noOptionalXML), report.StatusPass)

	missingSubstitution := buildTestDoc(t, testPage{content: linesContent([]string{
		"DESTINATARIO",
		"INTERMEDIARIO",
		"NAO INFORMADO",
	})})
	res := r.Evaluate(missingSubstitution, noOptionalXML)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Destinatário") {
		t.Errorf("evidência sem bloco suprimido: %s", res.Evidence)
	}

	withIntermXML := []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest></infDPS></DPS><interm><CNPJ>73737373000113</CNPJ><xNome>INTERMEDIARIA FICTICIA LTDA</xNome></interm></infNFSe></NFSe>`)
	withoutInterm := buildTestDoc(t, testPage{content: linesContent([]string{
		"DESTINATARIO",
		"NAO INFORMADO",
	})})
	res = r.Evaluate(withoutInterm, withIntermXML)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Intermediário") {
		t.Errorf("evidência sem bloco obrigatório: %s", res.Evidence)
	}

	complete := buildTestDoc(t, testPage{content: linesContent([]string{
		"DESTINATARIO",
		"NAO INFORMADO",
		"INTERMEDIARIO",
		"CNPJ 73.737.373/0001-13",
		"NOME INTERMEDIARIA FICTICIA LTDA",
	})})
	assertStatus(t, r.Evaluate(complete, withIntermXML), report.StatusPass)
}

func r017PassLines() []string {
	return []string{
		"CNPJ 62.626.262/0001-13",
		"CNPJ 51.515.151/0001-13",
		"CNPJ 84.848.484/0001-13",
		"CNPJ 73.737.373/0001-13",
		"CNPJ 12.ABC.345/01DE-35",
		"nNFSe 103",
		"nDFSe 900103",
		"nDPS 103",
		"serie 00001",
		"R$ 1.900,00",
		"R$ 8.000,00",
		"R$ 8.975,00",
		"R$ 160,00",
		"R$ 150,00",
		"R$ 9.750,00",
		"R$ 400,00",
		"R$ 9.839,76",
		"R$ 2.300,00",
		"R$ 1.025,00",
		"R$ 8,98",
		"R$ 0,00",
		"R$ 80,78",
		"R$ 10.000,00",
		"R$ 100,00",
		"R$ 2.000,00",
		"R$ 1.500,00",
		"R$ 1.200,00",
		"R$ 65,00",
		"R$ 300,00",
		"2,00%",
		"0,65%",
		"3,00%",
		"0,10%",
		"0,90%",
		"25/11/2026",
		"20/11/2026",
		"21/11/2026",
	}
}

func TestR017ValuesMatchXML(t *testing.T) {
	r := ruleByID(t, "R-017")
	xmlData := homologacaoXML(t)

	ok := buildTestDoc(t, testPage{content: linesContent(r017PassLines())})
	res := r.Evaluate(ok, xmlData)
	assertStatus(t, res, report.StatusPass)

	var missingTotal []string
	for _, line := range r017PassLines() {
		if line == "R$ 9.839,76" {
			continue
		}
		missingTotal = append(missingTotal, line)
	}
	bad := buildTestDoc(t, testPage{content: linesContent(missingTotal)})
	res = r.Evaluate(bad, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vTotNF") {
		t.Errorf("evidência sem valor divergente: %s", res.Evidence)
	}

	inventedCNPJ := buildTestDoc(t, testPage{content: linesContent(append(r017PassLines(), "CNPJ 99.999.999/9999-99"))})
	res = r.Evaluate(inventedCNPJ, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "não consta no XML") {
		t.Errorf("evidência sem identificador inventado: %s", res.Evidence)
	}

	inventedDate := buildTestDoc(t, testPage{content: linesContent(append(r017PassLines(), "01/01/2000"))})
	res = r.Evaluate(inventedDate, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "data impressa") {
		t.Errorf("evidência sem data inventada: %s", res.Evidence)
	}

	noXML := buildTestDoc(t, testPage{content: linesContent(r017PassLines())})
	assertStatus(t, r.Evaluate(noXML, nil), report.StatusFail)
}

func TestCatalogHasChecksForM7(t *testing.T) {
	for _, id := range []string{"R-015", "R-016", "R-017"} {
		r := ruleByID(t, id)
		if r.Check == nil {
			t.Errorf("%s sem função de checagem", id)
		}
	}
}
