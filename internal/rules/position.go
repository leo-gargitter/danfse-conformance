package rules

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
)

// positionTolCm é a tolerância de posição (em cm) para os campos da tabela 2.4.5.
const positionTolCm = 0.15

// fieldSizeTolCm é a tolerância para os tamanhos mínimos de cada campo.
const fieldSizeTolCm = 0.05

type identificationField struct {
	name    string
	aliases []string
	left    float64
	top     float64
	width   float64
	height  float64
}

// identificationFields reproduz as linhas do bloco "DADOS DA NFS-e" da
// tabela 2.4.5 da NT 008 v1.02 (medidas em centímetros, relativas à margem
// superior esquerda da página).
func identificationFields() []identificationField {
	return []identificationField{
		{
			name:    "Chave de Acesso da NFS-e",
			aliases: []string{"CHAVEDEACESSO"},
			left:    0.30, top: 1.48, width: 15.30, height: 0.77,
		},
		{
			name:    "Número da NFS-e",
			aliases: []string{"NUMERODANFSE", "NFSENUMERO"},
			left:    0.30, top: 2.27, width: 5.09, height: 0.67,
		},
		{
			name:    "Competência da NFS-e",
			aliases: []string{"COMPETENCIADANFSE", "COMPETENCIA"},
			left:    5.41, top: 2.27, width: 5.09, height: 0.67,
		},
		{
			name:    "Data e Hora da Emissão da NFS-e",
			aliases: []string{"DATAEHORADAEMISSAODANFSE", "DATAEHORADEEMISSAODANFSE", "DATAHORADAEMISSAODANFSE"},
			left:    10.51, top: 2.27, width: 5.09, height: 0.67,
		},
		{
			name:    "Número da DPS",
			aliases: []string{"NUMERODADPS"},
			left:    0.30, top: 2.96, width: 5.09, height: 0.67,
		},
		{
			name:    "Série da DPS",
			aliases: []string{"SERIEDADPS"},
			left:    5.41, top: 2.96, width: 5.09, height: 0.67,
		},
		{
			name:    "Data e Hora da Emissão da DPS",
			aliases: []string{"DATAEHORADAEMISSAODADPS", "DATAEHORADEEMISSAODADPS", "DATAHORADAEMISSAODADPS"},
			left:    10.51, top: 2.96, width: 5.09, height: 0.67,
		},
		{
			name:    "Emitente da NFS-e",
			aliases: []string{"EMITENTEDANFSE"},
			left:    0.30, top: 3.65, width: 5.09, height: 0.67,
		},
		{
			name:    "Situação da NFS-e",
			aliases: []string{"SITUACAODANFSE"},
			left:    5.41, top: 3.65, width: 5.09, height: 0.67,
		},
		{
			name:    "Finalidade",
			aliases: []string{"FINALIDADE"},
			left:    10.51, top: 3.65, width: 5.09, height: 0.67,
		},
	}
}

type fieldCandidate struct {
	x, y    float64
	x0, y0  float64
	x1, y1  float64
	compact string
}

type fieldBox struct {
	x, yTop       float64
	width, height float64
}

func (b fieldBox) bottom() float64 { return b.yTop - b.height }
func (b fieldBox) right() float64  { return b.x + b.width }

func compactFieldText(s string) string {
	var b strings.Builder
	for _, r := range normalizeText(s) {
		if r == 'º' || r == '°' {
			b.WriteRune('O')
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func buildFieldCandidates(p pdf.Page) []fieldCandidate {
	runs := append([]pdf.TextRun(nil), p.TextRuns...)
	sort.SliceStable(runs, func(i, j int) bool {
		if math.Abs(runs[i].Y-runs[j].Y) > 1.5 {
			return runs[i].Y > runs[j].Y
		}
		return runs[i].X < runs[j].X
	})
	var out []fieldCandidate
	for i := 0; i < len(runs); {
		j := i + 1
		for j < len(runs) && math.Abs(runs[j].Y-runs[i].Y) <= 1.5 {
			j++
		}
		line := append([]pdf.TextRun(nil), runs[i:j]...)
		sort.SliceStable(line, func(a, b int) bool { return line[a].X < line[b].X })
		segStart := 0
		for k := 1; k <= len(line); k++ {
			gap := 0.0
			if k < len(line) {
				gap = line[k].X - (line[k-1].X + approxRunWidth(line[k-1]))
			}
			if k == len(line) || gap > 20 {
				var sb strings.Builder
				x0, y0 := math.Inf(1), math.Inf(1)
				x1, y1 := math.Inf(-1), math.Inf(-1)
				for _, r := range line[segStart:k] {
					sb.WriteString(r.Text)
					sb.WriteByte(' ')
					gx0, gy0, gx1, gy1 := glyphBox(r)
					if gx0 < x0 {
						x0 = gx0
					}
					if gy0 < y0 {
						y0 = gy0
					}
					if gx1 > x1 {
						x1 = gx1
					}
					if gy1 > y1 {
						y1 = gy1
					}
				}
				out = append(out, fieldCandidate{
					x:       line[segStart].X,
					y:       line[segStart].Y,
					x0:      x0,
					y0:      y0,
					x1:      x1,
					y1:      y1,
					compact: compactFieldText(sb.String()),
				})
				segStart = k
			}
		}
		i = j
	}
	return out
}

func matchesAnyAlias(compact string, aliases []string) bool {
	for _, alias := range aliases {
		if strings.Contains(compact, alias) {
			return true
		}
	}
	return false
}

type horizontalSeg struct {
	x0, x1, y float64
}

type verticalSeg struct {
	y0, y1, x float64
}

func lineBoxAround(p pdf.Page, c fieldCandidate) (fieldBox, bool) {
	var hs []horizontalSeg
	var vs []verticalSeg
	for _, l := range p.Lines {
		if math.Abs(l.Y1-l.Y2) <= 0.5 {
			x0, x1 := math.Min(l.X1, l.X2), math.Max(l.X1, l.X2)
			hs = append(hs, horizontalSeg{x0: x0, x1: x1, y: l.Y1})
		} else if math.Abs(l.X1-l.X2) <= 0.5 {
			y0, y1 := math.Min(l.Y1, l.Y2), math.Max(l.Y1, l.Y2)
			vs = append(vs, verticalSeg{y0: y0, y1: y1, x: l.X1})
		}
	}
	if len(hs) == 0 || len(vs) == 0 {
		return fieldBox{}, false
	}
	const lineTol = 1.0
	px := c.x0 + 1
	py := c.y

	leftX, foundLeft := math.Inf(-1), false
	rightX, foundRight := math.Inf(1), false
	for _, v := range vs {
		if py < v.y0-lineTol || py > v.y1+lineTol {
			continue
		}
		if v.x <= c.x0+lineTol && v.x > leftX {
			leftX, foundLeft = v.x, true
		}
		if v.x >= c.x1-lineTol && v.x < rightX {
			rightX, foundRight = v.x, true
		}
	}
	if !foundLeft || !foundRight || rightX-leftX <= lineTol {
		return fieldBox{}, false
	}
	topY, foundTop := math.Inf(1), false
	bottomY, foundBottom := math.Inf(-1), false
	for _, h := range hs {
		if px < h.x0-lineTol || px > h.x1+lineTol {
			continue
		}
		if h.y >= c.y1-lineTol && h.y < topY {
			topY, foundTop = h.y, true
		}
		if h.y <= c.y0+lineTol && h.y > bottomY {
			bottomY, foundBottom = h.y, true
		}
	}
	if !foundTop || !foundBottom || topY-bottomY <= lineTol {
		return fieldBox{}, false
	}
	hasLeft, hasRight := false, false
	for _, v := range vs {
		if v.y0 > bottomY+lineTol || v.y1 < topY-lineTol {
			continue
		}
		if math.Abs(v.x-leftX) <= lineTol {
			hasLeft = true
		}
		if math.Abs(v.x-rightX) <= lineTol {
			hasRight = true
		}
	}
	if !hasLeft || !hasRight {
		return fieldBox{}, false
	}
	hasTop, hasBottom := false, false
	for _, h := range hs {
		if h.x0 > leftX+lineTol || h.x1 < rightX-lineTol {
			continue
		}
		if math.Abs(h.y-topY) <= lineTol {
			hasTop = true
		}
		if math.Abs(h.y-bottomY) <= lineTol {
			hasBottom = true
		}
	}
	if !hasTop || !hasBottom {
		return fieldBox{}, false
	}
	return fieldBox{x: leftX, yTop: topY, width: rightX - leftX, height: topY - bottomY}, true
}

func fieldBoxAround(p pdf.Page, c fieldCandidate) (fieldBox, bool) {
	// Retângulo preenchido: escolhe o menor que contém o início do rótulo.
	px := c.x0 + 2
	py := c.y
	best := fieldBox{}
	bestArea := math.Inf(1)
	found := false
	for _, r := range p.Rects {
		if r.Width <= 0 || r.Height <= 0 {
			continue
		}
		const tol = 0.5
		if px < r.X-tol || px > r.X+r.Width+tol || py < r.Y-tol || py > r.Y+r.Height+tol {
			continue
		}
		area := r.Width * r.Height
		if area < bestArea {
			bestArea = area
			best = fieldBox{x: r.X, yTop: r.Y + r.Height, width: r.Width, height: r.Height}
			found = true
		}
	}
	if found {
		return best, true
	}
	return lineBoxAround(p, c)
}

func validateIdentificationCandidate(p pdf.Page, c fieldCandidate, f identificationField, left, right, top, bottom, tol, sizeTol float64) []string {
	var probs []string
	formatXCm := func(x float64) float64 { return (x - p.MediaBox.X0) / ptPerCm }
	formatYCm := func(y float64) float64 { return (p.MediaBox.Y1 - y) / ptPerCm }

	if math.Abs(c.x0-left) > tol {
		probs = append(probs, fmt.Sprintf(
			"%s fora da posição esperada: X=%.2f cm / Y=%.2f cm, esperado X=%.2f cm / Y=%.2f cm",
			f.name, formatXCm(c.x0), formatYCm(c.y1), f.left, f.top))
	}
	if c.y0 < bottom-tol || c.y1 > top+tol {
		probs = append(probs, fmt.Sprintf(
			"%s fora da posição esperada: X=%.2f cm / Y=%.2f cm, esperado X=%.2f cm / Y=%.2f cm",
			f.name, formatXCm(c.x0), formatYCm(c.y1), f.left, f.top))
	}

	box, ok := fieldBoxAround(p, c)
	if !ok {
		probs = append(probs, fmt.Sprintf("%s: caixa do campo não encontrada", f.name))
		return probs
	}
	if math.Abs(box.x-left) > tol || math.Abs(box.yTop-top) > tol {
		probs = append(probs, fmt.Sprintf(
			"%s fora da posição esperada: caixa em X=%.2f cm / Y=%.2f cm, esperado X=%.2f cm / Y=%.2f cm",
			f.name, formatXCm(box.x), formatYCm(box.yTop), f.left, f.top))
	}
	minW := f.width * ptPerCm
	minH := f.height * ptPerCm
	if box.width < minW-sizeTol {
		probs = append(probs, fmt.Sprintf(
			"%s abaixo do tamanho mínimo: largura %.2f cm, mínimo %.2f cm",
			f.name, box.width/ptPerCm, f.width))
	}
	if box.height < minH-sizeTol {
		probs = append(probs, fmt.Sprintf(
			"%s abaixo do tamanho mínimo: altura %.2f cm, mínimo %.2f cm",
			f.name, box.height/ptPerCm, f.height))
	}
	if c.x0 < box.x-tol || c.x1 > box.right()+tol || c.y0 < box.bottom()-tol || c.y1 > box.yTop+tol {
		probs = append(probs, fmt.Sprintf("%s: rótulo fora da caixa do campo", f.name))
	}
	return probs
}

func checkP18(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	p := doc.Pages[0]
	candidates := buildFieldCandidates(p)
	tol := positionTolCm * ptPerCm
	sizeTol := fieldSizeTolCm * ptPerCm
	var problems []string

	for _, f := range identificationFields() {
		left := p.MediaBox.X0 + f.left*ptPerCm
		right := left + f.width*ptPerCm
		top := p.MediaBox.Y1 - f.top*ptPerCm
		bottom := top - f.height*ptPerCm

		var matches []fieldCandidate
		for _, c := range candidates {
			if matchesAnyAlias(c.compact, f.aliases) {
				matches = append(matches, c)
			}
		}
		if len(matches) == 0 {
			problems = append(problems, fmt.Sprintf("%s: campo não encontrado", f.name))
			continue
		}
		var candidateProblems []string
		passed := false
		for _, c := range matches {
			probs := validateIdentificationCandidate(p, c, f, left, right, top, bottom, tol, sizeTol)
			if len(probs) == 0 {
				passed = true
				break
			}
			if len(candidateProblems) == 0 {
				candidateProblems = probs
			}
		}
		if !passed {
			problems = append(problems, candidateProblems...)
		}
	}

	if len(p.Images) > 0 {
		if im, ok := selectQRImage(p); ok {
			minPt := qrMinSizeCm * ptPerCm
			xExp, yTopExp := qrExpectedOrigin(p)
			top := im.Y + im.Height
			if im.Width < minPt-qrSizeTolPt || im.Height < minPt-qrSizeTolPt {
				problems = append(problems, fmt.Sprintf(
					"QR Code com %.2f×%.2f cm, mínimo %.2f×%.2f cm",
					im.Width/ptPerCm, im.Height/ptPerCm, qrMinSizeCm, qrMinSizeCm))
			}
			if math.Abs(im.X-xExp) > qrPosTolCm*ptPerCm || math.Abs(top-yTopExp) > qrPosTolCm*ptPerCm {
				problems = append(problems, fmt.Sprintf(
					"QR Code em X=%.2f cm / Y=%.2f cm, esperado X=%.2f cm / Y=%.2f cm",
					(im.X-p.MediaBox.X0)/ptPerCm, (p.MediaBox.Y1-top)/ptPerCm, qrPosXCm, qrPosYCm))
			}
		}
	}

	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass("campos do bloco de identificação nas posições e tamanhos mínimos da tabela 2.4.5")
}
