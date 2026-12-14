package rules

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/leo-gargitter/danfse-conformance/internal/pdf"
	"github.com/leo-gargitter/danfse-conformance/internal/report"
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

func normalizeText(s string) string {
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
	}
	for _, k := range keywords {
		if strings.Contains(norm, k) {
			return true
		}
	}
	return false
}

func isHeaderText(norm string) bool {
	return strings.Contains(norm, "DANFSE V2.0") ||
		strings.Contains(norm, "DOCUMENTO AUXILIAR DA NFS-E") ||
		strings.Contains(norm, "SEM VALIDADE JURIDICA")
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

func checkP05(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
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
