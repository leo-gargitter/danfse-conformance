package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func m12SpecialXML() []byte {
	return []byte(`<NFSe><infNFSe><DPS><infDPS>
<tpAmb>2</tpAmb><serie>00001</serie><nDPS>103</nDPS>
<prest><CNPJ>62626262000113</CNPJ><xNome>FORNECEDORA LTDA</xNome><regTrib><opSimpNac>2</opSimpNac></regTrib></prest>
<toma><CNPJ>51515151000113</CNPJ><xNome>ADQUIRENTE LTDA</xNome></toma>
<indDest>1</indDest>
<dest><CNPJ>84848484000113</CNPJ><xNome>DESTINATARIO LTDA</xNome></dest>
<interm><CNPJ>73737373000113</CNPJ><xNome>INTERMEDIARIO LTDA</xNome></interm>
<serv><cServ><cTribNac>170101</cTribNac><cNBS>118062000</cNBS>
<xDescServ>Consultoria sobre reforma</xDescServ><cAtvSN>07</cAtvSN></cServ></serv>
<valores><vServPrest><vServ>10000.00</vServ></vServPrest>
<vDescCondIncond><vDescIncond>100.00</vDescIncond><vDescCond>50.00</vDescCond></vDescCondIncond>
<trib><tribFed><vRetIRRF>10.00</vRetIRRF><vRetCP>20.00</vRetCP><vRetCSLL>30.00</vRetCSLL>
<piscofins><vPis>65.00</vPis><vCofins>300.00</vCofins></piscofins></tribFed>
<totTrib><vTotTrib><vTotTribFed>100.00</vTotTribFed><vTotTribEst>0.00</vTotTribEst><vTotTribMun>10.00</vTotTribMun></vTotTrib></totTrib></trib></valores>
<IBSCBS><cIndOp>100301</cIndOp>
<valores><vBC>8975.00</vBC><vCalcAjusteBCIBSCBS>400.00</vCalcAjusteBCIBSCBS></valores>
<totCIBS><vTotNF>9839.76</vTotNF><gIBS><vIBSTot>8.98</vIBSTot></gIBS><gCBS><vCBS>80.78</vCBS></gCBS></totCIBS>
<imovel><gLocacao><dVencOrig>2026-12-10</dVencOrig><pCopropr>50.00</pCopropr>
<vTotOper>10000.00</vTotOper><vDescIncondTot>100.00</vDescIncondTot><vDescCondTot>50.00</vDescCondTot></gLocacao>
<gUnidImob><cCIB>123456</cCIB><inscImobFisc>98765</inscImobFisc></gUnidImob></imovel>
<bensMoveis><bemMovel><cNCMBemMovel>84713012</cNCMBemMovel><xNCMBemMovel>Notebook</xNCMBemMovel><qtdNCMBemMovel>2</qtdNCMBemMovel></bemMovel></bensMoveis>
<condominios><dVencOrig>2026-12-15</dVencOrig>
<gCobranca><tpCobranca>1</tpCobranca><xTpCobranca>Cota ordinaria</xTpCobranca><vCobranca>500.00</vCobranca></gCobranca>
<gDesconto><tpDesconto>1</tpDesconto><xTpDesconto>Pontualidade</xTpDesconto><vDesconto>10.00</vDesconto></gDesconto></condominios>
</IBSCBS>
</infDPS></DPS></infNFSe></NFSe>`)
}

func m12SpecialLines() []string {
	return []string{
		"DADOS DA NFS-E",
		"CHAVE DE ACESSO DA NFS-E",
		"NUMERO DA NFS-E",
		"COMPETENCIA DA NFS-E",
		"DATA E HORA DA EMISSAO DA NFS-E",
		"FORNECEDOR",
		"CNPJ / CPF / NIF",
		"NOME / NOME EMPRESARIAL",
		"ADQUIRENTE",
		"CNPJ / CPF / NIF",
		"NOME / NOME EMPRESARIAL",
		"DESTINATARIO DA OPERACAO",
		"CNPJ / CPF / NIF",
		"NOME / NOME EMPRESARIAL",
		"INTERMEDIARIO DA OPERACAO",
		"CNPJ / CPF / NIF",
		"NOME / NOME EMPRESARIAL",
		"OPERACAO / FORNECIMENTO",
		"CODIGO DE TRIBUTACAO NACIONAL",
		"CODIGO DA NBS",
		"LOCAL DA PRESTACAO / SIGLA UF / PAIS",
		"DESCRICAO DO CODIGO DE TRIBUTACAO NACIONAL",
		"DESCRICAO DA NBS",
		"CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
		"DESCRICAO DA OPERACAO",
		"IMOVEIS OBJETO DA OPERACAO",
		"CODIGO IBGE / MUNICIPIO / SIGLA UF",
		"PERCENTUAL DE COPROPRIEDADE",
		"VALOR TOTAL DA OPERACAO COM BEM IMOVEL",
		"VALOR TOTAL DO DESCONTO INCONDICIONADO",
		"VALOR TOTAL DO DESCONTO CONDICIONADO",
		"CIB(S) / ENDERECO(S)",
		"INSCRICAO(OES) IMOBILIARIA(S)",
		"BENS MOVEIS OBJETO DA OPERACAO",
		"CODIGO NCM DO(S) BEM(NS) MOVEL(IS)",
		"DESCRICAO DO(S) BEM(NS) MOVEL(IS)",
		"QUANTIDADE DO(S) BEM(NS) MOVEL(IS)",
		"OPERACOES DE CONDOMINIOS",
		"DATA DE VENCIMENTO ORIGINAL",
		"TIPO(S) DE COBRANCA",
		"DESCRICAO DO(S) TIPO(S) DE COBRANCA",
		"VALOR DA(S) COBRANCA(S)",
		"TIPO(S) DE DESCONTO",
		"DESCRICAO DO(S) TIPO(S) DE DESCONTO",
		"VALOR DO(S) DESCONTO(S)",
		"TRIBUTACAO FEDERAL (EXCETO CBS)",
		"PIS - DEBITO APURACAO PROPRIA",
		"COFINS - DEBITO APURACAO PROPRIA",
		"IRRF",
		"TRIBUTACAO IBS / CBS",
		"VALOR TOTAL APURADO - IBS",
		"VALOR TOTAL APURADO - CBS",
		"SIMPLES NACIONAL",
		"RECEITA BRUTA NO SIMPLES NACIONAL",
		"ALIQ. TOTAL DO IBS NO SIMPLES NACIONAL",
		"VALOR APURADO DO IBS NO SIMPLES NACIONAL",
		"ALIQ. DA CBS NO SIMPLES NACIONAL",
		"VALOR APURADO DA CBS NO SIMPLES NACIONAL",
		"VALOR TOTAL DA NFS-E",
		"VALOR DA OPER. / FORNECIMENTO",
		"DESCONTO INCONDICIONADO",
		"DESCONTO CONDICIONADO",
		"TOTAL DAS RETENCOES FEDERAIS",
		"VALOR LIQUIDO DA NFS-E",
		"TOTAL DO IBS/CBS",
		"VALOR LIQUIDO DA NFS-E + IBS/CBS",
		"INFORMACOES COMPLEMENTARES",
		"TOTAIS APROXIMADOS DOS TRIBUTOS cfe. Lei 12.741/2012: Federais: R$ 100,00; Estaduais: R$ 0,00; Municipais: R$ 10,00",
	}
}

func removeLine(lines []string, target string) []string {
	var out []string
	for _, l := range lines {
		if l != target {
			out = append(out, l)
		}
	}
	return out
}

func TestM12HeaderEspecial(t *testing.T) {
	r := ruleForNT(t, Version103, "R-006")
	xmlData := m12SpecialXML()
	content := strings.Join([]string{
		"1 0 0 rg",
		"BT /F1 9 Tf 20 805 Td (DANFSe Especial v1.0) Tj ET",
		"BT /F1 9 Tf 20 793 Td (Documento Auxiliar da NFS-e) Tj ET",
		"BT /F1 9 Tf 20 781 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET",
		"BT /F3 8 Tf 400 805 Td (Operacao Nao Sujeita ao ISSQN) Tj ET",
		"BT /F3 6 Tf 400 793 Td (Homologacao) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{content: content})
	assertStatus(t, r.Evaluate(doc, xmlData), report.StatusPass)

	wrongTitle := buildTestDoc(t, testPage{content: strings.Replace(content, "DANFSe Especial v1.0", "DANFSe v2.1", 1)})
	res := r.Evaluate(wrongTitle, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "DANFSe Especial v1.0") {
		t.Errorf("evidência sem título esperado: %s", res.Evidence)
	}

	wrongRight := buildTestDoc(t, testPage{content: strings.Replace(content, "BT /F3 8 Tf 400 805", "BT /F1 8 Tf 400 805", 1)})
	assertStatus(t, r.Evaluate(wrongRight, xmlData), report.StatusFail)

	wrongEnv := buildTestDoc(t, testPage{content: strings.Replace(content, "BT /F3 6 Tf 400 793", "BT /F3 7 Tf 400 793", 1)})
	assertStatus(t, r.Evaluate(wrongEnv, xmlData), report.StatusFail)

	noWarning := buildTestDoc(t, testPage{content: strings.Replace(content, "BT /F1 9 Tf 20 781 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET\n", "", 1)})
	assertStatus(t, r.Evaluate(noWarning, xmlData), report.StatusFail)
}

func TestM12TypographyEspecial(t *testing.T) {
	r12 := ruleForNT(t, Version103, "R-012")
	okTitle := buildTestDoc(t, testPage{content: "BT /F1 7 Tf 20 500 Td (OPERACAO / FORNECIMENTO) Tj ET"})
	assertStatus(t, r12.Evaluate(okTitle, m12SpecialXML()), report.StatusPass)
	badTitle := buildTestDoc(t, testPage{content: "BT /F2 7 Tf 20 500 Td (OPERACAO / FORNECIMENTO) Tj ET"})
	assertStatus(t, r12.Evaluate(badTitle, m12SpecialXML()), report.StatusFail)

	r13 := ruleForNT(t, Version103, "R-013")
	okLabel := buildTestDoc(t, testPage{content: "BT /F1 6 Tf 20 600 Td (CODIGO DA NBS) Tj ET"})
	assertStatus(t, r13.Evaluate(okLabel, m12SpecialXML()), report.StatusPass)
	badLabel := buildTestDoc(t, testPage{content: "BT /F2 6 Tf 20 600 Td (CODIGO DA NBS) Tj ET"})
	assertStatus(t, r13.Evaluate(badLabel, m12SpecialXML()), report.StatusFail)

	r14 := ruleForNT(t, Version103, "R-014")
	content := strings.Join([]string{
		"BT /F3 8 Tf 400 805 Td (Operacao Nao Sujeita ao ISSQN) Tj ET",
		"BT /F3 6 Tf 400 793 Td (Homologacao) Tj ET",
		"BT /F3 7 Tf 20 600 Td (Consultoria sobre reforma) Tj ET",
	}, "\n")
	assertStatus(t, r14.Evaluate(buildTestDoc(t, testPage{content: content}), m12SpecialXML()), report.StatusPass)
	badContent := buildTestDoc(t, testPage{content: strings.Replace(content, "BT /F3 7 Tf", "BT /F1 7 Tf", 1)})
	assertStatus(t, r14.Evaluate(badContent, m12SpecialXML()), report.StatusFail)
}

func TestM12LabelsComBarraEJuntocaoSaoReconhecidos(t *testing.T) {
	r13 := ruleForNT(t, Version103, "R-013")
	r14 := ruleForNT(t, Version103, "R-014")
	content := strings.Join([]string{
		"BT /F1 6 Tf 20 600 Td (NOME / NOME EMPRESARIAL) Tj ET",
		"BT /F1 6 Tf 20 580 Td (TOTAL DO IBS/CBS) Tj ET",
		"BT /F1 6 Tf 20 560 Td (VALOR LIQUIDO DA NFS-E + IBS/CBS) Tj ET",
		"BT /F3 7 Tf 200 600 Td (FORNECEDORA LTDA) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{content: content})
	assertStatus(t, r13.Evaluate(doc, m12SpecialXML()), report.StatusPass)
	res := r14.Evaluate(doc, m12SpecialXML())
	assertStatus(t, res, report.StatusPass)
	if strings.Contains(res.Evidence, "NOME / NOME EMPRESARIAL") {
		t.Errorf("label tratado como conteúdo: %s", res.Evidence)
	}
	badLabel := buildTestDoc(t, testPage{content: strings.Replace(content, "BT /F1 6 Tf 20 580", "BT /F2 6 Tf 20 580", 1)})
	assertStatus(t, r13.Evaluate(badLabel, m12SpecialXML()), report.StatusFail)
}

func TestM12CamposDaOperacaoFornecimento(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	xmlData := m12SpecialXML()
	ok := buildTestDoc(t, testPage{content: linesContent(m12SpecialLines())})
	res := r.Evaluate(ok, xmlData)
	assertStatus(t, res, report.StatusPass)

	for _, omitted := range []string{
		"CODIGO DA NBS",
		"CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
		"DESCRICAO DA OPERACAO",
	} {
		bad := buildTestDoc(t, testPage{content: linesContent(removeLine(m12SpecialLines(), omitted))})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "Operação / Fornecimento") {
			t.Errorf("evidência sem bloco de operação/fornecimento para %q: %s", omitted, res.Evidence)
		}
	}
}

func TestM12CamposEspecificosSecao31(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	xmlData := m12SpecialXML()
	for _, omitted := range []string{
		"PERCENTUAL DE COPROPRIEDADE",
		"CIB(S) / ENDERECO(S)",
	} {
		bad := buildTestDoc(t, testPage{content: linesContent(removeLine(m12SpecialLines(), omitted))})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "Imóveis") {
			t.Errorf("evidência sem bloco de imóveis para %q: %s", omitted, res.Evidence)
		}
	}
	for _, omitted := range []string{
		"CODIGO NCM DO(S) BEM(NS) MOVEL(IS)",
		"QUANTIDADE DO(S) BEM(NS) MOVEL(IS)",
	} {
		bad := buildTestDoc(t, testPage{content: linesContent(removeLine(m12SpecialLines(), omitted))})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "Bens Móveis") {
			t.Errorf("evidência sem bloco de bens móveis para %q: %s", omitted, res.Evidence)
		}
	}
	for _, omitted := range []string{
		"DESCRICAO DO(S) TIPO(S) DE COBRANCA",
		"VALOR DO(S) DESCONTO(S)",
	} {
		bad := buildTestDoc(t, testPage{content: linesContent(removeLine(m12SpecialLines(), omitted))})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "Condomínios") {
			t.Errorf("evidência sem bloco de condomínios para %q: %s", omitted, res.Evidence)
		}
	}
	for _, omitted := range []string{
		"VALOR DA OPER. / FORNECIMENTO",
		"TOTAL DO IBS/CBS",
		"VALOR LIQUIDO DA NFS-E + IBS/CBS",
	} {
		bad := buildTestDoc(t, testPage{content: linesContent(removeLine(m12SpecialLines(), omitted))})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "Valor Total") {
			t.Errorf("evidência sem bloco de valor total para %q: %s", omitted, res.Evidence)
		}
	}
	for _, omitted := range []string{
		"TOTAIS APROXIMADOS DOS TRIBUTOS",
	} {
		var lines []string
		for _, l := range m12SpecialLines() {
			if strings.Contains(l, omitted) {
				continue
			}
			lines = append(lines, l)
		}
		bad := buildTestDoc(t, testPage{content: linesContent(lines)})
		res := r.Evaluate(bad, xmlData)
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "Totais Aproximados") {
			t.Errorf("evidência sem totais aproximados: %s", res.Evidence)
		}
	}
}

func TestM12InformacoesComplementaresSubstituicao(t *testing.T) {
	r := ruleForNT(t, Version103, "R-015")
	xmlData := []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
<IBSCBS><imovel><gLocacao><pCopropr>10.00</pCopropr></gLocacao></imovel></IBSCBS>
<subst><chSubstda>35503082262626262000113000000000010326110000001035</chSubstda></subst>
</infDPS></DPS></infNFSe></NFSe>`)
	lines := []string{
		"DADOS DA NFS-E", "CHAVE DE ACESSO DA NFS-E", "NUMERO DA NFS-E", "COMPETENCIA DA NFS-E", "DATA E HORA DA EMISSAO DA NFS-E",
		"FORNECEDOR", "CNPJ / CPF / NIF", "NOME / NOME EMPRESARIAL",
		"TOMADOR/ADQUIRENTE DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"DESTINATARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"OPERACAO / FORNECIMENTO", "CODIGO DE TRIBUTACAO NACIONAL", "CODIGO DA NBS", "LOCAL DA PRESTACAO / SIGLA UF / PAIS",
		"DESCRICAO DO CODIGO DE TRIBUTACAO NACIONAL", "DESCRICAO DA NBS", "CODIGO DA ATIVIDADE DO SIMPLES NACIONAL", "DESCRICAO DA OPERACAO",
		"IMOVEIS OBJETO DA OPERACAO", "CODIGO IBGE / MUNICIPIO / SIGLA UF", "PERCENTUAL DE COPROPRIEDADE",
		"CIB(S) / ENDERECO(S)", "INSCRICAO(OES) IMOBILIARIA(S)",
		"TRIBUTACAO FEDERAL (EXCETO CBS)", "PIS", "COFINS", "IRRF",
		"TRIBUTACAO IBS / CBS", "IBS", "CBS",
		"VALOR TOTAL DA NFS-E", "VALOR DA OPER. / FORNECIMENTO", "DESCONTO INCONDICIONADO", "DESCONTO CONDICIONADO",
		"TOTAL DAS RETENCOES FEDERAIS", "VALOR LIQUIDO DA NFS-E", "TOTAL DO IBS/CBS", "VALOR LIQUIDO DA NFS-E + IBS/CBS",
		"INFORMACOES COMPLEMENTARES", "TOTAIS APROXIMADOS DOS TRIBUTOS",
		"NFS-e Subst.: 35503082262626262000113000000000010326110000001035",
	}
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(lines)}), xmlData), report.StatusPass)
	noSubst := removeLine(lines, "NFS-e Subst.: 35503082262626262000113000000000010326110000001035")
	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(noSubst)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "NFS-e Subst") {
		t.Errorf("evidência sem substituição: %s", res.Evidence)
	}
}

func TestM12SupressoesEspeciais(t *testing.T) {
	r := ruleForNT(t, Version103, "R-016")
	xmlData := []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest><IBSCBS><imovel><gLocacao/></imovel></IBSCBS></infDPS></DPS></infNFSe></NFSe>`)
	okLines := []string{
		"TOMADOR/ADQUIRENTE DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"DESTINATARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
	}
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(okLines)}), xmlData), report.StatusPass)

	missing := buildTestDoc(t, testPage{content: linesContent(okLines[:2])})
	res := r.Evaluate(missing, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Intermediário") {
		t.Errorf("evidência sem intermediário: %s", res.Evidence)
	}

	indDestXML := []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest>
<toma><CNPJ>51515151000113</CNPJ><xNome>ADQUIRENTE LTDA</xNome></toma><indDest>0</indDest>
<IBSCBS><imovel><gLocacao/></imovel></IBSCBS></infDPS></DPS></infNFSe></NFSe>`)
	ownLines := []string{
		"ADQUIRENTE CNPJ 51.515.151/0001-13 ADQUIRENTE LTDA",
		"O DESTINATARIO E O PROPRIO TOMADOR/ADQUIRENTE DA OPERACAO",
		"INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
	}
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(ownLines)}), indDestXML), report.StatusPass)
	noOwn := removeLine(ownLines, "O DESTINATARIO E O PROPRIO TOMADOR/ADQUIRENTE DA OPERACAO")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(noOwn)}), indDestXML)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(normalizeText(res.Evidence), "PROPRIO TOMADOR") {
		t.Errorf("evidência sem texto de destinatário igual ao tomador: %s", res.Evidence)
	}

	var records strings.Builder
	for i := 0; i < 6; i++ {
		records.WriteString("<imovel><gLocacao><pCopropr>10.00</pCopropr></gLocacao></imovel>")
	}
	manyXML := []byte(`<NFSe><infNFSe><DPS><infDPS><prest><regTrib><opSimpNac>1</opSimpNac></regTrib></prest><IBSCBS>` + records.String() + `</IBSCBS></infDPS></DPS></infNFSe></NFSe>`)
	base := []string{
		"TOMADOR/ADQUIRENTE DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"DESTINATARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
		"INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E",
	}
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(base)}), manyXML)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "(...)") {
		t.Errorf("evidência sem limite de registros: %s", res.Evidence)
	}
	withEllipsis := append(append([]string{}, base...), "(...)")
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(withEllipsis)}), manyXML), report.StatusPass)
}

func TestM12AnexoIIOrdenacaoEProibicoes(t *testing.T) {
	r := ruleForNT(t, Version103, "R-018")
	xmlData := m12SpecialXML()
	ok := buildTestDoc(t, testPage{content: linesContent(m12SpecialLines())})
	assertStatus(t, r.Evaluate(ok, xmlData), report.StatusPass)

	withISSQN := append(append([]string{}, m12SpecialLines()...), "TRIBUTACAO MUNICIPAL (ISSQN) - OPERACAO NAO SUJEITA AO ISSQN")
	res := r.Evaluate(buildTestDoc(t, testPage{content: linesContent(withISSQN)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "ISSQN") {
		t.Errorf("evidência sem ISSQN proibido: %s", res.Evidence)
	}

	withIM := append(append([]string{}, m12SpecialLines()...), "INSCRICAO MUNICIPAL")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(withIM)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Inscrição") && !strings.Contains(res.Evidence, "Indicador Municipal") {
		t.Errorf("evidência sem Inscrição Municipal proibida: %s", res.Evidence)
	}

	missingBlock := removeLine(m12SpecialLines(), "OPERACAO / FORNECIMENTO")
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(missingBlock)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Operação / Fornecimento") {
		t.Errorf("evidência sem bloco ausente: %s", res.Evidence)
	}

	lines := append([]string{}, m12SpecialLines()...)
	// move "VALOR TOTAL DA NFS-E" para o início (fora da ordem do Anexo II)
	for i, l := range lines {
		if l == "VALOR TOTAL DA NFS-E" {
			lines = append([]string{l}, append(lines[:i], lines[i+1:]...)...)
			break
		}
	}
	res = r.Evaluate(buildTestDoc(t, testPage{content: linesContent(lines)}), xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "fora da ordem") {
		t.Errorf("evidência sem ordem incorreta: %s", res.Evidence)
	}
}

func TestM12ValoresEspeciaisConferemComXML(t *testing.T) {
	r := ruleForNT(t, Version103, "R-017")
	xmlData := []byte(`<NFSe><infNFSe><DPS><infDPS><IBSCBS>
<imovel><gLocacao><dVencOrig>2026-12-10</dVencOrig><pCopropr>50.00</pCopropr>
<vTotOper>10000.00</vTotOper><vDescIncondTot>100.00</vDescIncondTot><vDescCondTot>50.00</vDescCondTot></gLocacao></imovel>
<condominios><gCobranca><vCobranca>500.00</vCobranca></gCobranca><gDesconto><vDesconto>10.00</vDesconto></gDesconto></condominios>
</IBSCBS></infDPS></DPS></infNFSe></NFSe>`)
	lines := []string{
		"50,00%",
		"R$ 10.000,00",
		"R$ 100,00",
		"R$ 50,00",
		"10/12/2026",
		"R$ 500,00",
		"R$ 10,00",
	}
	assertStatus(t, r.Evaluate(buildTestDoc(t, testPage{content: linesContent(lines)}), xmlData), report.StatusPass)
	bad := buildTestDoc(t, testPage{content: linesContent(removeLine(lines, "R$ 500,00"))})
	res := r.Evaluate(bad, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "vCobranca") {
		t.Errorf("evidência sem vCobranca: %s", res.Evidence)
	}
}

func TestM12FundoCinzaEspecial(t *testing.T) {
	r := ruleForNT(t, Version103, "R-005")
	resources := defaultTestResources()
	content := strings.Join([]string{
		"0.95 g",
		"5 785 585 45 re f",
		"0.95 g",
		"5 500 300 18 re f",
		"BT /F1 9 Tf 20 810 Td (DANFSe Especial v1.0) Tj ET",
		"BT /F1 9 Tf 20 798 Td (Documento Auxiliar da NFS-e) Tj ET",
		"BT /F1 7 Tf 20 505 Td (OPERACAO / FORNECIMENTO) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{resources: resources, content: content})
	assertStatus(t, r.Evaluate(doc, m12SpecialXML()), report.StatusPass)
	noTitleBG := strings.Replace(content, "0.95 g\n5 500 300 18 re f\n", "", 1)
	res := r.Evaluate(buildTestDoc(t, testPage{resources: resources, content: noTitleBG}), m12SpecialXML())
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "OPERACAO / FORNECIMENTO") {
		t.Errorf("evidência sem título sem fundo: %s", res.Evidence)
	}
}

func TestM12Perfil102NaoAplicaEspecial(t *testing.T) {
	r := ruleForNT(t, Version102, "R-015")
	// No perfil 1.02 a regra continua exigindo os blocos do DANFSe Padrão.
	doc := buildTestDoc(t, testPage{content: linesContent(m12SpecialLines())})
	res := r.Evaluate(doc, m12SpecialXML())
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "ISSQN") {
		t.Errorf("perfil 1.02 deveria exigir bloco ISSQN padrão: %s", res.Evidence)
	}
}
