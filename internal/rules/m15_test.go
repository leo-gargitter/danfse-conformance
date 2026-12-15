package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func m15XML(reg, atv string) []byte {
	var tags strings.Builder
	if reg != "" {
		tags.WriteString("<regApIBSCBSSN>" + reg + "</regApIBSCBSSN>")
	}
	serv := ""
	if atv != "" {
		serv = "<serv><cServ><cAtvSN>" + atv + "</cAtvSN></cServ></serv>"
	}
	return []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac>` +
		tags.String() + `</regTrib></prest>` + serv +
		`</infDPS></DPS></infNFSe></NFSe>`)
}

func m15Lines(extra ...string) []string {
	lines := append([]string{}, r015PassLines()...)
	return append(lines, extra...)
}

func TestM15PrestadorRegimeIBSNoSimples(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	base := buildTestDoc(t, testPage{content: linesContent(m15Lines())})

	// Ausente no XML: campo pode ser suprimido.
	assertStatus(t, r.Evaluate(base, m15XML("", "")), report.StatusPass)

	// Presente no XML: label obrigatório no bloco Prestador.
	res := r.Evaluate(base, m15XML("1", ""))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Prestador") || !strings.Contains(res.Evidence, "Regime de Apuração") {
		t.Errorf("evidência sem campo de regime do Prestador: %s", res.Evidence)
	}

	withField := buildTestDoc(t, testPage{content: linesContent(m15Lines("REG. APUR. TRIBUTARIA PELO SN PARA IBS/CBS"))})
	assertStatus(t, r.Evaluate(withField, m15XML("1", "")), report.StatusPass)
}

func TestM15ServicoDescricaoAtividadeSimples(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	base := buildTestDoc(t, testPage{content: linesContent(m15Lines())})

	// Ausente no XML: campo pode ser suprimido.
	assertStatus(t, r.Evaluate(base, m15XML("", "")), report.StatusPass)

	// Presente no XML: label obrigatório no bloco Serviço.
	res := r.Evaluate(base, m15XML("", "07"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Serviço") || !strings.Contains(res.Evidence, "Atividade do Simples") {
		t.Errorf("evidência sem campo de atividade do Serviço: %s", res.Evidence)
	}

	for _, label := range []string{
		"CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
		"DESCRICAO DO CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
	} {
		withField := buildTestDoc(t, testPage{content: linesContent(m15Lines(label))})
		assertStatus(t, r.Evaluate(withField, m15XML("", "07")), report.StatusPass)
	}
}

func TestM15NT102IgnoraCamposDoSimplesNoPrestadorServico(t *testing.T) {
	r := ruleForNT(t, Version102, "R-015")
	base := buildTestDoc(t, testPage{content: linesContent(m15Lines())})
	assertStatus(t, r.Evaluate(base, m15XML("1", "07")), report.StatusPass)

	// XML com tags não deve introduzir exigência no perfil 1.02.
	r17 := ruleForNT(t, Version102, "R-017")
	xmlData := m15XML("1", "07")
	doc := buildTestDoc(t, testPage{content: linesContent([]string{"SEM DESCRICOES SIMPLES"})})
	assertStatus(t, r17.Evaluate(doc, xmlData), report.StatusPass)
}

func TestM15R017ConfereRegimeIBSNoSimples(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	cases := []struct {
		code string
		desc string
	}{
		{"1", "IBS e CBS apurados pelo SN"},
		{"2", "CBS apurada pelo SN e IBS apurado pelo regime regular"},
		{"3", "IBS e CBS apurados pelo regime regular"},
	}
	for _, tc := range cases {
		xmlData := m15XML(tc.code, "")
		ok := buildTestDoc(t, testPage{content: linesContent([]string{tc.desc})})
		assertStatus(t, r.Evaluate(ok, xmlData), report.StatusPass)

		bad := buildTestDoc(t, testPage{content: linesContent([]string{"DESCRICAO DIVERGENTE"})})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "regApIBSCBSSN") {
			t.Errorf("evidência sem regApIBSCBSSN: %s", res.Evidence)
		}
	}
}

func TestM15R017ConfereDescricaoAtividadeSimples(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	cases := []struct {
		code string
		desc string
	}{
		{"07", "Prestacao de servicos, cessao de direitos, de uso ou de espaco com incidencia do ISS, tributados exclusivamente pelo Anexo III"},
		{"08", "Prestacao de servicos contabeis autorizados a pagar o ISS em valor fixo em guia do Municipio - Anexo III"},
		{"09", "Prestacao de servicos - Sujeitos ao Fator R - Anexo III ou V"},
		{"10", "Prestacao de servicos de transporte municipal rodoviario, metroviario, ferroviario e aquaviario de passageiros relacionados no subitem 16.01 da lista anexa a LC 116/2003 - Anexo III"},
		{"11", "Locacao de bens moveis e operacoes com servicos, bens imateriais e direitos, inclusive com bens imoveis, sem incidencia de ISS - Anexo III"},
		{"12", "Prestacao de servicos da area da construcao civil relacionados nos subitens 7.02 e 7.05 da lista anexa a LC 116/2003 - Anexo III"},
		{"13", "Prestacao de servicos da area da construcao civil relacionados nos subitens 7.02 e 7.05 da lista anexa a LC 116/2003 - Anexo IV"},
		{"14", "Prestacao de servicos - Anexo IV"},
		{"90", "Operacoes nao tributadas"},
	}
	for _, tc := range cases {
		xmlData := m15XML("", tc.code)
		ok := buildTestDoc(t, testPage{content: linesContent([]string{tc.desc})})
		assertStatus(t, r.Evaluate(ok, xmlData), report.StatusPass)

		bad := buildTestDoc(t, testPage{content: linesContent([]string{"DESCRICAO DIVERGENTE"})})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "cAtvSN") {
			t.Errorf("código %s: evidência sem cAtvSN: %s", tc.code, res.Evidence)
		}
	}
}

func TestM15CatalogDescreveCampos(t *testing.T) {
	r15 := ruleForNT(t, Version103, "R-015")
	for _, want := range []string{"regApIBSCBSSN", "cAtvSN", "2.1.3", "2.1.7"} {
		if !strings.Contains(r15.Description, want) {
			t.Errorf("descrição de R-015 em 1.03 sem %q: %s", want, r15.Description)
		}
	}
	r17 := ruleForNT(t, Version103, "R-017")
	for _, want := range []string{"regApIBSCBSSN", "cAtvSN"} {
		if !strings.Contains(r17.Description, want) {
			t.Errorf("descrição de R-017 em 1.03 sem %q: %s", want, r17.Description)
		}
	}
}

func TestM15TagsVaziasPermitemSupressao(t *testing.T) {
	r15 := ruleForNT(t, Version103, "R-015")
	base := buildTestDoc(t, testPage{content: linesContent(m15Lines())})
	xmlData := []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac><regApIBSCBSSN>  </regApIBSCBSSN></regTrib></prest><serv><cServ><cAtvSN></cAtvSN></cServ></serv></infDPS></DPS></infNFSe></NFSe>`)
	assertStatus(t, r15.Evaluate(base, xmlData), report.StatusPass)

	r17 := ruleForNT(t, Version103, "R-017")
	assertStatus(t, r17.Evaluate(base, xmlData), report.StatusPass)
}
