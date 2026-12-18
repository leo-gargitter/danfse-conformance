package rules

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
)

type xmlNode struct {
	tag      string
	attrs    map[string]string
	text     string
	children []*xmlNode
}

func parseXMLNode(data []byte) (*xmlNode, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("XML da NFS-e ausente")
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("XML inválido: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &xmlNode{tag: t.Name.Local, attrs: map[string]string{}}
			for _, a := range t.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			if len(stack) > 0 {
				stack[len(stack)-1].children = append(stack[len(stack)-1].children, n)
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("XML sem elemento raiz")
	}
	return root, nil
}

func (n *xmlNode) hasTag(tag string) bool {
	if n == nil {
		return false
	}
	if n.tag == tag {
		return true
	}
	for _, c := range n.children {
		if c.hasTag(tag) {
			return true
		}
	}
	return false
}

func (n *xmlNode) values(tag string) []string {
	var out []string
	var walk func(*xmlNode)
	walk = func(cur *xmlNode) {
		if cur == nil {
			return
		}
		if cur.tag == tag {
			if v := strings.TrimSpace(cur.text); v != "" {
				out = append(out, v)
			}
		}
		for _, c := range cur.children {
			walk(c)
		}
	}
	walk(n)
	return out
}

func (n *xmlNode) leaves() map[string][]string {
	out := map[string][]string{}
	var walk func(*xmlNode)
	walk = func(cur *xmlNode) {
		if cur == nil {
			return
		}
		if len(cur.children) == 0 {
			if v := strings.TrimSpace(cur.text); v != "" {
				out[cur.tag] = append(out[cur.tag], v)
			}
		}
		for _, c := range cur.children {
			walk(c)
		}
	}
	walk(n)
	return out
}

func (n *xmlNode) find(tag string) *xmlNode {
	if n == nil {
		return nil
	}
	if n.tag == tag {
		return n
	}
	for _, c := range n.children {
		if found := c.find(tag); found != nil {
			return found
		}
	}
	return nil
}

func pageTextLines(p pdf.Page) []string {
	type line struct {
		y    float64
		runs []pdf.TextRun
	}
	var lines []*line
	for _, t := range p.TextRuns {
		if strings.TrimSpace(t.Text) == "" {
			continue
		}
		var found *line
		for _, ln := range lines {
			if math.Abs(ln.y-t.Y) <= 1.0 {
				found = ln
				break
			}
		}
		if found == nil {
			found = &line{y: t.Y}
			lines = append(lines, found)
		}
		found.runs = append(found.runs, t)
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].y > lines[j].y })
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		sort.SliceStable(ln.runs, func(i, j int) bool { return ln.runs[i].X < ln.runs[j].X })
		parts := make([]string, 0, len(ln.runs))
		for _, r := range ln.runs {
			parts = append(parts, r.Text)
		}
		out = append(out, strings.Join(parts, " "))
	}
	return out
}

func docRawText(doc *pdf.Document) string {
	var parts []string
	for _, p := range doc.Pages {
		parts = append(parts, pageTextLines(p)...)
	}
	return strings.Join(parts, "\n")
}

func printedDoc(doc *pdf.Document) *pdf.Document {
	if doc == nil {
		return nil
	}
	out := &pdf.Document{Pages: make([]pdf.Page, len(doc.Pages))}
	for i, p := range doc.Pages {
		out.Pages[i] = p
		out.Pages[i].TextRuns = printedTextRuns(p)
	}
	return out
}

func docNormalizedText(doc *pdf.Document) string {
	return normalizeText(docRawText(doc))
}

func containsAnyNormalized(text string, alts []string) bool {
	for _, alt := range alts {
		if strings.Contains(text, normalizeText(alt)) {
			return true
		}
	}
	return false
}

type fieldRequirement struct {
	name    string
	alts    []string
	xmlTags []string
}

type blockRequirement struct {
	name        string
	title       string
	altTitles   []string
	fields      []fieldRequirement
	optionalTag string
}

var minimumBlockFields = []blockRequirement{
	{
		name:  "Identificação",
		title: "IDENTIFICACAO",
		fields: []fieldRequirement{
			{"Chave de acesso", []string{"CHAVE DE ACESSO"}, nil},
			{"Número", []string{"NFS-E", "NUMERO"}, nil},
			{"Competência", []string{"COMPETENCIA"}, nil},
			{"Data", []string{"DATA"}, nil},
		},
	},
	{
		name:  "Prestador",
		title: "PRESTADOR",
		fields: []fieldRequirement{
			{"CNPJ/CPF", []string{"CNPJ", "CPF"}, nil},
			{"Nome/Razão social", []string{"NOME", "RAZAO SOCIAL"}, nil},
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
		name:  "Tomador",
		title: "TOMADOR",
		fields: []fieldRequirement{
			{"CNPJ/CPF", []string{"CNPJ", "CPF"}, nil},
			{"Nome/Razão social", []string{"NOME", "RAZAO SOCIAL"}, nil},
		},
	},
	{
		name:        "Destinatário",
		title:       "DESTINATARIO",
		optionalTag: "dest",
		fields: []fieldRequirement{
			{"CNPJ/CPF", []string{"CNPJ", "CPF"}, nil},
			{"Nome/Razão social", []string{"NOME", "RAZAO SOCIAL"}, nil},
		},
	},
	{
		name:        "Intermediário",
		title:       "INTERMEDIARIO",
		optionalTag: "interm",
		fields: []fieldRequirement{
			{"CNPJ/CPF", []string{"CNPJ", "CPF"}, nil},
			{"Nome/Razão social", []string{"NOME", "RAZAO SOCIAL"}, nil},
		},
	},
	{
		name:  "Serviço",
		title: "SERVICO",
		fields: []fieldRequirement{
			{"Descrição", []string{"DESCRICAO", "XDESCSERV"}, nil},
			{"Código de tributação nacional", []string{"CODIGO DE TRIBUTACAO NACIONAL", "C TRIB NAC", "TRIBUTACAO NACIONAL"}, nil},
			{"NBS", []string{"NBS"}, nil},
			{"Descrição do Código da Atividade do Simples Nacional", []string{
				"CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
				"DESCRICAO DO CODIGO DA ATIVIDADE DO SIMPLES NACIONAL",
				"DESCRICAO DA ATIVIDADE DO SIMPLES NACIONAL",
				"ATIVIDADE DO SIMPLES NACIONAL",
			}, []string{"cAtvSN"}},
		},
	},
	{
		name:  "ISSQN",
		title: "ISSQN",
		fields: []fieldRequirement{
			{"Base de cálculo", []string{"BASE DE CALCULO"}, nil},
			{"Alíquota", []string{"ALIQUOTA"}, nil},
			{"Valor do ISSQN", []string{"VALOR DO ISSQN", "VALOR ISSQN"}, nil},
		},
	},
	{
		name:  "Federal",
		title: "TRIBUTOS FEDERAIS",
		fields: []fieldRequirement{
			{"PIS", []string{"PIS"}, nil},
			{"COFINS", []string{"COFINS"}, nil},
			{"IRRF", []string{"IRRF"}, nil},
		},
	},
	{
		name:  "IBS/CBS",
		title: "IBS/CBS",
		fields: []fieldRequirement{
			{"IBS", []string{"IBS"}, nil},
			{"CBS", []string{"CBS"}, nil},
		},
	},
	{
		name:      "Totais",
		title:     "TOTAIS",
		altTitles: []string{"VALOR TOTAL DA NFS-E", "DADOS DO VALOR TOTAL DA NFS-E"},
		fields: []fieldRequirement{
			{"Valor do serviço", []string{"VALOR DO SERVICO", "VALOR BRUTO", "VALOR TOTAL"}, nil},
			{"Valor líquido", []string{"VALOR LIQUIDO"}, nil},
		},
	},
	{
		name:  "Complementares",
		title: "COMPLEMENTARES",
		fields: []fieldRequirement{
			{"Informações complementares", []string{"INFORMACOES COMPLEMENTARES", "COMPLEMENTARES"}, nil},
		},
	},
}

var simplesNacionalBlock = blockRequirement{
	name:  "Dados do Simples Nacional",
	title: "SIMPLES NACIONAL",
	fields: []fieldRequirement{
		{"Receita Bruta no Simples Nacional", []string{"RECEITA BRUTA NO SIMPLES NACIONAL", "RECEITA BRUTA"}, nil},
		{"Alíquota Total do IBS no Simples Nacional", []string{"ALIQ. TOTAL DO IBS NO SIMPLES NACIONAL", "ALIQ. TOTAL DO IBS", "ALIQUOTA TOTAL DO IBS"}, nil},
		{"Valor Apurado do IBS no Simples Nacional", []string{"VALOR APURADO DO IBS NO SIMPLES NACIONAL", "VALOR APURADO DO IBS"}, nil},
		{"Alíquota da CBS no Simples Nacional", []string{"ALIQ. DA CBS NO SIMPLES NACIONAL", "ALIQ. DA CBS", "ALIQUOTA DA CBS"}, nil},
		{"Valor Apurado da CBS no Simples Nacional", []string{"VALOR APURADO DA CBS NO SIMPLES NACIONAL", "VALOR APURADO DA CBS"}, nil},
	},
}

func firstXMLValue(root *xmlNode, tag string) string {
	if root == nil {
		return ""
	}
	vals := root.values(tag)
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(vals[0])
}

func rootHasValueAnyTag(root *xmlNode, tags ...string) bool {
	for _, tag := range tags {
		if firstXMLValue(root, tag) != "" {
			return true
		}
	}
	return false
}

func blockTitlePresent(doc *pdf.Document, names ...string) bool {
	want := make(map[string]bool, len(names))
	for _, name := range names {
		want[trimLabelName(normalizeText(name))] = true
	}
	for _, p := range doc.Pages {
		for _, line := range pageTextLines(p) {
			if want[trimLabelName(normalizeText(line))] {
				return true
			}
		}
		for _, t := range p.TextRuns {
			if want[trimLabelName(normalizeText(t.Text))] {
				return true
			}
		}
	}
	return false
}

func simplesNacionalTitlePresent(doc *pdf.Document) bool {
	return blockTitlePresent(doc, "SIMPLES NACIONAL", "DADOS DO SIMPLES NACIONAL")
}

func checkSimplesNacionalFields(doc *pdf.Document, text string) []string {
	if !simplesNacionalTitlePresent(doc) {
		return []string{fmt.Sprintf("bloco %s ausente", simplesNacionalBlock.name)}
	}
	var missing []string
	for _, field := range simplesNacionalBlock.fields {
		if !containsAnyNormalized(text, field.alts) {
			missing = append(missing, fmt.Sprintf("%s: %s ausente", simplesNacionalBlock.name, field.name))
		}
	}
	return missing
}

func checkP15For(v Version) CheckFunc {
	return func(doc *pdf.Document, xmlData []byte) Outcome {
		return checkP15Version(doc, xmlData, v)
	}
}

func checkP15Version(doc *pdf.Document, xmlData []byte, v Version) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	root, err := parseXMLNode(xmlData)
	if err != nil {
		return fail(err.Error())
	}
	if v == Version103 && isEspecialDocXML(doc, xmlData) {
		return checkP15Especial(doc, root)
	}
	text := docNormalizedText(doc)
	var missing []string
	for _, block := range minimumBlockFields {
		if block.optionalTag != "" && !root.hasTag(block.optionalTag) {
			continue
		}
		titles := []string{block.title}
		if v == Version103 {
			titles = append(titles, block.altTitles...)
		}
		titlePresent := false
		for _, title := range titles {
			if norm := normalizeText(title); norm != "" && strings.Contains(text, norm) {
				titlePresent = true
				break
			}
		}
		if !titlePresent && containsAnyNormalized(text, []string{block.name}) {
			titlePresent = true
		}
		if !titlePresent {
			missing = append(missing, fmt.Sprintf("bloco %s ausente", block.name))
			continue
		}
		if v == Version103 && block.name == "ISSQN" && m14NotSubjectISSQN(root) && !isEspecialDocXML(doc, xmlData) {
			continue
		}
		for _, field := range block.fields {
			if len(field.xmlTags) > 0 {
				if v != Version103 || !rootHasValueAnyTag(root, field.xmlTags...) {
					continue
				}
			}
			if !containsAnyNormalized(text, field.alts) {
				missing = append(missing, fmt.Sprintf("%s: %s ausente", block.name, field.name))
			}
		}
	}
	if v == Version103 {
		opSimpNac := firstXMLValue(root, "opSimpNac")
		if opSimpNac == "1" {
			if simplesNacionalTitlePresent(doc) {
				missing = append(missing, checkSimplesNacionalFields(doc, text)...)
			}
		} else {
			missing = append(missing, checkSimplesNacionalFields(doc, text)...)
		}
	}
	if v == Version103 && !isEspecialDocXML(doc, xmlData) {
		missing = append(missing, m14P15Problems(doc, root)...)
	}
	if len(missing) > 0 {
		return fail("campos mínimos ausentes: " + strings.Join(missing, "; "))
	}
	if v == Version103 {
		return pass("campos mínimos de todos os blocos presentes (NT 1.03, inclui Simples Nacional)")
	}
	return pass("campos mínimos de todos os blocos presentes")
}

var suppressionMarkers = []string{
	"NAO INFORMADO",
	"NAO INFORMADA",
	"NAO INFORMADOS",
	"NAO CONSTA",
	"NAO HA ",
	"NAO HA",
	"SEM INFORMACAO",
	"SEM INFORMACOES",
	"SEM DADOS",
	"SUPRIMID",
	"NAO APLICAVEL",
	"NAO POSSUI",
	"DESTINATARIO E O TOMADOR",
	"DESTINATARIO = TOMADOR",
	"DESTINATARIO IGUAL AO TOMADOR",
	"IGUAL AO TOMADOR",
	"MESMO QUE O TOMADOR",
}

func hasSuppressionMarker(s string) bool {
	norm := normalizeText(s)
	for _, m := range suppressionMarkers {
		if strings.Contains(norm, m) {
			return true
		}
	}
	return false
}

func blockContextText(p pdf.Page, titleRuns []pdf.TextRun) string {
	var parts []string
	for _, title := range titleRuns {
		var candidates []pdf.TextRun
		for _, t := range p.TextRuns {
			dy := title.Y - t.Y
			dx := math.Abs(t.X - title.X)
			if dy >= -6 && dy <= 80 && dx <= 360 {
				candidates = append(candidates, t)
			}
		}
		sort.SliceStable(candidates, func(i, j int) bool {
			if math.Abs(candidates[i].Y-candidates[j].Y) <= 0.5 {
				return candidates[i].X < candidates[j].X
			}
			return candidates[i].Y > candidates[j].Y
		})
		for _, t := range candidates {
			if t.Y < title.Y-0.5 && isBlockTitle(normalizeText(t.Text)) {
				break
			}
			parts = append(parts, t.Text)
		}
	}
	return strings.Join(parts, " ")
}

func checkP16For(v Version) CheckFunc {
	return func(doc *pdf.Document, xmlData []byte) Outcome {
		return checkP16Version(doc, xmlData, v)
	}
}

func checkP16Version(doc *pdf.Document, xmlData []byte, v Version) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	root, err := parseXMLNode(xmlData)
	if err != nil {
		return fail(err.Error())
	}
	if v == Version103 && isEspecialDocXML(doc, xmlData) {
		return checkP16Especial(doc, root)
	}
	p := doc.Pages[0]
	var problems []string

	suppressible := []struct {
		name   string
		phrase string
		xmlTag string
		values []string
	}{
		{"Destinatário", "DESTINATARIO", "dest", []string{"CNPJ", "CPF", "xNome"}},
		{"Intermediário", "INTERMEDIARIO", "interm", []string{"CNPJ", "CPF", "xNome"}},
	}
	alnumUpper := normalizeAlnum(strings.ToUpper(docRawText(doc)))

	for _, block := range suppressible {
		titleRuns := findPhraseRuns(p, block.phrase)
		xmlPresent := root.hasTag(block.xmlTag)
		mentionsSuppression := false
		for _, t := range titleRuns {
			if hasSuppressionMarker(t.Text) {
				mentionsSuppression = true
				break
			}
		}
		context := blockContextText(p, titleRuns)
		if hasSuppressionMarker(context) {
			mentionsSuppression = true
		}
		if xmlPresent {
			if len(titleRuns) == 0 {
				problems = append(problems, fmt.Sprintf("bloco %s presente no XML ausente no PDF", block.name))
				continue
			}
			if mentionsSuppression {
				problems = append(problems, fmt.Sprintf("bloco %s presente no XML foi suprimido indevidamente", block.name))
				continue
			}
			node := root.find(block.xmlTag)
			foundData := false
			for _, tag := range block.values {
				for _, v := range node.values(tag) {
					norm := normalizeAlnum(strings.ToUpper(v))
					if norm != "" && strings.Contains(alnumUpper, norm) {
						foundData = true
						break
					}
				}
				if foundData {
					break
				}
			}
			if node != nil && !foundData {
				problems = append(problems, fmt.Sprintf("dados do bloco %s não conferem com o XML", block.name))
			}
			continue
		}
		if len(titleRuns) > 0 {
			if !mentionsSuppression {
				problems = append(problems, fmt.Sprintf("bloco %s suprimido sem texto de substituição", block.name))
			}
			continue
		}
		if !mentionsSuppression {
			problems = append(problems, fmt.Sprintf("bloco %s suprimido sem texto de substituição", block.name))
		}
	}

	if v == Version103 {
		opSimpNac := firstXMLValue(root, "opSimpNac")
		if opSimpNac != "1" && !simplesNacionalTitlePresent(doc) {
			problems = append(problems, fmt.Sprintf(
				"bloco Simples Nacional ausente no PDF (opSimpNac=%q; supressível apenas quando opSimpNac=1, NT 2.3.3)",
				opSimpNac))
		}
	}

	// O canhoto é opcional: sua ausência não é violação, e quando presente
	// deve apenas respeitar o formato do documento.
	_ = findPhraseRuns(p, "CANHOTO")

	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	if v == Version103 {
		return pass("supressões respeitam os textos de substituição (NT 1.03, inclui 2.3.3); canhoto opcional")
	}
	return pass("supressões respeitam os textos de substituição; canhoto opcional")
}

func normalizeAlnum(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatBRDecimal(raw string) (string, string, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return "", "", false
	}
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}
	fixed := strconv.FormatFloat(f, 'f', 2, 64)
	parts := strings.SplitN(fixed, ".", 2)
	intPart := parts[0]
	frac := parts[1]
	var grouped strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(r)
	}
	withThousands := sign + grouped.String() + "," + frac
	withoutThousands := sign + intPart + "," + frac
	return withThousands, withoutThousands, true
}

func hasFormattedValue(text string, raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return true
	}
	withThousands, withoutThousands, ok := formatBRDecimal(raw)
	if !ok {
		if strings.Contains(text, raw) {
			return true
		}
		return strings.Contains(normalizeText(text), normalizeText(raw))
	}
	if strings.Contains(text, withThousands) || strings.Contains(text, withoutThousands) {
		return true
	}
	// Alguns documentos repetem o valor no formato de origem.
	if strings.Contains(text, raw) {
		return true
	}
	return false
}

func containsAnyDescription(raw string, alts []string) bool {
	key := textKey(raw)
	for _, alt := range alts {
		k := textKey(alt)
		if k != "" && strings.Contains(key, k) {
			return true
		}
	}
	return false
}

func normalizeAtvSNCode(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

func regApIBSCBSSNDescriptions(value string) []string {
	switch strings.TrimSpace(value) {
	case "1":
		return []string{
			"IBS e CBS apurados pelo SN",
			"IBS e CBS apurados pelo Simples Nacional",
		}
	case "2":
		return []string{
			"CBS apurada pelo SN e IBS apurado pelo regime regular",
			"CBS apurada pelo Simples Nacional e IBS apurado pelo regime regular",
		}
	case "3":
		return []string{
			"IBS e CBS apurados pelo regime regular",
		}
	}
	return nil
}

func cAtvSNDescriptions(value string) []string {
	switch normalizeAtvSNCode(value) {
	case "07":
		return []string{
			"Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS, tributados exclusivamente pelo Anexo III",
			"Prestação de serviços, cessão de direitos, de uso ou de espaço com incidência do ISS",
			"Serviços com incidência do ISS tributados exclusivamente pelo Anexo III",
		}
	case "08":
		return []string{
			"Prestação de serviços contábeis autorizados a pagar o ISS em valor fixo em guia do Município - Anexo III",
			"Serviços contábeis autorizados a pagar o ISS em valor fixo",
		}
	case "09":
		return []string{
			"Prestação de serviços - Sujeitos ao Fator R - Anexo III ou V",
			"Sujeitos ao Fator R",
			"Fator R",
		}
	case "10":
		return []string{
			"Prestação de serviços de transporte municipal rodoviário, metroviário, ferroviário e aquaviário de passageiros relacionados no subitem 16.01 da lista anexa à LC 116/2003 - Anexo III",
			"transporte municipal rodoviário, metroviário, ferroviário e aquaviário de passageiros",
		}
	case "11":
		return []string{
			"Locação de bens móveis e operações com serviços, bens imateriais e direitos, inclusive com bens imóveis, sem incidência de ISS - Anexo III",
			"Locação de bens móveis e operações com serviços, bens imateriais e direitos",
		}
	case "12":
		return []string{
			"Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo III",
			"construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo III",
		}
	case "13":
		return []string{
			"Prestação de serviços da área da construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo IV",
			"construção civil relacionados nos subitens 7.02 e 7.05 da lista anexa à LC 116/2003 - Anexo IV",
		}
	case "14":
		return []string{
			"Prestação de serviços - Anexo IV",
			"Prestação de serviços Anexo IV",
		}
	case "90", "99":
		return []string{
			"Operações não tributadas",
			"Operações não tributáveis",
		}
	}
	return nil
}

var (
	reDateBR    = regexp.MustCompile(`\b\d{2}/\d{2}/\d{4}\b`)
	reCNPJ      = regexp.MustCompile(`(?i)\b[0-9A-Z]{2}\.[0-9A-Z]{3}\.[0-9A-Z]{3}/[0-9A-Z]{4}-[0-9A-Z]{2}\b`)
	reCPF       = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b`)
	reCNPJPlain = regexp.MustCompile(`\b\d{14}\b`)
)

func formatDateBR(iso string) (string, bool) {
	iso = strings.TrimSpace(iso)
	if len(iso) < 10 {
		return "", false
	}
	datePart := iso[:10]
	if len(datePart) != 10 || datePart[4] != '-' || datePart[7] != '-' {
		return "", false
	}
	y, err1 := strconv.Atoi(datePart[0:4])
	m, err2 := strconv.Atoi(datePart[5:7])
	d, err3 := strconv.Atoi(datePart[8:10])
	if err1 != nil || err2 != nil || err3 != nil {
		return "", false
	}
	if m < 1 || m > 12 || d < 1 || d > 31 || y < 1900 {
		return "", false
	}
	return fmt.Sprintf("%02d/%02d/%04d", d, m, y), true
}

func checkP17For(v Version) CheckFunc {
	return func(doc *pdf.Document, xmlData []byte) Outcome {
		return checkP17Version(doc, xmlData, v)
	}
}

func checkP17Version(doc *pdf.Document, xmlData []byte, v Version) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	root, err := parseXMLNode(xmlData)
	if err != nil {
		return fail(err.Error())
	}
	leaves := root.leaves()
	visibleDoc := printedDoc(doc)
	raw := docRawText(visibleDoc)
	alnumUpper := normalizeAlnum(strings.ToUpper(raw))
	var problems []string
	// NT 2.1.13: o documento imprime o conteúdo informado pelo contribuinte, não
	// nomes internos de campos do leiaute (ex.: vCalcAjusteBCISSQN, tpAjusteBC).
	if internos := nomesInternosDeCamposImpressos(visibleDoc); len(internos) > 0 {
		problems = append(problems, "nomes internos de campos do leiaute impressos no documento: "+strings.Join(internos, ", "))
	}

	idTags := []string{"CNPJ", "CPF", "nNFSe", "nDPS", "nDFSe", "serie"}
	expectedIDs := map[string]bool{}
	for _, tag := range idTags {
		for _, v := range leaves[tag] {
			norm := normalizeAlnum(strings.ToUpper(v))
			if tag == "CNPJ" || tag == "CPF" {
				expectedIDs[norm] = true
			}
			if norm == "" {
				continue
			}
			if !strings.Contains(alnumUpper, norm) {
				problems = append(problems, fmt.Sprintf("%s do XML (%s) não encontrado no PDF", tag, v))
			}
		}
	}

	moneyTags := []string{
		"vServ", "vLiq", "vBC", "vISSQN", "vTotalRet", "vCalcAjusteBCISSQN",
		"vCalcAjusteBCIBSCBS", "vDescIncond", "vTotDoc", "vAjusteAplic",
		"vBCPisCofins", "vPis", "vCofins", "vRetIRRF", "vTotTribFed",
		"vTotTribEst", "vTotTribMun", "vTotNF", "vIBSTot", "vIBSUF",
		"vIBSMun", "vCBS",
	}
	rateTags := []string{
		"pAliqAplic", "pAliqPis", "pAliqCofins", "pIBSUF", "pAliqEfetUF",
		"pIBSMun", "pAliqEfetMun", "pCBS", "pAliqEfetCBS",
	}
	if v == Version103 {
		moneyTags = append(moneyTags, "vReceitaBrutaSN", "vIBSSN", "vCBSSN")
		rateTags = append(rateTags, "pIBSSN", "pCBSSN")
		if isEspecialDocXML(doc, xmlData) {
			moneyTags = append(moneyTags,
				"vTotOper", "vDescIncondTot", "vDescCondTot", "vCobranca", "vDesconto",
				"vRetCP", "vRetCSLL", "vRetCSL")
			rateTags = append(rateTags, "pCopropr")
		}
	}
	m14Check := v == Version103 && !isEspecialDocXML(doc, xmlData)
	skipPisCofins := m14Check && (m14CompetenciaYear(root) > 2026 || firstXMLValue(root, "tpRetPisCofins") == "1")
	noDPSIBSCBS := m14Check && !m14HasDPSIBSCBS(root)
	seenExpected := map[string]bool{}
	for _, tags := range [][]string{moneyTags, rateTags} {
		for _, tag := range tags {
			if skipPisCofins && (tag == "vPis" || tag == "vCofins") {
				continue
			}
			if m14Check && (tag == "vCalcAjusteBCISSQN" || tag == "vCalcAjusteBCIBSCBS") {
				continue
			}
			if noDPSIBSCBS && tag == "vTotNF" {
				continue
			}
			for _, v := range leaves[tag] {
				key := tag + "=" + v
				if seenExpected[key] {
					continue
				}
				seenExpected[key] = true
				if !hasFormattedValue(raw, v) {
					wbr, _, _ := formatBRDecimal(v)
					label := wbr
					if label == "" {
						label = v
					}
					problems = append(problems, fmt.Sprintf("%s do XML (%s) não encontrado no PDF", tag, label))
				}
			}
		}
	}

	if v == Version103 {
		for _, value := range leaves["regApIBSCBSSN"] {
			alts := regApIBSCBSSNDescriptions(value)
			if len(alts) > 0 {
				if !containsAnyDescription(raw, alts) {
					problems = append(problems, fmt.Sprintf("regApIBSCBSSN do XML (%s) não encontrado no PDF (esperado: %s)", value, alts[0]))
				}
				continue
			}
			if !strings.Contains(normalizeAlnum(strings.ToUpper(raw)), normalizeAlnum(strings.ToUpper(value))) {
				problems = append(problems, fmt.Sprintf("regApIBSCBSSN do XML (%s) não encontrado no PDF", value))
			}
		}
		for _, value := range leaves["cAtvSN"] {
			alts := cAtvSNDescriptions(value)
			if len(alts) > 0 {
				if !containsAnyDescription(raw, alts) {
					problems = append(problems, fmt.Sprintf("cAtvSN do XML (%s) não encontrado no PDF (esperado: %s)", value, alts[0]))
				}
				continue
			}
			code := normalizeAtvSNCode(value)
			if !strings.Contains(normalizeAlnum(strings.ToUpper(raw)), code) {
				problems = append(problems, fmt.Sprintf("cAtvSN do XML (%s) não encontrado no PDF", value))
			}
		}
	}

	dateTags := []string{"dhProc", "dhEmi", "dCompet", "dtEmiDoc"}
	if v == Version103 && isEspecialDocXML(doc, xmlData) {
		dateTags = append(dateTags, "dVencOrig", "dVencOri")
	}
	allowedDates := map[string]bool{}
	seenDates := map[string]bool{}
	for _, tag := range dateTags {
		for _, v := range leaves[tag] {
			br, ok := formatDateBR(v)
			if !ok {
				continue
			}
			allowedDates[br] = true
			key := tag + "=" + br
			if seenDates[key] {
				continue
			}
			seenDates[key] = true
			if !strings.Contains(raw, br) && !strings.Contains(raw, v[:10]) {
				problems = append(problems, fmt.Sprintf("%s do XML (%s) não encontrado no PDF", tag, br))
			}
		}
	}

	// Nada inventado: identificadores e datas impressos devem existir no XML.
	for _, match := range reCNPJ.FindAllString(raw, -1) {
		norm := normalizeAlnum(match)
		if !expectedIDs[norm] {
			problems = append(problems, fmt.Sprintf("CNPJ impresso não consta no XML: %s", match))
		}
	}
	for _, match := range reCPF.FindAllString(raw, -1) {
		norm := normalizeAlnum(match)
		if !expectedIDs[norm] {
			problems = append(problems, fmt.Sprintf("CPF impresso não consta no XML: %s", match))
		}
	}
	for _, match := range reCNPJPlain.FindAllString(raw, -1) {
		if !expectedIDs[match] {
			problems = append(problems, fmt.Sprintf("identificador impresso não consta no XML: %s", match))
		}
	}
	for _, match := range reDateBR.FindAllString(raw, -1) {
		if !allowedDates[match] {
			problems = append(problems, fmt.Sprintf("data impressa não consta no XML: %s", match))
		}
	}

	if m14Check {
		problems = append(problems, m14P17Problems(visibleDoc, root)...)
	}
	if len(problems) > 0 {
		return fail(withHiddenTextNote(strings.Join(problems, "; "), doc))
	}
	return pass(withHiddenTextNote("valores impressos conferem com o XML", doc))
}

// nomesInternosDeCamposImpressos procura, no texto impresso, camelCase de campos
// do leiaute da NFS-e que não podem aparecer no DANFSe (NT 2.1.13).
func nomesInternosDeCamposImpressos(doc *pdf.Document) []string {
	if doc == nil {
		return nil
	}
	var sb strings.Builder
	for _, pg := range doc.Pages {
		for _, t := range printedTextRuns(pg) {
			sb.WriteString(t.Text)
		}
	}
	texto := strings.ToUpper(strings.NewReplacer(" ", "", "\n", "", "\t", "").Replace(sb.String()))
	proibidos := []string{"VCALCAJUSTEBCISSQN", "VCALCAJUSTEBCIBSCBS", "VAJUSTEAPLIC", "TPAJUSTEBC", "VTOTDOC"}
	var achados []string
	for _, tok := range proibidos {
		if strings.Contains(texto, tok) {
			achados = append(achados, tok)
		}
	}
	return achados
}
