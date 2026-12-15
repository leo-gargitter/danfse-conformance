package rules

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
)

// DANFSe Especial — NT 008 v1.03, seção 3 (3.1 campos, 3.2 formulário,
// 3.3 supressões, 3.4 fontes e Anexo II).

func textKey(s string) string {
	var b strings.Builder
	for _, r := range normalizeText(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func docKey(doc *pdf.Document) string {
	if doc == nil {
		return ""
	}
	return textKey(docRawText(doc))
}

func keyContainsAny(key string, alts ...string) bool {
	for _, alt := range alts {
		k := textKey(alt)
		if k != "" && strings.Contains(key, k) {
			return true
		}
	}
	return false
}

func isEspecialPDF(doc *pdf.Document) bool {
	if doc == nil {
		return false
	}
	text := docNormalizedText(doc)
	if strings.Contains(text, "DANFSE ESPECIAL") {
		return true
	}
	for _, marker := range []string{
		"OPERACAO / FORNECIMENTO",
		"IMOVEIS OBJETO DA OPERACAO",
		"BENS MOVEIS OBJETO DA OPERACAO",
		"OPERACOES DE CONDOMINIOS",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func isEspecialXML(root *xmlNode) bool {
	if root == nil {
		return false
	}
	for _, tag := range []string{
		"imovel", "gLocacao", "gUnidImob", "pCopropr", "vTotOper",
		"bensMoveis", "bemMovel", "cNCMBemMovel", "xNCMBemMovel", "qtdNCMBemMovel",
		"condominios", "gCobranca", "gDesconto", "cCIB", "inscImobFisc",
	} {
		if root.hasTag(tag) {
			return true
		}
	}
	return false
}

func isEspecialDocXML(doc *pdf.Document, xmlData []byte) bool {
	if isEspecialPDF(doc) {
		return true
	}
	if len(xmlData) == 0 {
		return false
	}
	root, err := parseXMLNode(xmlData)
	if err != nil {
		return false
	}
	return isEspecialXML(root)
}

func rootHasAnyTag(root *xmlNode, tags ...string) bool {
	if root == nil {
		return false
	}
	for _, tag := range tags {
		if root.hasTag(tag) {
			return true
		}
	}
	return false
}

func countTag(root *xmlNode, tag string) int {
	if root == nil {
		return 0
	}
	count := 0
	var walk func(*xmlNode)
	walk = func(cur *xmlNode) {
		if cur == nil {
			return
		}
		if cur.tag == tag {
			count++
		}
		for _, c := range cur.children {
			walk(c)
		}
	}
	walk(root)
	return count
}

func nodeHasData(n *xmlNode) bool {
	if n == nil {
		return false
	}
	if len(n.children) == 0 {
		return strings.TrimSpace(n.text) != ""
	}
	for _, c := range n.children {
		if nodeHasData(c) {
			return true
		}
	}
	return false
}

// checkEspecialHeaderRules valida o cabeçalho específico do DANFSe Especial
// (NT 1.03, item 3.4).
func checkEspecialHeaderRules(p pdf.Page, xmlData []byte) []string {
	var problems []string
	titleWant := textStyle{size: 9, bold: true, font: "arial"}
	for _, phrase := range []string{"DANFSe Especial v1.0", "Documento Auxiliar da NFS-e"} {
		if ok, why := checkPhraseStyle(p, phrase, titleWant); !ok {
			problems = append(problems, why)
		}
	}
	rightWant := textStyle{size: 8, font: "mssans", normal: true}
	if ok, why := checkPhraseStyle(p, "Operação Não Sujeita ao ISSQN", rightWant); !ok {
		problems = append(problems, why)
	}
	if !checkEspecialEnvironmentStyle(p) {
		problems = append(problems, "tipo de ambiente (Homologação/Produção) ausente ou fora do padrão Microsoft Sans Serif 6 pt normal")
	}
	if tpAmb, ok := parseTpAmb(xmlData); ok && tpAmb == "2" {
		warnWant := textStyle{size: 9, bold: true, red: true, font: "arial"}
		if ok, why := checkPhraseStyle(p, "NFS-e SEM VALIDADE JURÍDICA", warnWant); !ok {
			problems = append(problems, why)
		}
	}
	return problems
}

func checkEspecialEnvironmentStyle(p pdf.Page) bool {
	want := textStyle{size: 6, font: "mssans", normal: true}
	found := false
	okMatch := false
	check := func(runs []pdf.TextRun, norm string) bool {
		n := normalizeHeaderText(norm)
		if strings.Contains(n, "SEM VALIDADE JURIDICA") {
			return false
		}
		if !strings.Contains(n, "HOMOLOGACAO") && !strings.Contains(n, "PRODUCAO") {
			return false
		}
		found = true
		ok := true
		for _, r := range runs {
			if strings.TrimSpace(r.Text) == "" {
				continue
			}
			if !matchesStyle(r, want) {
				ok = false
			}
		}
		if ok {
			okMatch = true
		}
		return ok
	}
	for _, r := range p.TextRuns {
		if check([]pdf.TextRun{r}, normalizeText(r.Text)) {
			return true
		}
	}
	for _, c := range buildTextClusters(p) {
		if check(c.runs, c.norm) {
			return true
		}
	}
	return found && okMatch
}

func checkP05Especial(doc *pdf.Document, xmlData []byte) Outcome {
	p := doc.Pages[0]
	var grayRects []pdf.Rect
	for _, r := range p.Rects {
		if r.Width > 0 && r.Height > 0 && isGray5(r.Color) {
			grayRects = append(grayRects, r)
		}
	}
	var problems []string
	headerCount := 0
	for _, t := range p.TextRuns {
		if isHeaderText(normalizeText(t.Text)) {
			headerCount++
			if !hasGrayBehind(grayRects, t) {
				problems = append(problems, fmt.Sprintf("cabeçalho %q sem fundo cinza 5%%", strings.TrimSpace(t.Text)))
			}
		}
	}
	if headerCount == 0 {
		problems = append(problems, "cabeçalho do DANFSe Especial não encontrado")
	}
	seen := map[string]bool{}
	for _, t := range p.TextRuns {
		if !isAllUpperTitle(t.Text) {
			continue
		}
		norm := normalizeText(t.Text)
		if !isBlockTitle(norm) || isHeaderText(norm) || seen[norm] {
			continue
		}
		seen[norm] = true
		if !hasGrayBehind(grayRects, t) {
			problems = append(problems, fmt.Sprintf("título de bloco %q sem fundo cinza 5%%", strings.TrimSpace(t.Text)))
		}
	}
	for _, phrase := range []string{"EMITENTE DA NFS-E", "VALOR LIQUIDO DA NFS-E + IBS/CBS"} {
		runs := findPhraseRuns(p, phrase)
		if len(runs) == 0 {
			continue
		}
		ok := false
		for _, t := range runs {
			if hasGrayBehind(grayRects, t) {
				ok = true
				break
			}
		}
		if !ok {
			problems = append(problems, fmt.Sprintf("%q sem fundo cinza 5%%", phrase))
		}
	}
	_ = xmlData
	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass("cabeçalho, títulos de bloco e destaques do DANFSe Especial com fundo cinza 5%")
}

type especialField struct {
	name    string
	alts    []string
	xmlTags []string
}

type especialBlock struct {
	name     string
	titles   []string
	fields   []especialField
	required bool
	titleTag string
}

func especialCoreBlocks() []especialBlock {
	return []especialBlock{
		{
			name:     "Identificação da NFS-e",
			titles:   []string{"DADOS DA NFS-E", "IDENTIFICACAO DA NFS-E", "IDENTIFICACAO", "DADOS DE IDENTIFICACAO DA NFS-E"},
			required: true,
			fields: []especialField{
				{"Chave de acesso", []string{"CHAVE DE ACESSO DA NFS-E", "CHAVE DE ACESSO"}, nil},
				{"Número da NFS-e", []string{"NUMERO DA NFS-E", "NFS-E NUMERO"}, nil},
				{"Competência", []string{"COMPETENCIA DA NFS-E", "COMPETENCIA"}, nil},
				{"Data e hora de emissão", []string{"DATA E HORA DA EMISSAO DA NFS-E", "DATA E HORA DA EMISSAO", "DATA DE EMISSAO"}, nil},
			},
		},
		{
			name:     "Fornecedor",
			titles:   []string{"FORNECEDOR", "DADOS DO FORNECEDOR", "PRESTADOR DE SERVICOS", "PRESTADOR"},
			required: true,
			titleTag: "prest",
			fields: []especialField{
				{"CNPJ/CPF/NIF", []string{"CNPJ / CPF / NIF", "CNPJ/CPF/NIF", "CNPJ", "CPF"}, nil},
				{"Nome/Razão social", []string{"NOME / NOME EMPRESARIAL", "NOME EMPRESARIAL", "NOME", "RAZAO SOCIAL"}, nil},
				{"Regime de Apuração Tributária pelo SN para IBS/CBS", []string{
					"REG. APUR. TRIBUTARIA PELO SN PARA IBS/CBS",
					"REGIME DE APURACAO TRIBUTARIA PELO SN PARA IBS/CBS",
					"REGIME DE APURACAO TRIBUTARIA PELO SN PARA IBS E CBS",
					"REGIME DE APURACAO PELO SIMPLES NACIONAL PARA IBS/CBS",
					"REGIME DE APURACAO TRIBUTARIA PELO SIMPLES NACIONAL PARA IBS/CBS",
					"REGIME DE APURACAO IBS/CBS NO SIMPLES NACIONAL",
				}, []string{"regApIBSCBSSN"}},
			},
		},
		{
			name:     "Adquirente",
			titles:   []string{"ADQUIRENTE", "TOMADOR/ADQUIRENTE DA OPERACAO", "TOMADOR/ADQUIRENTE", "TOMADOR DE SERVICOS", "TOMADOR"},
			required: true,
			titleTag: "toma",
			fields: []especialField{
				{"CNPJ/CPF/NIF", []string{"CNPJ / CPF / NIF", "CNPJ/CPF/NIF", "CNPJ", "CPF"}, nil},
				{"Nome/Razão social", []string{"NOME / NOME EMPRESARIAL", "NOME EMPRESARIAL", "NOME", "RAZAO SOCIAL"}, nil},
			},
		},
		{
			name:     "Destinatário da Operação",
			titles:   []string{"DESTINATARIO DA OPERACAO", "DESTINATARIO"},
			titleTag: "dest",
			fields: []especialField{
				{"CNPJ/CPF/NIF", []string{"CNPJ / CPF / NIF", "CNPJ/CPF/NIF", "CNPJ", "CPF"}, nil},
				{"Nome/Razão social", []string{"NOME / NOME EMPRESARIAL", "NOME EMPRESARIAL", "NOME", "RAZAO SOCIAL"}, nil},
			},
		},
		{
			name:     "Intermediário da Operação",
			titles:   []string{"INTERMEDIARIO DA OPERACAO", "INTERMEDIARIO"},
			titleTag: "interm",
			fields: []especialField{
				{"CNPJ/CPF/NIF", []string{"CNPJ / CPF / NIF", "CNPJ/CPF/NIF", "CNPJ", "CPF"}, nil},
				{"Nome/Razão social", []string{"NOME / NOME EMPRESARIAL", "NOME EMPRESARIAL", "NOME", "RAZAO SOCIAL"}, nil},
			},
		},
		{
			name:     "Tributação Federal (Exceto CBS)",
			titles:   []string{"TRIBUTACAO FEDERAL (EXCETO CBS)", "TRIBUTACAO FEDERAL"},
			required: true,
			fields: []especialField{
				{"PIS", []string{"PIS - DEBITO APURACAO PROPRIA", "PIS"}, nil},
				{"COFINS", []string{"COFINS - DEBITO APURACAO PROPRIA", "COFINS"}, nil},
				{"IRRF", []string{"IRRF"}, nil},
			},
		},
		{
			name:     "Tributação IBS/CBS",
			titles:   []string{"TRIBUTACAO IBS / CBS", "TRIBUTACAO IBS/CBS", "IBS/CBS"},
			required: true,
			fields: []especialField{
				{"IBS", []string{"VALOR TOTAL APURADO - IBS", "IBS"}, nil},
				{"CBS", []string{"VALOR TOTAL APURADO - CBS", "CBS"}, nil},
			},
		},
	}
}

func especial31Blocks(root *xmlNode, key string) []especialBlock {
	imovelExpected := rootHasAnyTag(root, "imovel", "gLocacao", "gUnidImob", "pCopropr", "vTotOper") ||
		keyContainsAny(key, "IMOVEIS OBJETO DA OPERACAO", "DADOS DOS IMOVEIS OBJETO DA OPERACAO", "DADOS DO(S) IMOVEL(IS) OBJETO DA OPERACAO")
	imovelValues := rootHasAnyTag(root, "gLocacao", "pCopropr", "vTotOper", "vDescIncondTot", "vDescCondTot")
	bensExpected := rootHasAnyTag(root, "bensMoveis", "bemMovel", "cNCMBemMovel", "xNCMBemMovel", "qtdNCMBemMovel") ||
		keyContainsAny(key, "BENS MOVEIS OBJETO DA OPERACAO", "DADOS DO(S) BEM(NS) MOVEL(IS) OBJETO DA OPERACAO")
	condExpected := rootHasAnyTag(root, "condominios", "gCobranca", "gDesconto") ||
		keyContainsAny(key, "OPERACOES DE CONDOMINIOS", "DADOS DAS OPERACOES DE CONDOMINIOS")

	blocks := []especialBlock{
		{
			name:     "Operação / Fornecimento",
			titles:   []string{"OPERACAO / FORNECIMENTO", "DADOS DA OPERACAO / FORNECIMENTO", "DADOS DA OPERACAO", "OPERACAO/FORNECIMENTO"},
			required: true,
			fields: []especialField{
				{"Código de Tributação Nacional", []string{"CODIGO DE TRIBUTACAO NACIONAL"}, nil},
				{"Código da NBS", []string{"CODIGO DA NBS"}, nil},
				{"Local da Prestação / Sigla UF / País", []string{"LOCAL DA PRESTACAO / SIGLA UF / PAIS", "LOCAL DA OPERACAO / SIGLA UF / PAIS", "LOCAL DA PRESTACAO", "LOCAL DA OPERACAO"}, nil},
				{"Descrição do Código de Tributação Nacional", []string{"DESCRICAO DO CODIGO DE TRIBUTACAO NACIONAL", "DESCRICAO DA TRIBUTACAO NACIONAL"}, nil},
				{"Descrição do Código da NBS", []string{"DESCRICAO DA NBS", "DESCRICAO DO CODIGO DA NBS"}, nil},
				{"Descrição do Código da Atividade do Simples Nacional", []string{
					"CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
					"DESCRICAO DO CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
					"DESCRICAO DA ATIVIDADE DO SIMPLES NACIONAL",
					"ATIVIDADE DO SIMPLES NACIONAL",
				}, []string{"cAtvSN"}},
				{"Descrição da Operação", []string{"DESCRICAO DA OPERACAO", "DESCRICAO DO SERVICO"}, nil},
			},
		},
		{
			name:     "Imóveis Objeto da Operação",
			titles:   []string{"IMOVEIS OBJETO DA OPERACAO", "DADOS DOS IMOVEIS OBJETO DA OPERACAO", "DADOS DO(S) IMOVEL(IS) OBJETO DA OPERACAO", "IMOVEL(IS) OBJETO DA OPERACAO"},
			required: imovelExpected,
			fields: []especialField{
				{"Código IBGE / Município / Sigla UF", []string{"CODIGO IBGE / MUNICIPIO / SIGLA UF", "CODIGO IBGE / MUNICIPIO"}, nil},
				{"Percentual de Copropriedade", []string{"PERCENTUAL DE COPROPRIEDADE"}, []string{"pCopropr"}},
				{"Valor Total da Operação com Bem Imóvel", []string{"VALOR TOTAL DA OPERACAO COM BEM IMOVEL"}, []string{"vTotOper"}},
				{"Valor Total do Desconto Incondicionado", []string{"VALOR TOTAL DO DESCONTO INCONDICIONADO"}, []string{"vDescIncondTot"}},
				{"Valor Total do Desconto Condicionado", []string{"VALOR TOTAL DO DESCONTO CONDICIONADO"}, []string{"vDescCondTot"}},
				{"CIB(s) / Endereço(s)", []string{"CIB(S) / ENDERECO(S)", "CIB / ENDERECO"}, []string{"cCIB", "gUnidImob"}},
				{"Inscrição(ões) Imobiliária(s)", []string{"INSCRICAO(OES) IMOBILIARIA(S)", "INSCRICAO IMOBILIARIA", "INSCRICOES IMOBILIARIAS"}, []string{"inscImobFisc"}},
			},
		},
		{
			name:     "Bens Móveis Objeto da Operação",
			titles:   []string{"BENS MOVEIS OBJETO DA OPERACAO", "DADOS DOS BENS MOVEIS OBJETO DA OPERACAO", "DADOS DO(S) BEM(NS) MOVEL(IS) OBJETO DA OPERACAO", "BEM(NS) MOVEL(IS) OBJETO DA OPERACAO"},
			required: bensExpected,
			fields: []especialField{
				{"Código NCM do(s) Bem(ns) Móvel(is)", []string{"CODIGO NCM DO(S) BEM(NS) MOVEL(IS)", "CODIGO NCM"}, []string{"cNCMBemMovel"}},
				{"Descrição do(s) Bem(ns) Móvel(is)", []string{"DESCRICAO DO(S) BEM(NS) MOVEL(IS)", "DESCRICAO DO BEM MOVEL"}, []string{"xNCMBemMovel"}},
				{"Quantidade do(s) Bem(ns) Móvel(is)", []string{"QUANTIDADE DO(S) BEM(NS) MOVEL(IS)", "QUANTIDADE BEM MOVEL"}, []string{"qtdNCMBemMovel"}},
			},
		},
		{
			name:     "Operações de Condomínios",
			titles:   []string{"OPERACOES DE CONDOMINIOS", "DADOS DAS OPERACOES DE CONDOMINIOS"},
			required: condExpected,
			fields: []especialField{
				{"Data de Vencimento Original", []string{"DATA DE VENCIMENTO ORIGINAL"}, []string{"dVencOrig", "dVencOri"}},
				{"Tipo(s) de Cobrança", []string{"TIPO(S) DE COBRANCA"}, []string{"tpCobranca"}},
				{"Descrição do(s) Tipo(s) de Cobrança", []string{"DESCRICAO DO(S) TIPO(S) DE COBRANCA"}, []string{"xTpCobranca"}},
				{"Valor da(s) Cobrança(s)", []string{"VALOR DA(S) COBRANCA(S)"}, []string{"vCobranca"}},
				{"Tipo(s) de Desconto", []string{"TIPO(S) DE DESCONTO"}, []string{"tpDesconto"}},
				{"Descrição do(s) Tipo(s) de Desconto", []string{"DESCRICAO DO(S) TIPO(S) DE DESCONTO"}, []string{"xTpDesconto"}},
				{"Valor do(s) Desconto(s)", []string{"VALOR DO(S) DESCONTO(S)"}, []string{"vDesconto"}},
			},
		},
		{
			name:     "Valor Total da NFS-e",
			titles:   []string{"VALOR TOTAL DA NFS-E", "DADOS DO VALOR TOTAL DA NFS-E"},
			required: true,
			fields: []especialField{
				{"Valor da Operação / Fornecimento", []string{"VALOR DA OPER. / FORNECIMENTO", "VALOR DA OPERACAO / FORNECIMENTO"}, nil},
				{"Desconto Incondicionado", []string{"DESCONTO INCONDICIONADO"}, nil},
				{"Desconto Condicionado", []string{"DESCONTO CONDICIONADO"}, nil},
				{"Total das Retenções Federais", []string{"TOTAL DAS RETENCOES FEDERAIS"}, nil},
				{"Valor Líquido da NFS-e", []string{"VALOR LIQUIDO DA NFS-E"}, nil},
				{"Total do IBS/CBS", []string{"TOTAL DO IBS/CBS", "TOTAL DO IBSCBS"}, nil},
				{"Valor Líquido da NFS-e + IBS/CBS", []string{"VALOR LIQUIDO DA NFS-E + IBS/CBS", "VALOR LIQUIDO DA NFS-E + IBSCBS"}, nil},
			},
		},
	}
	_ = imovelValues
	return blocks
}

func blockTitleFound(key string, titles []string) bool {
	return keyContainsAny(key, titles...)
}

var especialFieldValueTags = map[string][]string{
	"Descrição do Código de Tributação Nacional": {"xTribNac"},
	"Descrição do Código da NBS":                 {"xNBS"},
	"Descrição da Operação":                      {"xDescServ"},
}

func fieldSatisfied(doc *pdf.Document, key string, f especialField, root *xmlNode) bool {
	if containsKey(key, f.alts) {
		return true
	}
	valueTags := especialFieldValueTags[f.name]
	if root == nil || len(valueTags) == 0 {
		return false
	}
	rawKey := docKey(doc)
	for _, tag := range valueTags {
		for _, v := range root.values(tag) {
			valKey := textKey(v)
			if valKey == "" {
				continue
			}
			if strings.Contains(rawKey, valKey) {
				return true
			}
			// Campos podem ser truncados com reticências; confere o prefixo.
			if len(valKey) > 24 && strings.Contains(rawKey, valKey[:24]) {
				return true
			}
		}
	}
	return false
}

func containsKey(key string, alts []string) bool {
	return keyContainsAny(key, alts...)
}

func checkEspecialFields(doc *pdf.Document, root *xmlNode) []string {
	key := docKey(doc)
	xmlPresent := func(tags []string) bool {
		if len(tags) == 0 {
			return true
		}
		return rootHasValueAnyTag(root, tags...)
	}
	hasXML := root != nil
	var missing []string

	// Blocos comuns do DANFSe Padrão referenciados pela seção 3.1.
	for _, block := range especialCoreBlocks() {
		if block.name == "Destinatário da Operação" {
			indDest := firstXMLValue(root, "indDest")
			if indDest == "0" {
				if keyContainsAny(key, "O DESTINATARIO E O PROPRIO TOMADOR/ADQUIRENTE DA OPERACAO") {
					continue
				}
				if node := root.find("dest"); node != nil && nodeHasData(node) && especialNodeDataInPDF(doc, node) {
					continue
				}
				missing = append(missing, "Destinatário da Operação: texto \"O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO\" ausente")
				continue
			}
			if !rootHasAnyTag(root, "dest") {
				if !keyContainsAny(key, "DESTINATARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E") {
					missing = append(missing, "Destinatário da Operação: texto de não identificado ausente")
				}
				continue
			}
		}
		if block.name == "Intermediário da Operação" {
			if node := root.find("interm"); node == nil || !nodeHasData(node) {
				if !keyContainsAny(key, "INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E") {
					missing = append(missing, "Intermediário da Operação: texto de não identificado ausente")
				}
				continue
			}
		}
		if block.name == "Adquirente" {
			if node := root.find("toma"); node == nil || !nodeHasData(node) {
				if !keyContainsAny(key, "TOMADOR/ADQUIRENTE DA OPERACAO NAO IDENTIFICADO NA NFS-E") {
					missing = append(missing, "Adquirente: texto de não identificado ausente")
				}
				continue
			}
		}
		if block.required && !blockTitleFound(key, block.titles) {
			missing = append(missing, fmt.Sprintf("bloco %s ausente", block.name))
			continue
		}
		if !block.required && !blockTitleFound(key, block.titles) {
			continue
		}
		for _, f := range block.fields {
			if hasXML && len(f.xmlTags) > 0 && !xmlPresent(f.xmlTags) {
				continue
			}
			if !fieldSatisfied(doc, key, f, root) {
				missing = append(missing, fmt.Sprintf("%s: %s ausente", block.name, f.name))
			}
		}
	}

	// Simples Nacional (2.1.11 na NT 1.03), suprimível quando opSimpNac=1.
	opSimpNac := firstXMLValue(root, "opSimpNac")
	if (opSimpNac != "" && opSimpNac != "1") || simplesNacionalTitlePresent(doc) {
		missing = append(missing, checkSimplesNacionalFields(doc, docNormalizedText(doc))...)
	}

	// Seção 3.1.1 a 3.1.5.
	for _, block := range especial31Blocks(root, key) {
		if !block.required && !blockTitleFound(key, block.titles) {
			continue
		}
		if !blockTitleFound(key, block.titles) {
			missing = append(missing, fmt.Sprintf("bloco %s ausente", block.name))
			continue
		}
		for _, f := range block.fields {
			if hasXML && len(f.xmlTags) > 0 && !xmlPresent(f.xmlTags) {
				continue
			}
			if !fieldSatisfied(doc, key, f, root) {
				missing = append(missing, fmt.Sprintf("%s: %s ausente", block.name, f.name))
			}
		}
	}

	// Seção 3.1.6 — Informações Complementares + Totais Aproximados obrigatórios.
	if !keyContainsAny(key, "INFORMACOES COMPLEMENTARES", "DADOS DE INFORMACOES COMPLEMENTARES") {
		missing = append(missing, "Informações Complementares: bloco ausente")
	} else {
		if !keyContainsAny(key, "TOTAIS APROXIMADOS DOS TRIBUTOS", "TOTAIS APROXIMADOS", "ALIQUOTA NO SIMPLES NACIONAL") {
			missing = append(missing, "Informações Complementares: Totais Aproximados dos Tributos ausente")
		}
		if chSubstda := firstXMLValue(root, "chSubstda"); chSubstda != "" {
			norm := normalizeAlnum(chSubstda)
			if !keyContainsAny(key, "NFS-E SUBST.:", "NFSE SUBST") || !strings.Contains(normalizeAlnum(docRawText(doc)), norm) {
				missing = append(missing, "Informações Complementares: NFS-e Subst. com chave da NFS-e substituída ausente")
			}
		}
	}

	return missing
}

func checkP15Especial(doc *pdf.Document, root *xmlNode) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	missing := checkEspecialFields(doc, root)
	if len(missing) > 0 {
		return fail("campos mínimos do DANFSe Especial ausentes: " + strings.Join(missing, "; "))
	}
	return pass("campos mínimos do DANFSe Especial (NT 1.03, seção 3.1) presentes")
}

func especialNodeDataInPDF(doc *pdf.Document, node *xmlNode) bool {
	if node == nil {
		return false
	}
	alnum := normalizeAlnum(strings.ToUpper(docRawText(doc)))
	for _, tag := range []string{"CNPJ", "CPF", "xNome"} {
		for _, v := range node.values(tag) {
			norm := normalizeAlnum(strings.ToUpper(v))
			if norm != "" && strings.Contains(alnum, norm) {
				return true
			}
		}
	}
	return false
}

func checkP16Especial(doc *pdf.Document, root *xmlNode) Outcome {
	key := docKey(doc)
	var problems []string
	checkUnidentified := func(blockName, phrase string) {
		if !keyContainsAny(key, phrase) {
			problems = append(problems, fmt.Sprintf("bloco %s sem texto de substituição previsto (%s)", blockName, phrase))
		}
	}

	if node := root.find("toma"); node == nil || !nodeHasData(node) {
		checkUnidentified("Adquirente", "TOMADOR/ADQUIRENTE DA OPERACAO NAO IDENTIFICADO NA NFS-E")
	} else if !especialNodeDataInPDF(doc, node) {
		problems = append(problems, "dados do bloco Adquirente não conferem com o XML")
	}

	indDest := firstXMLValue(root, "indDest")
	if indDest == "0" {
		hasPhrase := keyContainsAny(key, "O DESTINATARIO E O PROPRIO TOMADOR/ADQUIRENTE DA OPERACAO")
		destNode := root.find("dest")
		hasPrintedData := destNode != nil && nodeHasData(destNode) && especialNodeDataInPDF(doc, destNode)
		if !hasPhrase && !hasPrintedData {
			problems = append(problems, "bloco Destinatário da Operação sem o texto \"O DESTINATÁRIO É O PRÓPRIO TOMADOR/ADQUIRENTE DA OPERAÇÃO\"")
		}
	} else if node := root.find("dest"); node == nil || !nodeHasData(node) {
		checkUnidentified("Destinatário da Operação", "DESTINATARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E")
	} else if !especialNodeDataInPDF(doc, node) {
		problems = append(problems, "dados do bloco Destinatário da Operação não conferem com o XML")
	}

	if node := root.find("interm"); node == nil || !nodeHasData(node) {
		checkUnidentified("Intermediário da Operação", "INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E")
	} else if !especialNodeDataInPDF(doc, node) {
		problems = append(problems, "dados do bloco Intermediário da Operação não conferem com o XML")
	}

	opSimpNac := firstXMLValue(root, "opSimpNac")
	if opSimpNac != "" && opSimpNac != "1" && !simplesNacionalTitlePresent(doc) {
		problems = append(problems, fmt.Sprintf(
			"bloco Simples Nacional ausente no PDF (opSimpNac=%q; supressível apenas quando opSimpNac=1, NT 2.3.3)", opSimpNac))
	}

	// Notas 5 e 6 do item 3.4.1: limites de registros por linha.
	rawNorm := normalizeText(docRawText(doc))
	hasEllipsis := strings.Contains(rawNorm, "...") || strings.Contains(docRawText(doc), "(...)")
	for _, tag := range []string{"imovel", "gUnidImob", "gCobranca", "gDesconto"} {
		if countTag(root, tag) > 5 && !hasEllipsis {
			problems = append(problems, fmt.Sprintf("campo %s com mais de 5 registros deve indicar \"(...)\" após os cinco primeiros", tag))
		}
	}
	for _, tag := range []string{"bemMovel", "bensMoveis"} {
		if countTag(root, tag) > 10 && !hasEllipsis {
			problems = append(problems, fmt.Sprintf("campo %s com mais de 10 registros deve indicar \"(...)\" após os dez primeiros", tag))
		}
	}

	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass("supressões do DANFSe Especial respeitam a seção 3.3 e as notas do item 3.4.1; canhoto opcional")
}

func checkEspecialLayout(doc *pdf.Document, xmlData []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	p := doc.Pages[0]
	key := docKey(doc)
	var problems []string

	// NT 3.1: não exibir o bloco ISSQN nem a identificação municipal dos participantes.
	forbidden := []struct {
		name  string
		alts  []string
		exact bool
	}{
		{"texto de ISSQN não sujeito no corpo", []string{"TRIBUTACAO MUNICIPAL (ISSQN) - OPERACAO NAO SUJEITA AO ISSQN"}, false},
		{"bloco de Tributação Municipal (ISSQN)", []string{"TRIBUTACAO MUNICIPAL", "ISSQN"}, true},
		{"indicador municipal (Inscrição) de participante", []string{"INSCRICAO MUNICIPAL", "INSCRICAO MUNICIPAL/ESTADUAL"}, false},
	}
	if keyContainsAny(key, forbidden[0].alts...) {
		problems = append(problems, "DANFSe Especial não deve exibir \""+forbidden[0].alts[0]+"\" no corpo")
	}
	if keyContainsAny(key, forbidden[2].alts...) {
		problems = append(problems, "DANFSe Especial não deve exibir Indicador Municipal (Inscrição) dos participantes")
	}
	if keyContainsAny(key, "TRIBUTACAO MUNICIPAL") {
		problems = append(problems, "DANFSe Especial não deve conter o bloco Tributação Municipal (ISSQN)")
	}
	for _, t := range p.TextRuns {
		norm := trimLabelName(normalizeText(t.Text))
		if norm == "ISSQN" || norm == "TRIBUTACAO MUNICIPAL" {
			problems = append(problems, fmt.Sprintf("DANFSe Especial não deve conter o bloco %q", strings.TrimSpace(t.Text)))
		}
	}

	// Ordem dos blocos conforme Anexo II / tabela 3.4.1.
	root := mustParseXML(xmlData)
	opSimpNac := firstXMLValue(root, "opSimpNac")
	blocks := []struct {
		name   string
		titles []string
		order  int
		req    bool
	}{
		{"Identificação da NFS-e", []string{"DADOS DA NFS-E", "IDENTIFICACAO DA NFS-E", "IDENTIFICACAO"}, 1, true},
		{"Fornecedor", []string{"FORNECEDOR", "DADOS DO FORNECEDOR"}, 2, true},
		{"Adquirente", []string{"ADQUIRENTE", "TOMADOR/ADQUIRENTE DA OPERACAO", "TOMADOR/ADQUIRENTE DA OPERACAO NAO IDENTIFICADO NA NFS-E"}, 3, true},
		{"Destinatário da Operação", []string{"DESTINATARIO DA OPERACAO", "DESTINATARIO", "DESTINATARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E", "O DESTINATARIO E O PROPRIO TOMADOR/ADQUIRENTE DA OPERACAO"}, 4, true},
		{"Intermediário da Operação", []string{"INTERMEDIARIO DA OPERACAO", "INTERMEDIARIO", "INTERMEDIARIO DA OPERACAO NAO IDENTIFICADO NA NFS-E"}, 5, true},
		{"Operação / Fornecimento", []string{"OPERACAO / FORNECIMENTO", "DADOS DA OPERACAO / FORNECIMENTO", "DADOS DA OPERACAO"}, 6, true},
		{"Imóveis Objeto da Operação", []string{"IMOVEIS OBJETO DA OPERACAO", "DADOS DOS IMOVEIS OBJETO DA OPERACAO"}, 7, rootHasAnyTag(root, "imovel", "gLocacao", "gUnidImob")},
		{"Bens Móveis Objeto da Operação", []string{"BENS MOVEIS OBJETO DA OPERACAO", "DADOS DOS BENS MOVEIS OBJETO DA OPERACAO"}, 8, rootHasAnyTag(root, "bensMoveis", "bemMovel", "cNCMBemMovel")},
		{"Operações de Condomínios", []string{"OPERACOES DE CONDOMINIOS", "DADOS DAS OPERACOES DE CONDOMINIOS"}, 9, rootHasAnyTag(root, "condominios", "gCobranca", "gDesconto")},
		{"Tributação Federal (Exceto CBS)", []string{"TRIBUTACAO FEDERAL (EXCETO CBS)", "TRIBUTACAO FEDERAL"}, 10, true},
		{"Tributação IBS/CBS", []string{"TRIBUTACAO IBS / CBS", "TRIBUTACAO IBS/CBS", "IBS/CBS"}, 11, true},
		{"Simples Nacional", []string{"SIMPLES NACIONAL", "DADOS DO SIMPLES NACIONAL"}, 12, opSimpNac != "" && opSimpNac != "1"},
		{"Valor Total da NFS-e", []string{"VALOR TOTAL DA NFS-E", "DADOS DO VALOR TOTAL DA NFS-E"}, 13, true},
		{"Informações Complementares", []string{"INFORMACOES COMPLEMENTARES", "DADOS DE INFORMACOES COMPLEMENTARES"}, 14, true},
		{"Canhoto", []string{"CANHOTO"}, 15, false},
	}
	clusters := buildTextClusters(p)
	found := make([]struct {
		name string
		y    float64
	}, 0, len(blocks))
	for _, b := range blocks {
		bestY := math.Inf(-1)
		present := false
		for _, c := range clusters {
			cKey := textKey(c.text)
			for _, alt := range b.titles {
				if cKey == textKey(alt) {
					if !present || c.y > bestY {
						bestY = c.y
					}
					present = true
					break
				}
			}
		}
		if !present && b.req {
			problems = append(problems, fmt.Sprintf("Anexo II: bloco %s ausente", b.name))
		}
		if present {
			found = append(found, struct {
				name string
				y    float64
			}{b.name, bestY})
		}
	}
	// Verifica se a ordem vertical observada respeita o Anexo II.
	for i := 1; i < len(found); i++ {
		if found[i].y > found[i-1].y+2.0 {
			problems = append(problems, fmt.Sprintf("Anexo II: bloco %s fora da ordem prevista (deve vir após %s)", found[i].name, found[i-1].name))
		}
	}

	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass("DANFSe Especial segue o Anexo II (blocos, ordem e ausência de ISSQN/Inscrição Municipal)")
}

func mustParseXML(xmlData []byte) *xmlNode {
	root, err := parseXMLNode(xmlData)
	if err != nil {
		return nil
	}
	return root
}

func checkP18For(v Version) CheckFunc {
	return func(doc *pdf.Document, xmlData []byte) Outcome {
		if v == Version103 && isEspecialDocXML(doc, xmlData) {
			return checkEspecialLayout(doc, xmlData)
		}
		return checkP18(doc, xmlData)
	}
}

func checkP10For(v Version) CheckFunc {
	return func(doc *pdf.Document, xmlData []byte) Outcome {
		return checkP10(doc, xmlData)
	}
}
