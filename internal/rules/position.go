package rules

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/leo-gargitter/danfse-conformance/internal/pdf"
)

// positionTolCm é a tolerância de posição (em cm) para os campos da tabela 2.4.5.
const positionTolCm = 0.15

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
	compact string
}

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
				for _, r := range line[segStart:k] {
					sb.WriteString(r.Text)
					sb.WriteByte(' ')
				}
				out = append(out, fieldCandidate{
					x:       line[segStart].X,
					y:       line[segStart].Y,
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

func checkP18(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	p := doc.Pages[0]
	candidates := buildFieldCandidates(p)
	tol := positionTolCm * ptPerCm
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
		ok := false
		for _, c := range matches {
			if c.x >= left-tol && c.x <= right+tol && c.y >= bottom-tol && c.y <= top+tol {
				ok = true
				break
			}
		}
		if ok {
			continue
		}
		c := matches[0]
		for _, m := range matches {
			if math.Hypot(m.x-left, m.y-top) < math.Hypot(c.x-left, c.y-top) {
				c = m
			}
		}
		xCm := (c.x - p.MediaBox.X0) / ptPerCm
		yCm := (p.MediaBox.Y1 - c.y) / ptPerCm
		problems = append(problems, fmt.Sprintf(
			"%s fora da posição esperada: X=%.2f cm / Y=%.2f cm, esperado X=%.2f cm / Y=%.2f cm",
			f.name, xCm, yCm, f.left, f.top))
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
