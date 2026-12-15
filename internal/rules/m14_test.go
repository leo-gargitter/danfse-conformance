package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func m14ReplaceXML(xml string, replacements ...string) []byte {
	out := xml
	for i := 0; i+1 < len(replacements); i += 2 {
		out = strings.ReplaceAll(out, replacements[i], replacements[i+1])
	}
	return []byte(out)
}

func m14RemoveLine(lines []string, substr string) []string {
	var out []string
	for _, l := range lines {
		if !strings.Contains(l, substr) {
			out = append(out, l)
		}
	}
	return out
}

func TestM14R015LabelsISSQNFederal(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	xmlData := homologacaoXML(t)
	base := r015PassLines()
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(base)}), xmlData), report.StatusPass)

	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(m14RemoveLine(base, "TOTAL DE AJUSTES"))}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Total de Ajustes") {
		t.Errorf("evidência sem Total de Ajustes: %s", res.Evidence)
	}

	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(m14RemoveLine(base, "CONTRIBUICOES SOCIAIS - RETIDAS"))}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Contribuições Sociais") {
		t.Errorf("evidência sem Contribuições Sociais: %s", res.Evidence)
	}
}

func TestM14R015OperacaoNaoSujeita(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	xmlData := m14ReplaceXML(string(homologacaoXML(t)), "<tribISSQN>1</tribISSQN>", "<tribISSQN>4</tribISSQN>")
	base := m14RemoveLine(r015PassLines(), "TOTAL DE AJUSTES")
	base = m14RemoveLine(base, "BASE DE CALCULO")
	base = m14RemoveLine(base, "ALIQUOTA")
	base = m14RemoveLine(base, "VALOR DO ISSQN")
	without := buildTestDoc(t, testPage{content: linesContent(base)})
	res := r.Evaluate(without, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(normalizeText(res.Evidence), "OPERACAO NAO SUJEITA AO ISSQN") {
		t.Errorf("evidência sem texto de não sujeição: %s", res.Evidence)
	}
	with := buildTestDoc(t, testPage{content: linesContent(append(base, "TRIBUTACAO MUNICIPAL (ISSQN) - OPERACAO NAO SUJEITA AO ISSQN"))})
	assertStatus(t, r.Evaluate(with, xmlData), report.StatusPass)
}

func TestM14R015PisCofinsCompetencia(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	base := r015PassLines()

	xml2027 := m14ReplaceXML(string(homologacaoXML(t)), "<dCompet>2026-11-25</dCompet>", "<dCompet>2027-01-10</dCompet>")
	withLines := buildTestDoc(t, testPage{content: linesContent(base)})
	res := r.Evaluate(withLines, xml2027)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "posterior a 2026") {
		t.Errorf("evidência sem restrição de competência: %s", res.Evidence)
	}
	suppressed := m14RemoveLine(base, "PIS - DEBITO APURACAO PROPRIA")
	suppressed = m14RemoveLine(suppressed, "COFINS - DEBITO APURACAO PROPRIA")
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(suppressed)}), xml2027), report.StatusPass)

	xml2026 := m14ReplaceXML(string(homologacaoXML(t)), "<dCompet>2026-11-25</dCompet>", "<dCompet>2026-12-31</dCompet>")
	missing := m14RemoveLine(base, "PIS - DEBITO APURACAO PROPRIA")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(missing)}), xml2026)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "PIS - Débito Apuração Própria") {
		t.Errorf("evidência sem PIS apuração própria: %s", res.Evidence)
	}
}

func TestM14R015InformacoesComplementaresOrdemEImovel(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	xmlData := m14ReplaceXML(string(homologacaoXML(t)),
		"<IBSCBS>\n          <indFinal>0</indFinal>",
		"<IBSCBS><imovel><gUnidImob><cCIB>123456</cCIB><CEP>01001000</CEP><inscImobFisc>98765</inscImobFisc></gUnidImob></imovel>\n          <indFinal>0</indFinal>")

	base := m14RemoveLine(r015PassLines(), "TOTAIS APROXIMADOS DOS TRIBUTOS")
	ordered := append([]string{}, base...)
	ordered = append(ordered,
		"INFORMACOES COMPLEMENTARES",
		"Inf. Imóvel - CIB: 123456",
		"Inf. Imóvel - CEP: 01001000",
		"Insc. Imob.: 98765",
		"Alíquota no Simples Nacional: 6,00%",
	)
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(ordered)}), xmlData), report.StatusPass)

	outOfOrder := append([]string{}, base...)
	outOfOrder = append(outOfOrder,
		"Insc. Imob.: 98765",
		"Inf. Imóvel - CIB: 123456",
		"Inf. Imóvel - CEP: 01001000",
		"Alíquota no Simples Nacional: 6,00%",
	)
	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(outOfOrder)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "ordem fixa") {
		t.Errorf("evidência sem ordem fixa: %s", res.Evidence)
	}

	noImovelLabels := append([]string{}, base...)
	noImovelLabels = append(noImovelLabels, "Alíquota no Simples Nacional: 6,00%")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(noImovelLabels)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Inf. Imóvel - CIB") {
		t.Errorf("evidência sem Inf. Imóvel - CIB: %s", res.Evidence)
	}

	noTotals := append([]string{}, base...)
	noTotals = append(noTotals, "Inf. Imóvel - CIB: 123456", "Inf. Imóvel - CEP: 01001000", "Insc. Imob.: 98765")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(noTotals)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Totais Aproximados") {
		t.Errorf("evidência sem totais aproximados: %s", res.Evidence)
	}
}

func TestM14R017ValoresAgregadosESinal(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	xmlData := homologacaoXML(t)
	base := r017PassLines()
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(base)}), xmlData), report.StatusPass)

	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(m14RemoveLine(base, "R$ 2.300,00"))}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Total de Ajustes") {
		t.Errorf("evidência sem Total de Ajustes: %s", res.Evidence)
	}

	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(m14RemoveLine(base, "R$ 1.025,00"))}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Ajustes da Base de Cálculo") {
		t.Errorf("evidência sem Ajustes da Base de Cálculo: %s", res.Evidence)
	}

	withNegative := append([]string{}, base...)
	withNegative = append(withNegative, "AJUSTES DA BASE DE CALCULO", "-R$ 1.025,00")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(withNegative)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(normalizeText(res.Evidence), "SINAL ALGEBRICO") {
		t.Errorf("evidência sem sinal algébrico: %s", res.Evidence)
	}
	withPositive := append([]string{}, base...)
	withPositive = append(withPositive, "AJUSTES DA BASE DE CALCULO", "R$ 1.025,00")
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(withPositive)}), xmlData), report.StatusPass)
}

func TestM14R017ContribuicoesRetidasSomadas(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	xmlData := []byte(`<NFSe><infNFSe><DPS><infDPS>
<valores><trib><tribFed><piscofins><vPis>65.00</vPis><vCofins>300.00</vCofins><tpRetPisCofins>1</tpRetPisCofins></piscofins><vRetCSLL>30.00</vRetCSLL></tribFed></trib></valores>
<IBSCBS><valores/></IBSCBS></infDPS></DPS></infNFSe></NFSe>`)
	lines := []string{"R$ 395,00", "R$ 30,00", "R$ 65,00", "R$ 300,00", "R$ 0,00"}
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(lines)}), xmlData), report.StatusPass)
	missingSum := []string{"R$ 30,00", "R$ 65,00", "R$ 300,00", "R$ 0,00"}
	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(missingSum)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "395,00") {
		t.Errorf("evidência sem soma das retidas: %s", res.Evidence)
	}
}

func TestM14R017ValorLiquidoSemIBSBCS(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	xmlData := []byte(`<NFSe><infNFSe><valores><vLiq>9750.00</vLiq></valores>
<DPS><infDPS><valores/></infDPS></DPS></infNFSe></NFSe>`)
	okLines := []string{"VALOR LIQUIDO DA NFS-E + IBS/CBS", "R$ 9.750,00"}
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(okLines)}), xmlData), report.StatusPass)
	badLines := []string{"VALOR LIQUIDO DA NFS-E + IBS/CBS", "R$ 9.839,76", "R$ 9.750,00"}
	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(badLines)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vLiq") {
		t.Errorf("evidência sem vLiq: %s", res.Evidence)
	}
}
