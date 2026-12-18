package rules

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

const ptPerCm = 28.3464567

// Outcome é o resultado da avaliação de uma regra.
type Outcome struct {
	Status   report.Status
	Evidence string
}

// CheckFunc avalia uma regra contra o PDF interpretado e o XML da NFS-e.
type CheckFunc func(doc *pdf.Document, xmlData []byte) Outcome

func pass(evidence string) Outcome {
	return Outcome{Status: report.StatusPass, Evidence: evidence}
}

func fail(evidence string) Outcome {
	return Outcome{Status: report.StatusFail, Evidence: evidence}
}

// Evaluate executa a regra e devolve um resultado de relatório.
func (r Rule) Evaluate(doc *pdf.Document, xmlData []byte) report.RuleResult {
	res := report.RuleResult{
		ID:          r.ID,
		Section:     r.Section,
		Severity:    r.Severity,
		Description: r.Description,
	}
	if r.Check == nil {
		res.Status = report.StatusSkip
		res.Evidence = "regra ainda não implementada"
		return res
	}
	out := r.Check(doc, xmlData)
	if out.Status == "" {
		out.Status = report.StatusPass
	}
	res.Status = out.Status
	res.Evidence = out.Evidence
	return res
}

func checkP01(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil {
		return fail("PDF não interpretado")
	}
	if len(doc.Pages) != 1 {
		return fail(fmt.Sprintf("PDF tem %d página(s), esperado exatamente 1", len(doc.Pages)))
	}
	return pass("PDF tem exatamente 1 página")
}

func effectiveSize(p pdf.Page) (w, h float64) {
	w, h = p.MediaBox.Width(), p.MediaBox.Height()
	if p.Rotate%180 == 90 {
		w, h = h, w
	}
	return w, h
}

func checkP02(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	const tol = 1.0
	const minW, minH = 595.0, 842.0
	for _, p := range doc.Pages {
		w, h := effectiveSize(p)
		if w >= h {
			return fail(fmt.Sprintf("página %d não está em retrato (%.1f×%.1f pt)", p.Number, w, h))
		}
		if w < minW-tol || h < minH-tol {
			return fail(fmt.Sprintf("página %d menor que A4 (%.1f×%.1f pt, mínimo 210×297 mm = 595×842 pt)", p.Number, w, h))
		}
	}
	p := doc.Pages[0]
	w, h := effectiveSize(p)
	return pass(fmt.Sprintf("retrato, %.1f×%.1f pt (≥ A4)", w, h))
}

func checkP03(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	const tolPt = 0.25
	minMargin := 0.15*ptPerCm - tolPt
	maxMargin := 0.20*ptPerCm + tolPt
	for _, p := range doc.Pages {
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		add := func(x, y float64) {
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
		for _, t := range p.TextRuns {
			if strings.TrimSpace(t.Text) == "" {
				continue
			}
			add(t.X, t.Y-t.Size*0.25)
			add(t.X, t.Y+t.Size*0.8)
		}
		for _, l := range p.Lines {
			add(l.X1, l.Y1)
			add(l.X2, l.Y2)
		}
		for _, r := range p.Rects {
			add(r.X, r.Y)
			add(r.X+r.Width, r.Y+r.Height)
		}
		for _, im := range p.Images {
			add(im.X, im.Y)
			add(im.X+im.Width, im.Y+im.Height)
		}
		if math.IsInf(minX, 1) {
			return fail(fmt.Sprintf("página %d sem corpo impresso", p.Number))
		}
		left := minX - p.MediaBox.X0
		right := p.MediaBox.X1 - maxX
		bottom := minY - p.MediaBox.Y0
		top := p.MediaBox.Y1 - maxY
		for _, m := range []struct {
			name string
			val  float64
		}{
			{"esquerda", left}, {"direita", right}, {"inferior", bottom}, {"superior", top},
		} {
			if m.val < minMargin || m.val > maxMargin {
				return fail(fmt.Sprintf("página %d margem %s = %.2f pt (%.3f cm), esperado 0,15–0,20 cm (%.2f–%.2f pt)",
					p.Number, m.name, m.val, m.val/ptPerCm, 0.15*ptPerCm, 0.20*ptPerCm))
			}
		}
	}
	return pass("margens entre 0,15 e 0,20 cm")
}

func isBorderLine(p pdf.Page, l pdf.Line) bool {
	const band = 12.0
	horizontal := math.Abs(l.Y1-l.Y2) <= 0.5 && math.Abs(l.X2-l.X1) >= p.MediaBox.Width()*0.5
	vertical := math.Abs(l.X1-l.X2) <= 0.5 && math.Abs(l.Y2-l.Y1) >= p.MediaBox.Height()*0.5
	if horizontal {
		return math.Abs(l.Y1-p.MediaBox.Y0) <= band || math.Abs(l.Y1-p.MediaBox.Y1) <= band
	}
	if vertical {
		return math.Abs(l.X1-p.MediaBox.X0) <= band || math.Abs(l.X1-p.MediaBox.X1) <= band
	}
	return false
}

func checkP04(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	const tol = 0.1
	for _, p := range doc.Pages {
		borderCount := 0
		for _, l := range p.Lines {
			if isBorderLine(p, l) {
				borderCount++
				if math.Abs(l.Width-1.0) > tol {
					return fail(fmt.Sprintf("página %d borda com largura %.2f pt, esperado 1 pt", p.Number, l.Width))
				}
				continue
			}
			if math.Abs(l.Width-0.5) > tol {
				return fail(fmt.Sprintf("página %d linha divisória com largura %.2f pt, esperado 0,5 pt", p.Number, l.Width))
			}
		}
		if borderCount == 0 {
			return fail(fmt.Sprintf("página %d sem borda de 1 pt", p.Number))
		}
	}
	return pass("borda de 1 pt e linhas divisórias de 0,5 pt")
}

func isGray5(c pdf.Color) bool {
	const target = 0.95
	const tol = 0.02
	return math.Abs(c.R-c.G) <= 0.01 && math.Abs(c.G-c.B) <= 0.01 && math.Abs(c.R-target) <= tol
}

func repairUTF8Mojibake(s string) string {
	hasHigh := false
	for _, r := range s {
		if r > 0xFF {
			return s
		}
		if r >= 0x80 {
			hasHigh = true
		}
	}
	if !hasHigh {
		return s
	}
	b := make([]byte, 0, len(s))
	for _, r := range s {
		if r > 0xFF {
			return s
		}
		b = append(b, byte(r))
	}
	if utf8.Valid(b) {
		return string(b)
	}
	return s
}

func normalizeText(s string) string {
	s = repairUTF8Mojibake(s)
	s = strings.Map(func(r rune) rune {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			return 'a'
		case 'é', 'è', 'ê', 'ë':
			return 'e'
		case 'í', 'ì', 'î', 'ï':
			return 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			return 'o'
		case 'ú', 'ù', 'û', 'ü':
			return 'u'
		case 'ç':
			return 'c'
		case '–', '—', '−':
			return '-'
		case 'Á', 'À', 'Â', 'Ã', 'Ä':
			return 'A'
		case 'É', 'È', 'Ê', 'Ë':
			return 'E'
		case 'Í', 'Ì', 'Î', 'Ï':
			return 'I'
		case 'Ó', 'Ò', 'Ô', 'Õ', 'Ö':
			return 'O'
		case 'Ú', 'Ù', 'Û', 'Ü':
			return 'U'
		case 'Ç':
			return 'C'
		}
		return r
	}, s)
	return strings.Join(strings.Fields(strings.ToUpper(s)), " ")
}

func glyphBox(t pdf.TextRun) (x0, y0, x1, y1 float64) {
	x0 = t.X
	x1 = t.X + math.Max(float64(len([]rune(t.Text)))*t.Size*0.5, t.Size*0.25)
	y0 = t.Y - t.Size*0.25
	y1 = t.Y + t.Size*0.85
	return
}

func isWhiteTextColor(c pdf.Color) bool {
	const whiteThreshold = 0.99
	return c.R >= whiteThreshold && c.G >= whiteThreshold && c.B >= whiteThreshold
}

func runInMediaBox(p pdf.Page, t pdf.TextRun) bool {
	x0, y0, x1, y1 := glyphBox(t)
	return x1 > p.MediaBox.X0 && x0 < p.MediaBox.X1 &&
		y1 > p.MediaBox.Y0 && y0 < p.MediaBox.Y1
}

func isPrintedTextRun(p pdf.Page, t pdf.TextRun) bool {
	return !isWhiteTextColor(t.Color) && runInMediaBox(p, t)
}

func printedTextRuns(p pdf.Page) []pdf.TextRun {
	runs := make([]pdf.TextRun, 0, len(p.TextRuns))
	for _, t := range p.TextRuns {
		if isPrintedTextRun(p, t) {
			runs = append(runs, t)
		}
	}
	return runs
}

func hiddenTextNote(doc *pdf.Document) string {
	if doc == nil {
		return ""
	}
	white, outside := 0, 0
	for _, p := range doc.Pages {
		for _, t := range p.TextRuns {
			if isWhiteTextColor(t.Color) {
				white++
			}
			if !runInMediaBox(p, t) {
				outside++
			}
		}
	}
	var parts []string
	if white > 0 {
		parts = append(parts, fmt.Sprintf("%d texto(s) branco(s) ignorado(s)", white))
	}
	if outside > 0 {
		parts = append(parts, fmt.Sprintf("%d texto(s) fora da MediaBox ignorado(s)", outside))
	}
	return strings.Join(parts, "; ")
}

func withHiddenTextNote(evidence string, doc *pdf.Document) string {
	note := hiddenTextNote(doc)
	if note == "" {
		return evidence
	}
	if evidence == "" {
		return note
	}
	return evidence + "; " + note
}

func rectBehind(r pdf.Rect, t pdf.TextRun) bool {
	tx0, ty0, _, ty1 := glyphBox(t)
	const tol = 1.0
	xOK := r.X-tol <= tx0 && tx0 <= r.X+r.Width+tol
	yOK := r.Y-tol <= ty1 && ty0 <= r.Y+r.Height+tol
	return xOK && yOK
}

func hasGrayBehind(rects []pdf.Rect, t pdf.TextRun) bool {
	for _, r := range rects {
		if rectBehind(r, t) {
			return true
		}
	}
	return false
}

func isAllUpperTitle(s string) bool {
	hasLetter := false
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		hasLetter = true
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return hasLetter
}

func isBlockTitle(norm string) bool {
	norm = trimLabelName(norm)
	// Conteúdo em caixa alta que apenas contém uma palavra de título (ex. um
	// endereço "RUA DO INTERMEDIARIO, 300, BELA VISTA") não é título de bloco.
	// Títulos de bloco da NT não têm dígitos, vírgula nem pontuação de frase.
	if strings.ContainsAny(norm, "0123456789,;.") || len([]rune(norm)) > 48 {
		return false
	}
	switch norm {
	case "SIMPLES NACIONAL", "DADOS DO SIMPLES NACIONAL",
		"DADOS DO VALOR TOTAL DA NFS-E", "VALOR TOTAL DA NFS-E",
		"DADOS DE INFORMACOES COMPLEMENTARES", "CANHOTO",
		"DADOS DA NFS-E", "FORNECEDOR", "ADQUIRENTE",
		"DESTINATARIO DA OPERACAO", "INTERMEDIARIO DA OPERACAO",
		"OPERACAO / FORNECIMENTO", "DADOS DA OPERACAO / FORNECIMENTO",
		"IMOVEIS OBJETO DA OPERACAO", "BENS MOVEIS OBJETO DA OPERACAO",
		"OPERACOES DE CONDOMINIOS", "TRIBUTACAO FEDERAL (EXCETO CBS)",
		"TRIBUTACAO IBS / CBS":
		return true
	}
	keywords := []string{
		"IDENTIFICACAO",
		"PRESTADOR DE SERVICOS",
		"TOMADOR DE SERVICOS",
		"DESTINATARIO",
		"INTERMEDIARIO",
		"SERVICO",
		"ISSQN",
		"TRIBUTOS FEDERAIS",
		"FEDERAL",
		"IBS/CBS",
		"TOTAIS",
		"COMPLEMENTARES",
		"EMITENTE DA NFS-E",
		"VALOR LIQUIDO DA NFS-E + IBS/CBS",
		"DADOS DA NFS-E",
		"FORNECEDOR",
		"ADQUIRENTE",
		"OPERACAO / FORNECIMENTO",
		"IMOVEIS OBJETO DA OPERACAO",
		"BENS MOVEIS OBJETO DA OPERACAO",
		"OPERACOES DE CONDOMINIOS",
		"TRIBUTACAO FEDERAL",
		"TRIBUTACAO IBS",
	}
	for _, k := range keywords {
		if strings.Contains(norm, k) {
			return true
		}
	}
	return false
}

func isHeaderText(norm string) bool {
	if strings.Contains(norm, "DANFSE V2.0") ||
		strings.Contains(norm, "DANFSE V2.1") ||
		strings.Contains(norm, "DANFSE ESPECIAL V1.0") ||
		strings.Contains(norm, "DOCUMENTO AUXILIAR DA NFS-E") ||
		strings.Contains(norm, "OPERACAO NAO SUJEITA AO ISSQN") ||
		strings.Contains(norm, "SEM VALIDADE JURIDICA") {
		return true
	}
	trimmed := trimLabelName(norm)
	return trimmed == "HOMOLOGACAO" || trimmed == "PRODUCAO"
}

func findPhraseRuns(p pdf.Page, phrase string) []pdf.TextRun {
	var matches []pdf.TextRun
	for _, t := range p.TextRuns {
		if strings.Contains(normalizeText(t.Text), phrase) {
			matches = append(matches, t)
		}
	}
	if len(matches) > 0 {
		return matches
	}
	// Fallback: junta runs com a mesma linha (mesmo Y) em ordem de X.
	type line struct {
		y    float64
		runs []pdf.TextRun
	}
	var lines []*line
	for _, t := range p.TextRuns {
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
	for _, ln := range lines {
		for i := 1; i < len(ln.runs); i++ {
			for j := i; j > 0 && ln.runs[j].X < ln.runs[j-1].X; j-- {
				ln.runs[j], ln.runs[j-1] = ln.runs[j-1], ln.runs[j]
			}
		}
		var sb strings.Builder
		for _, r := range ln.runs {
			sb.WriteString(r.Text)
			sb.WriteByte(' ')
		}
		if strings.Contains(normalizeText(sb.String()), phrase) {
			matches = append(matches, ln.runs...)
		}
	}
	return matches
}

func checkP05(doc *pdf.Document, xmlData []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	if isEspecialDocXML(doc, xmlData) {
		return checkP05Especial(doc, xmlData)
	}
	p := doc.Pages[0]
	var grayRects []pdf.Rect
	for _, r := range p.Rects {
		if r.Width > 0 && r.Height > 0 && isGray5(r.Color) {
			grayRects = append(grayRects, r)
		}
	}
	var problems []string

	headerRuns := make([]pdf.TextRun, 0)
	for _, t := range p.TextRuns {
		if isHeaderText(normalizeText(t.Text)) {
			headerRuns = append(headerRuns, t)
		}
	}
	if len(headerRuns) == 0 {
		problems = append(problems, "cabeçalho não encontrado")
	} else {
		for _, t := range headerRuns {
			if !hasGrayBehind(grayRects, t) {
				problems = append(problems, fmt.Sprintf("cabeçalho %q sem fundo cinza 5%%", strings.TrimSpace(t.Text)))
			}
		}
	}

	for _, phrase := range []string{"EMITENTE DA NFS-E", "VALOR LIQUIDO DA NFS-E + IBS/CBS"} {
		runs := findPhraseRuns(p, phrase)
		if len(runs) == 0 {
			problems = append(problems, fmt.Sprintf("texto %q não encontrado", phrase))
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

	seenTitle := map[string]bool{}
	for _, t := range p.TextRuns {
		if !isAllUpperTitle(t.Text) {
			continue
		}
		norm := normalizeText(t.Text)
		if !isBlockTitle(norm) || isHeaderText(norm) || seenTitle[norm] {
			continue
		}
		seenTitle[norm] = true
		if !hasGrayBehind(grayRects, t) {
			problems = append(problems, fmt.Sprintf("título de bloco %q sem fundo cinza 5%%", strings.TrimSpace(t.Text)))
		}
	}

	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass("cabeçalho, títulos de bloco e destaques com fundo cinza 5%")
}

var blockTitleNames = map[string]bool{
	"IDENTIFICACAO":                            true,
	"IDENTIFICACAO DA NFS-E":                   true,
	"IDENTIFICACAO DO PRESTADOR":               true,
	"DADOS DE IDENTIFICACAO DA NFS-E":          true,
	"PRESTADOR DE SERVICOS":                    true,
	"PRESTADOR DE SERVICO":                     true,
	"DADOS DO PRESTADOR":                       true,
	"TOMADOR DE SERVICOS":                      true,
	"TOMADOR DE SERVICO":                       true,
	"DADOS DO TOMADOR":                         true,
	"DESTINATARIO":                             true,
	"DESTINATARIO DA NFS-E":                    true,
	"DESTINATARIO DO SERVICO":                  true,
	"DADOS DO DESTINATARIO":                    true,
	"INTERMEDIARIO":                            true,
	"INTERMEDIARIO DO SERVICO":                 true,
	"INTERMEDIARIO DO SERVICO PRESTADO":        true,
	"SERVICO":                                  true,
	"SERVICO PRESTADO":                         true,
	"SERVICOS PRESTADOS":                       true,
	"DADOS DO SERVICO":                         true,
	"ISSQN":                                    true,
	"TRIBUTOS MUNICIPAIS":                      true,
	"TRIBUTOS INCIDENTES SOBRE O SERVICO":      true,
	"TRIBUTOS FEDERAIS":                        true,
	"FEDERAL":                                  true,
	"IBS/CBS":                                  true,
	"TOTAIS":                                   true,
	"TOTAIS DA NFS-E":                          true,
	"COMPLEMENTARES":                           true,
	"INFORMACOES COMPLEMENTARES":               true,
	"EMITENTE DA NFS-E":                        true,
	"VALOR LIQUIDO DA NFS-E + IBS/CBS":         true,
	"VALOR LIQUIDO DA NFS-E + IBS/CBS (TOTAL)": true,
	"SIMPLES NACIONAL":                         true,
	"DADOS DO SIMPLES NACIONAL":                true,
	"DADOS DO VALOR TOTAL DA NFS-E":            true,
	"VALOR TOTAL DA NFS-E":                     true,
	"DADOS DE INFORMACOES COMPLEMENTARES":      true,
	"CANHOTO":                                  true,
	"DADOS DA NFS-E":                           true,
	"FORNECEDOR":                               true,
	"ADQUIRENTE":                               true,
	"DESTINATARIO DA OPERACAO":                 true,
	"INTERMEDIARIO DA OPERACAO":                true,
	"OPERACAO / FORNECIMENTO":                  true,
	"DADOS DA OPERACAO / FORNECIMENTO":         true,
	"IMOVEIS OBJETO DA OPERACAO":               true,
	"BENS MOVEIS OBJETO DA OPERACAO":           true,
	"OPERACOES DE CONDOMINIOS":                 true,
	"TRIBUTACAO FEDERAL (EXCETO CBS)":          true,
	"TRIBUTACAO IBS / CBS":                     true,
	"TRIBUTACAO IBS/CBS":                       true,
}

var fieldLabelNames = map[string]bool{
	"CNPJ":                                   true,
	"CPF":                                    true,
	"CNPJ/CPF":                               true,
	"CPF/CNPJ":                               true,
	"INSCRICAO MUNICIPAL":                    true,
	"INSCRICAO MUNICIPAL/ESTADUAL":           true,
	"INSCRICAO ESTADUAL":                     true,
	"RAZAO SOCIAL":                           true,
	"NOME":                                   true,
	"NOME/RAZAO SOCIAL":                      true,
	"NOME FANTASIA":                          true,
	"ENDERECO":                               true,
	"MUNICIPIO":                              true,
	"UF":                                     true,
	"CEP":                                    true,
	"TELEFONE":                               true,
	"E-MAIL":                                 true,
	"EMAIL":                                  true,
	"PAIS":                                   true,
	"NUMERO":                                 true,
	"NUMERO DA NFS-E":                        true,
	"COMPETENCIA":                            true,
	"COMPETENCIA DA NFS-E":                   true,
	"DATA DE EMISSAO":                        true,
	"DATA DE EMISSAO DA NFS-E":               true,
	"DATA E HORA DA EMISSAO":                 true,
	"DATA E HORA DA EMISSAO DA NFS-E":        true,
	"DATA DE COMPETENCIA":                    true,
	"SERIE":                                  true,
	"NUMERO DA DPS":                          true,
	"SERIE DA DPS":                           true,
	"DATA E HORA DA EMISSAO DA DPS":          true,
	"CHAVE DE ACESSO":                        true,
	"CHAVE DE ACESSO DA NFS-E":               true,
	"EMITENTE":                               true,
	"SITUACAO":                               true,
	"SITUACAO DA NFS-E":                      true,
	"FINALIDADE":                             true,
	"CODIGO DE TRIBUTACAO NACIONAL":          true,
	"CODIGO DE TRIBUTACAO MUNICIPAL":         true,
	"DESCRICAO DO SERVICO":                   true,
	"DESCRICAO":                              true,
	"LOCAL DE PRESTACAO":                     true,
	"MUNICIPIO DE PRESTACAO":                 true,
	"PAIS DE PRESTACAO":                      true,
	"VALOR DO SERVICO":                       true,
	"VALOR TOTAL":                            true,
	"VALOR LIQUIDO":                          true,
	"VALOR LIQUIDO DA NFS-E":                 true,
	"BASE DE CALCULO":                        true,
	"BASE DE CALCULO IBSCBS":                 true,
	"BASE DE CALCULO IBS/CBS":                true,
	"ALIQUOTA":                               true,
	"ALIQUOTA IBSCBS":                        true,
	"ALIQUOTA IBS":                           true,
	"ALIQUOTA CBS":                           true,
	"VALOR DO ISSQN":                         true,
	"VALOR DO ISSQN RETIDO":                  true,
	"ISSQN RETIDO":                           true,
	"IRRF":                                   true,
	"INSS":                                   true,
	"PIS":                                    true,
	"COFINS":                                 true,
	"CSLL":                                   true,
	"VALOR IBS":                              true,
	"VALOR CBS":                              true,
	"VALOR TOTAL IBSCBS":                     true,
	"VALOR TOTAL IBS/CBS":                    true,
	"TOTAL DE RETENCOES":                     true,
	"TOTAL DE TRIBUTOS":                      true,
	"INFORMACOES COMPLEMENTARES":             true,
	"OUTRAS INFORMACOES":                     true,
	"DOCUMENTO":                              true,
	"RECEITA BRUTA":                          true,
	"RECEITA BRUTA NO SIMPLES NACIONAL":      true,
	"ALIQ. TOTAL DO IBS":                     true,
	"ALIQ. TOTAL DO IBS NO SIMPLES NACIONAL": true,
	"ALIQUOTA TOTAL DO IBS":                  true,
	"ALIQUOTA TOTAL DO IBS NO SIMPLES NACIONAL":                        true,
	"VALOR APURADO DO IBS":                                             true,
	"VALOR APURADO DO IBS NO SIMPLES NACIONAL":                         true,
	"ALIQ. DA CBS":                                                     true,
	"ALIQ. DA CBS NO SIMPLES NACIONAL":                                 true,
	"ALIQUOTA DA CBS":                                                  true,
	"ALIQUOTA DA CBS NO SIMPLES NACIONAL":                              true,
	"VALOR APURADO DA CBS":                                             true,
	"VALOR APURADO DA CBS NO SIMPLES NACIONAL":                         true,
	"REG. APUR. TRIBUTARIA PELO SN PARA IBS/CBS":                       true,
	"REGIME DE APURACAO TRIBUTARIA PELO SN PARA IBS/CBS":               true,
	"REGIME DE APURACAO TRIBUTARIA PELO SN PARA IBS E CBS":             true,
	"REGIME DE APURACAO PELO SIMPLES NACIONAL PARA IBS/CBS":            true,
	"REGIME DE APURACAO TRIBUTARIA PELO SIMPLES NACIONAL PARA IBS/CBS": true,
	"REGIME DE APURACAO IBS/CBS NO SIMPLES NACIONAL":                   true,
	"CODIGO DA ATIVIDADE DO SIMPLES NACIONAL":                          true,
	"DESCRICAO DO CODIGO DA ATIVIDADE DO SIMPLES NACIONAL":             true,
	"DESCRICAO DA ATIVIDADE DO SIMPLES NACIONAL":                       true,
	"ATIVIDADE DO SIMPLES NACIONAL":                                    true,
	"TOTAL DE AJUSTES":                                                 true,
	"TOTAL DE AJUSTES (DEDUCOES/REDUCOES)":                             true,
	"AJUSTES DA BASE DE CALCULO":                                       true,
	"CONTRIBUICOES SOCIAIS":                                            true,
	"CONTRIBUICOES SOCIAIS - RETIDAS":                                  true,
	"PIS - DEBITO APURACAO PROPRIA":                                    true,
	"COFINS - DEBITO APURACAO PROPRIA":                                 true,
	"INSC. IMOB.":                                                      true,
	"INSC. IMOB":                                                       true,
	"ALIQUOTA NO SIMPLES NACIONAL":                                     true,
}

func trimLabelName(norm string) string {
	norm = strings.TrimSpace(norm)
	norm = strings.TrimSuffix(norm, ":")
	return strings.TrimSpace(norm)
}

var especialBlockTitleKeys = map[string]bool{
	"DADOSDANFSE":                        true,
	"IDENTIFICACAODANFSE":                true,
	"FORNECEDOR":                         true,
	"DADOSDOFORNECEDOR":                  true,
	"ADQUIRENTE":                         true,
	"TOMADORADQUIRENTEDOPERACAO":         true,
	"DESTINATARIODAOPERACAO":             true,
	"INTERMEDIARIODAOPERACAO":            true,
	"OPERACAOFORNECIMENTO":               true,
	"DADOSDAOPERACAOFORNECIMENTO":        true,
	"DADOSDAOPERACAO":                    true,
	"IMOVEISOBJETODAOPERACAO":            true,
	"DADOSDOSIMOVEISOBJETODAOPERACAO":    true,
	"BENSMOVEISOBJETODAOPERACAO":         true,
	"DADOSDOSBENSMOVEISOBJETODAOPERACAO": true,
	"OPERACOESDECONDOMINIOS":             true,
	"DADOSDASOPERACOESDECONDOMINIOS":     true,
	"TRIBUTACAOFEDERALEXCETOCBS":         true,
	"TRIBUTACAOIBSCBS":                   true,
	"VALORTOTALDANFSE":                   true,
	"DADOSDOVALORTOTALDANFSE":            true,
	"INFORMACOESCOMPLEMENTARES":          true,
	"DADOSDEINFORMACOESCOMPLEMENTARES":   true,
	"CANHOTO":                            true,
}

func isBlockTitleName(norm string) bool {
	if blockTitleNames[trimLabelName(norm)] {
		return true
	}
	return especialBlockTitleKeys[textKey(norm)]
}

func isBlock212Label(norm string) bool {
	switch trimLabelName(norm) {
	case "CHAVE DE ACESSO", "CHAVE DE ACESSO DA NFS-E",
		"NUMERO DA NFS-E", "COMPETENCIA", "COMPETENCIA DA NFS-E",
		"DATA DE EMISSAO", "DATA DE EMISSAO DA NFS-E",
		"DATA E HORA DA EMISSAO", "DATA E HORA DA EMISSAO DA NFS-E",
		"NUMERO DA DPS", "SERIE", "SERIE DA DPS",
		"DATA E HORA DA EMISSAO DA DPS",
		"EMITENTE DA NFS-E", "SITUACAO", "SITUACAO DA NFS-E", "FINALIDADE":
		return true
	}
	return strings.HasPrefix(trimLabelName(norm), "DATA E HORA DA EMISSAO") ||
		strings.HasPrefix(trimLabelName(norm), "DATA DE EMISSAO")
}

var especialLabelKeys = map[string]bool{
	"CODIGODETRIBUTACAONACIONAL":            true,
	"CODIGODANBS":                           true,
	"CODIGODOCIGODETRIBUTACAONACIONAL":      false,
	"DESCRICAODOCODIGODETRIBUTACAONACIONAL": true,
	"DESCRICAODANBS":                        true,
	"CODIGODAATIVIDADEDOSIMPLESNACIONAL":    true,
	"DESCRICAODAOPERACAO":                   true,
	"LOCALDAPRESTACAOSIGLAUFIPAIS":          true,
	"LOCALDAOPERACAOSIGLAUFIPAIS":           true,
	"CODIGOIBGEMUNICIPIOSIGLAUF":            true,
	"DATADEVENCIMENTOORIGINAL":              true,
	"PERCENTUALDECOPROPRIEDADE":             true,
	"VALORTOTALDAOPERACAOCOMBEMIMOVEL":      true,
	"VALORTOTALDODESCONTOINCONDICIONADO":    true,
	"VALORTOTALDODESCONTOCONDICIONADO":      true,
	"CIBSENDERECOS":                         true,
	"INSCRICAOOESIMOBILIARIAS":              true,
	"CODIGONCMDOSBENSMOVEIS":                true,
	"DESCRICAODOSBENSMOVEIS":                true,
	"QUANTIDADEDOSBENSMOVEIS":               true,
	"TIPOSDECOBRANCA":                       true,
	"DESCRICAODOSTIPOSDECOBRANCA":           true,
	"VALORDASCOBRANCAS":                     true,
	"TIPOSDEDESCONTO":                       true,
	"DESCRICAODOSTIPOSDEDESCONTO":           true,
	"VALORDOSDESCONTOS":                     true,
	"CONTRIBUICAOPREVIDENCIARIARETIDA":      true,
	"CONTRIBUICOESSOCIAISRETIDAS":           true,
	"PISDEBITOAPURACAOPROPRIA":              true,
	"COFINSDEBITOAPURACAOPROPRIA":           true,
	"DESCRICAOCONTRIBSOCIAISRETIDAS":        true,
	"CSTCCLASSTRIB":                         true,
	"INDICADORDEOPERACAOCODIGOIBGEINCIDENCIAMUNICIPIOINCIDENCIASIGLAUF": true,
	"AJUSTESDABASEDECALCULO":       true,
	"BASEDECALCULOAPOSAJUSTES":     true,
	"REDALIQUOTAIBSREDALIQUOTACBS": true,
	"ALIQUOTAIBSFIIBSMUN":          true,
	"ALIQEFETIVAMUNICIPALIBS":      true,
	"VALORAPURADOMUNICIPALIBS":     true,
	"ALIQEFETIVAESTADUALIBS":       true,
	"VALORAPURADOESTADUALIBS":      true,
	"VALORTOTALAPURADOIBS":         true,
	"ALIQUOTACBS":                  true,
	"ALIQUOTAEFETIVACBS":           true,
	"VALORTOTALAPURADOCBS":         true,
	"VALORDAOPERFORNECIMENTO":      true,
	"VALORDAOPERACAOFORNECIMENTO":  true,
	"DESCONTOINCONDICIONADO":       true,
	"DESCONTOCONDICIONADO":         true,
	"TOTALDASRETENCOESFEDERAIS":    true,
	"VALORLIQUIDODANFSE":           true,
	"TOTALDOIBSCBS":                true,
	"VALORLIQUIDODANFSEIBSCBS":     true,
	"CNPJCPFNIF":                   true,
	"NOMEEMPRESARIAL":              true,
	"NOMENOMEEMPRESARIAL":          true,
	"MUNICIPIOSIGLAUF":             true,
	"CODIGOIBGECEP":                true,
	"TRIBUTACAODOSERVICO":          false,
}

func isSpecialLabelName(norm string) bool {
	k := textKey(norm)
	return especialLabelKeys[k]
}

func isLabelRun(t pdf.TextRun) bool {
	norm := normalizeText(t.Text)
	if norm == "" || isHeaderText(norm) || isBlockTitleName(norm) {
		return false
	}
	if strings.HasSuffix(norm, ":") {
		return true
	}
	if fieldLabelNames[trimLabelName(norm)] {
		return true
	}
	return isSpecialLabelName(norm)
}

func isQRText(norm string) bool {
	return strings.Contains(norm, "CONSULTE PELA CHAVE") ||
		strings.Contains(norm, "CONSULTAPUBLICA") ||
		strings.Contains(norm, "NFSE.GOV.BR") ||
		strings.Contains(norm, "HTTP://") ||
		strings.Contains(norm, "HTTPS://")
}

func isContentRun(t pdf.TextRun) bool {
	norm := normalizeText(t.Text)
	if norm == "" || isHeaderText(norm) || isBlockTitleName(norm) || isLabelRun(t) || isQRText(norm) {
		return false
	}
	return true
}

func compactFontName(font string) string {
	if i := strings.IndexByte(font, '+'); i >= 0 {
		font = font[i+1:]
	}
	var b strings.Builder
	for _, r := range strings.ToLower(font) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isItalicFont(font string) bool {
	n := compactFontName(font)
	return strings.Contains(n, "italic") || strings.Contains(n, "oblique")
}

func isMicrosoftSansSerifFont(font string) bool {
	if isMicrosoftSansFont(font) {
		return true
	}
	n := compactFontName(font)
	return strings.Contains(n, "microsoftsansserif") ||
		strings.Contains(n, "mssansserif") ||
		(strings.Contains(n, "microsoft") && strings.Contains(n, "sans") && strings.Contains(n, "serif"))
}

func isBlackColor(c pdf.Color) bool {
	const tol = 0.02
	return math.Abs(c.R) <= tol && math.Abs(c.G) <= tol && math.Abs(c.B) <= tol
}

func checkP12(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	const tol = 0.25
	const expectedSize = 7.0
	var problems []string
	count := 0
	for _, p := range doc.Pages {
		for _, t := range p.TextRuns {
			norm := normalizeText(t.Text)
			if !isBlockTitleName(norm) || isHeaderText(norm) {
				continue
			}
			count++
			text := strings.TrimSpace(t.Text)
			if !isAllUpperTitle(t.Text) {
				problems = append(problems, fmt.Sprintf("título %q não está em caixa alta", text))
			}
			if !isArialFont(t.Font) || t.NotEmbedded {
				problems = append(problems, fmt.Sprintf("título %q com fonte %q, esperado Arial embutido", text, t.Font))
			}
			if !isBoldFont(t.Font) {
				problems = append(problems, fmt.Sprintf("título %q com fonte %q sem negrito", text, t.Font))
			}
			if math.Abs(t.Size-expectedSize) > tol {
				problems = append(problems, fmt.Sprintf("título %q com %.2f pt, esperado 7 pt", text, t.Size))
			}
			if !isBlackColor(t.Color) {
				problems = append(problems, fmt.Sprintf("título %q fora da cor preta", text))
			}
		}
	}
	if count == 0 {
		return fail("nenhum título de bloco encontrado")
	}
	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass(fmt.Sprintf("%d título(s) de bloco em 7 pt, negrito, Arial, caixa alta", count))
}

func checkP13(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	const tol = 0.25
	var problems []string
	count := 0
	for _, p := range doc.Pages {
		for _, t := range p.TextRuns {
			if !isLabelRun(t) {
				continue
			}
			count++
			text := strings.TrimSpace(t.Text)
			norm := normalizeText(t.Text)
			expectedSize := 6.0
			if isBlock212Label(norm) {
				expectedSize = 7.0
				if !isAllUpperTitle(t.Text) {
					problems = append(problems, fmt.Sprintf("label %q do bloco 2.1.2 não está em caixa alta", text))
				}
			}
			if !isArialFont(t.Font) {
				problems = append(problems, fmt.Sprintf("label %q com fonte %q, esperado Arial", text, t.Font))
			}
			if !isBoldFont(t.Font) {
				problems = append(problems, fmt.Sprintf("label %q com fonte %q sem negrito", text, t.Font))
			}
			if math.Abs(t.Size-expectedSize) > tol {
				problems = append(problems, fmt.Sprintf("label %q com %.2f pt, esperado %.0f pt", text, t.Size, expectedSize))
			}
			if !isBlackColor(t.Color) {
				problems = append(problems, fmt.Sprintf("label %q fora da cor preta", text))
			}
		}
	}
	if count == 0 {
		return fail("nenhum label de campo encontrado")
	}
	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass(fmt.Sprintf("%d label(s) de campo com fonte/tamanho conforme", count))
}

type textRunKey struct {
	text, font string
	size       float64
	x, y       float64
	r, g, b    float64
}

func textRunKeyOf(t pdf.TextRun) textRunKey {
	return textRunKey{
		text: t.Text,
		font: t.Font,
		size: t.Size,
		x:    t.X,
		y:    t.Y,
		r:    t.Color.R,
		g:    t.Color.G,
		b:    t.Color.B,
	}
}

func qrComplementRunKeys(p pdf.Page) map[textRunKey]bool {
	keys := make(map[textRunKey]bool)
	for _, c := range findComplementClusters(p) {
		for _, r := range c.runs {
			keys[textRunKeyOf(r)] = true
		}
	}
	return keys
}

func checkP14(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	const tol = 0.25
	const expectedSize = 7.0
	var problems []string
	count := 0
	for _, p := range doc.Pages {
		qrComplement := qrComplementRunKeys(p)
		for _, t := range p.TextRuns {
			if !isContentRun(t) || qrComplement[textRunKeyOf(t)] {
				continue
			}
			count++
			text := strings.TrimSpace(t.Text)
			if !isMicrosoftSansSerifFont(t.Font) {
				problems = append(problems, fmt.Sprintf("conteúdo %q com fonte %q, esperado Microsoft Sans Serif", text, t.Font))
			}
			if isBoldFont(t.Font) || isItalicFont(t.Font) {
				problems = append(problems, fmt.Sprintf("conteúdo %q com fonte %q fora do formato normal", text, t.Font))
			}
			if math.Abs(t.Size-expectedSize) > tol {
				problems = append(problems, fmt.Sprintf("conteúdo %q com %.2f pt, esperado 7 pt", text, t.Size))
			}
			if !isBlackColor(t.Color) {
				problems = append(problems, fmt.Sprintf("conteúdo %q fora da cor preta", text))
			}
		}
	}
	if count == 0 {
		return fail("nenhum conteúdo de campo encontrado")
	}
	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass(fmt.Sprintf("%d conteúdo(s) em 7 pt, normal, Microsoft Sans Serif", count))
}
