package rules

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

const (
	fontSizeTol = 0.25
	qrMinSizeCm = 1.52
	qrPosXCm    = 17.48
	qrPosYCm    = 1.67
	qrPosTolCm  = 0.10
	qrSizeTolPt = 0.5
	qrURLPrefix = "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave="

	qrComplementText = "A autenticidade desta NFS-e pode ser verificada " +
		"pela leitura deste código QR ou pela consulta da " +
		"chave de acesso no portal nacional da NFS-e"
)

type textStyle struct {
	size   float64
	bold   bool
	normal bool
	font   string
	red    bool
}

func isBoldFont(name string) bool {
	u := strings.ToUpper(name)
	return strings.Contains(u, "BOLD") || strings.Contains(u, "NEGRITO") || strings.Contains(u, "BLACK")
}

func isArialFont(name string) bool {
	u := strings.NewReplacer(" ", "", "-", "", "_", "").Replace(strings.ToUpper(name))
	return strings.Contains(u, "ARIAL")
}

func isMicrosoftSansFont(name string) bool {
	u := strings.NewReplacer(" ", "", "-", "", "_", "").Replace(strings.ToUpper(name))
	return strings.Contains(u, "MICROSOFTSANS") || strings.Contains(u, "MSSANSSERIF")
}

func isRedColor(c pdf.Color) bool {
	maxGB := math.Max(c.G, c.B)
	return c.R >= 0.70 && maxGB <= 0.35 && c.R-maxGB >= 0.40
}

func matchesStyle(t pdf.TextRun, want textStyle) bool {
	if want.size > 0 && math.Abs(t.Size-want.size) > fontSizeTol {
		return false
	}
	if want.bold && !isBoldFont(t.Font) {
		return false
	}
	if want.normal && (isBoldFont(t.Font) || isItalicFont(t.Font)) {
		return false
	}
	switch want.font {
	case "arial":
		if !isArialFont(t.Font) || t.NotEmbedded {
			return false
		}
	case "mssans":
		if !isMicrosoftSansFont(t.Font) || t.NotEmbedded {
			return false
		}
	}
	if want.red && !isRedColor(t.Color) {
		return false
	}
	return true
}

type textCluster struct {
	y      float64
	x      float64
	runs   []pdf.TextRun
	text   string
	norm   string
	concat string
}

func approxRunWidth(t pdf.TextRun) float64 {
	n := len([]rune(t.Text))
	w := float64(n) * t.Size * 0.5
	if min := t.Size * 0.25; w < min {
		w = min
	}
	return w
}

func makeTextCluster(y float64, runs []pdf.TextRun) (textCluster, bool) {
	var kept []pdf.TextRun
	var parts []string
	var concat strings.Builder
	for _, r := range runs {
		if strings.TrimSpace(r.Text) == "" {
			continue
		}
		kept = append(kept, r)
		parts = append(parts, strings.TrimSpace(r.Text))
		concat.WriteString(r.Text)
	}
	if len(kept) == 0 {
		return textCluster{}, false
	}
	sort.SliceStable(kept, func(i, j int) bool { return kept[i].X < kept[j].X })
	text := strings.Join(parts, " ")
	return textCluster{
		y:      y,
		x:      kept[0].X,
		runs:   kept,
		text:   text,
		norm:   normalizeText(text),
		concat: concat.String(),
	}, true
}

func buildTextClusters(p pdf.Page) []textCluster {
	runs := append([]pdf.TextRun(nil), p.TextRuns...)
	sort.SliceStable(runs, func(i, j int) bool {
		if math.Abs(runs[i].Y-runs[j].Y) > 1.0 {
			return runs[i].Y > runs[j].Y
		}
		return runs[i].X < runs[j].X
	})

	type lineBucket struct {
		y    float64
		runs []pdf.TextRun
	}
	var lines []*lineBucket
	for _, r := range runs {
		var chosen *lineBucket
		best := 1.1
		for _, ln := range lines {
			d := math.Abs(ln.y - r.Y)
			if d <= 1.0 && d < best {
				best = d
				chosen = ln
			}
		}
		if chosen == nil {
			chosen = &lineBucket{y: r.Y}
			lines = append(lines, chosen)
		}
		chosen.runs = append(chosen.runs, r)
	}

	var clusters []textCluster
	for _, ln := range lines {
		sort.SliceStable(ln.runs, func(i, j int) bool { return ln.runs[i].X < ln.runs[j].X })
		start := 0
		for i := 1; i <= len(ln.runs); i++ {
			if i < len(ln.runs) {
				prev := ln.runs[i-1]
				next := ln.runs[i]
				gap := next.X - (prev.X + approxRunWidth(prev))
				if gap <= 15.0 {
					continue
				}
			}
			if c, ok := makeTextCluster(ln.y, ln.runs[start:i]); ok {
				clusters = append(clusters, c)
			}
			start = i
		}
	}
	sort.SliceStable(clusters, func(i, j int) bool {
		if math.Abs(clusters[i].y-clusters[j].y) > 1.0 {
			return clusters[i].y > clusters[j].y
		}
		return clusters[i].x < clusters[j].x
	})
	return clusters
}

func normalizeHeaderText(s string) string {
	return strings.Join(strings.Fields(normalizeText(s)), " ")
}

func checkPhraseStyle(p pdf.Page, phrase string, want textStyle) (bool, string) {
	normPhrase := normalizeHeaderText(phrase)
	foundText := false
	firstWrong := ""
	check := func(runs []pdf.TextRun, norm string) bool {
		if !strings.Contains(normalizeHeaderText(norm), normPhrase) {
			return false
		}
		foundText = true
		ok := true
		for _, r := range runs {
			if strings.TrimSpace(r.Text) == "" {
				continue
			}
			if !matchesStyle(r, want) {
				ok = false
				if firstWrong == "" {
					firstWrong = fmt.Sprintf("%q com fonte %q, %.2f pt, cor RGB(%.2f,%.2f,%.2f)",
						strings.TrimSpace(r.Text), r.Font, r.Size, r.Color.R, r.Color.G, r.Color.B)
				}
			}
		}
		return ok
	}
	for _, r := range p.TextRuns {
		if check([]pdf.TextRun{r}, normalizeText(r.Text)) {
			return true, ""
		}
	}
	for _, c := range buildTextClusters(p) {
		if check(c.runs, c.norm) {
			return true, ""
		}
	}
	if foundText {
		return false, fmt.Sprintf("texto %q encontrado, mas estilo incorreto: %s", phrase, firstWrong)
	}
	return false, fmt.Sprintf("texto %q não encontrado", phrase)
}

func checkP06For(v Version) CheckFunc {
	header := headerLabelFor(v)
	return func(doc *pdf.Document, xmlData []byte) Outcome {
		if doc == nil || len(doc.Pages) == 0 {
			return fail("PDF sem páginas")
		}
		p := doc.Pages[0]
		if v == Version103 && isEspecialDocXML(doc, xmlData) {
			if problems := checkEspecialHeaderRules(p, xmlData); len(problems) > 0 {
				return fail(strings.Join(problems, "; "))
			}
			return pass("cabeçalho do DANFSe Especial contém \"DANFSe Especial v1.0\", \"Documento Auxiliar da NFS-e\", \"Operação Não Sujeita ao ISSQN\" e ambiente nos padrões da NT 1.03")
		}
		want := textStyle{size: 9, bold: true, font: "arial"}
		var problems []string
		for _, phrase := range []string{header, "Documento Auxiliar da NFS-e"} {
			if ok, why := checkPhraseStyle(p, phrase, want); !ok {
				problems = append(problems, why)
			}
		}
		if len(problems) > 0 {
			return fail(strings.Join(problems, "; "))
		}
		return pass(fmt.Sprintf("cabeçalho contém %q e \"Documento Auxiliar da NFS-e\" em Arial negrito 9 pt", header))
	}
}

func qrExpectedOrigin(p pdf.Page) (x, yTop float64) {
	return p.MediaBox.X0 + qrPosXCm*ptPerCm, p.MediaBox.Y1 - qrPosYCm*ptPerCm
}

func selectQRImage(p pdf.Page) (pdf.Image, bool) {
	if len(p.Images) == 0 {
		return pdf.Image{}, false
	}
	var decoded []pdf.Image
	for _, im := range p.Images {
		if im.Width <= 0 || im.Height <= 0 {
			continue
		}
		if payload, err := decodeQRPayload(im); err == nil && strings.TrimSpace(payload) != "" {
			decoded = append(decoded, im)
		}
	}
	candidates := decoded
	if len(candidates) == 0 {
		var square []pdf.Image
		for _, im := range p.Images {
			if im.Width <= 0 || im.Height <= 0 {
				continue
			}
			minDim := math.Min(im.Width, im.Height)
			maxDim := math.Max(im.Width, im.Height)
			if minDim/maxDim >= 0.9 {
				square = append(square, im)
			}
		}
		candidates = square
		if len(candidates) == 0 {
			candidates = p.Images
		}
	}
	xExp, yExp := qrExpectedOrigin(p)
	best := candidates[0]
	bestScore := math.Inf(1)
	for _, im := range candidates {
		top := im.Y + im.Height
		score := math.Hypot(im.X-xExp, top-yExp)
		if score < bestScore {
			bestScore = score
			best = im
		}
	}
	return best, true
}

func checkP07(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	p := doc.Pages[0]
	im, ok := selectQRImage(p)
	if !ok {
		return fail("QR Code não encontrado (nenhuma imagem na página)")
	}
	var problems []string
	minPt := qrMinSizeCm * ptPerCm
	if im.Width < minPt-qrSizeTolPt || im.Height < minPt-qrSizeTolPt {
		problems = append(problems, fmt.Sprintf("QR Code com %.2f×%.2f cm, mínimo %.2f×%.2f cm",
			im.Width/ptPerCm, im.Height/ptPerCm, qrMinSizeCm, qrMinSizeCm))
	}
	xExp, yTopExp := qrExpectedOrigin(p)
	top := im.Y + im.Height
	xCm := (im.X - p.MediaBox.X0) / ptPerCm
	yCm := (p.MediaBox.Y1 - top) / ptPerCm
	posTol := qrPosTolCm * ptPerCm
	if math.Abs(im.X-xExp) > posTol || math.Abs(top-yTopExp) > posTol {
		problems = append(problems, fmt.Sprintf("QR Code em X=%.2f cm / Y=%.2f cm, esperado X=%.2f cm / Y=%.2f cm",
			xCm, yCm, qrPosXCm, qrPosYCm))
	}
	if len(problems) > 0 {
		return fail(strings.Join(problems, "; "))
	}
	return pass(fmt.Sprintf("QR Code com %.2f×%.2f cm em X=%.2f cm / Y=%.2f cm",
		im.Width/ptPerCm, im.Height/ptPerCm, xCm, yCm))
}

func canonicalQRText(s string) string {
	var b strings.Builder
	for _, r := range normalizeText(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func findComplementClusters(p pdf.Page) []textCluster {
	clusters := buildTextClusters(p)
	expected := canonicalQRText(qrComplementText)
	if expected == "" {
		return nil
	}
	for start := 0; start < len(clusters); start++ {
		pos := 0
		var selected []textCluster
		for _, c := range clusters[start:] {
			if pos == len(expected) {
				break
			}
			cc := canonicalQRText(c.text)
			if cc == "" {
				continue
			}
			remaining := expected[pos:]
			if strings.HasPrefix(remaining, cc) {
				selected = append(selected, c)
				pos += len(cc)
				continue
			}
			if pos == 0 {
				break
			}
		}
		if pos == len(expected) && len(selected) > 0 {
			return selected
		}
	}
	return nil
}

func countDistinctLines(clusters []textCluster) int {
	var ys []float64
	for _, c := range clusters {
		found := false
		for _, y := range ys {
			if math.Abs(y-c.y) <= 1.0 {
				found = true
				break
			}
		}
		if !found {
			ys = append(ys, c.y)
		}
	}
	return len(ys)
}

func checkP08(doc *pdf.Document, _ []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	p := doc.Pages[0]
	clusters := findComplementClusters(p)
	if len(clusters) == 0 {
		return fail(fmt.Sprintf("texto complementar do QR não encontrado (esperado: %q)", qrComplementText))
	}
	if lines := countDistinctLines(clusters); lines != 3 {
		return fail(fmt.Sprintf("texto complementar do QR em %d linha(s), esperado 3", lines))
	}
	want := textStyle{size: 6, font: "mssans"}
	for _, c := range clusters {
		for _, r := range c.runs {
			if strings.TrimSpace(r.Text) == "" {
				continue
			}
			if !matchesStyle(r, want) {
				return fail(fmt.Sprintf("texto complementar do QR %q com fonte %q em %.2f pt, esperado Microsoft Sans Serif 6 pt",
					strings.TrimSpace(r.Text), r.Font, r.Size))
			}
		}
	}
	return pass("texto complementar do QR em 3 linhas, Microsoft Sans Serif 6 pt")
}

type nfseXML struct {
	InfNFSe struct {
		ID  string `xml:"Id,attr"`
		DPS struct {
			InfDPS struct {
				TpAmb string `xml:"tpAmb"`
			} `xml:"infDPS"`
		} `xml:"DPS"`
	} `xml:"infNFSe"`
}

func parseNFSeXML(xmlData []byte) (nfseXML, bool) {
	var doc nfseXML
	if len(bytes.TrimSpace(xmlData)) == 0 {
		return doc, false
	}
	if err := xml.Unmarshal(xmlData, &doc); err != nil {
		return doc, false
	}
	return doc, true
}

func extractChaveAcesso(xmlData []byte) (string, bool) {
	doc, ok := parseNFSeXML(xmlData)
	if !ok {
		return "", false
	}
	id := strings.TrimSpace(doc.InfNFSe.ID)
	if len(id) >= 3 && strings.EqualFold(id[:3], "NFS") {
		id = strings.TrimSpace(id[3:])
	}
	if len(id) != 50 {
		return "", false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	return id, true
}

func parseTpAmb(xmlData []byte) (string, bool) {
	doc, ok := parseNFSeXML(xmlData)
	if !ok {
		return "", false
	}
	tp := strings.TrimSpace(doc.InfNFSe.DPS.InfDPS.TpAmb)
	if tp == "" {
		return "", false
	}
	return tp, true
}

func checkP09(doc *pdf.Document, xmlData []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	chave, ok := extractChaveAcesso(xmlData)
	if !ok {
		return fail("XML sem chave de acesso válida (Id da NFS-e com 50 dígitos)")
	}
	expected := qrURLPrefix + chave
	p := doc.Pages[0]
	if len(p.Images) == 0 {
		return fail(fmt.Sprintf("QR Code não encontrado para validar a URL esperada %q", expected))
	}

	order := make([]int, 0, len(p.Images))
	if selected, ok := selectQRImage(p); ok {
		for i, im := range p.Images {
			if im.Name == selected.Name && im.X == selected.X && im.Y == selected.Y &&
				im.Width == selected.Width && im.Height == selected.Height {
				order = append(order, i)
				break
			}
		}
	}
	for i := range p.Images {
		found := false
		for _, j := range order {
			if j == i {
				found = true
				break
			}
		}
		if !found {
			order = append(order, i)
		}
	}

	var decodedPayloads []string
	var decodeErrors []string
	for _, idx := range order {
		payload, err := decodeQRPayload(p.Images[idx])
		if err != nil {
			decodeErrors = append(decodeErrors, fmt.Sprintf("imagem %q: %v", p.Images[idx].Name, err))
			continue
		}
		payload = strings.TrimSpace(payload)
		decodedPayloads = append(decodedPayloads, payload)
		if payload == expected {
			return pass("QR Code aponta para a URL de consulta pública com a chave de acesso")
		}
	}
	if len(decodedPayloads) > 0 {
		return fail(fmt.Sprintf("QR Code aponta para %q, esperado %q (URL esperada)", decodedPayloads[0], expected))
	}
	return fail(fmt.Sprintf("não foi possível decodificar o QR Code para validar a URL esperada %q: %s",
		expected, strings.Join(decodeErrors, "; ")))
}

func checkP10(doc *pdf.Document, xmlData []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	tpAmb, ok := parseTpAmb(xmlData)
	if !ok {
		return Outcome{Status: report.StatusSkip, Evidence: "XML sem tpAmb; regra condicional não avaliada"}
	}
	if tpAmb != "2" {
		return pass(fmt.Sprintf("tpAmb=%s; aviso de produção restrita não se aplica", tpAmb))
	}
	p := doc.Pages[0]
	want := textStyle{size: 9, bold: true, red: true}
	if isEspecialDocXML(doc, xmlData) {
		want.font = "arial"
	}
	if ok, why := checkPhraseStyle(p, "NFS-e SEM VALIDADE JURÍDICA", want); !ok {
		return fail(why)
	}
	return pass("tpAmb=2 e cabeçalho contém \"NFS-e SEM VALIDADE JURÍDICA\" em negrito 9 pt vermelho")
}

func hasDigitBlock(s, expected string) (bool, string) {
	found := ""
	for i := 0; i < len(s); {
		if s[i] < '0' || s[i] > '9' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		run := s[i:j]
		if expected != "" {
			if run == expected {
				return true, run
			}
		} else if len(run) == 50 {
			return true, run
		}
		if len(run) >= 50 && found == "" {
			found = run
		}
		i = j
	}
	return false, found
}

func removeWhitespace(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v' || r == '\u00a0' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isURLChar(c byte) bool {
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '-', '.', '_', '~', ':', '/', '?', '#', '[', ']', '@', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', '%':
		return true
	}
	return false
}

func findURLSpans(s string) [][2]int {
	lower := strings.ToLower(s)
	prefix := strings.ToLower(qrURLPrefix)
	var spans [][2]int
	for from := 0; ; {
		idx := strings.Index(lower[from:], prefix)
		if idx < 0 {
			break
		}
		start := from + idx
		end := start + len(prefix)
		for n := 0; n < 50 && end < len(s) && s[end] >= '0' && s[end] <= '9'; n++ {
			end++
		}
		spans = append(spans, [2]int{start, end})
		from = end
	}
	covered := func(pos int) bool {
		for _, sp := range spans {
			if pos >= sp[0] && pos < sp[1] {
				return true
			}
		}
		return false
	}
	for _, scheme := range []string{"http://", "https://"} {
		for from := 0; ; {
			idx := strings.Index(lower[from:], scheme)
			if idx < 0 {
				break
			}
			start := from + idx
			if covered(start) {
				from = start + len(scheme)
				continue
			}
			end := start + len(scheme)
			for end < len(s) && isURLChar(s[end]) {
				end++
			}
			spans = append(spans, [2]int{start, end})
			from = end
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i][0] < spans[j][0] })
	merged := spans[:0]
	for _, sp := range spans {
		if len(merged) > 0 && sp[0] <= merged[len(merged)-1][1] {
			if sp[1] > merged[len(merged)-1][1] {
				merged[len(merged)-1][1] = sp[1]
			}
			continue
		}
		merged = append(merged, sp)
	}
	return merged
}

// sanitizePrintedRuns remove trechos de URL (inclusive divididos entre runs da
// mesma linha) preservando o restante do texto, como a chave impressa que
// eventualmente divida o run com a URL.
func sanitizePrintedRuns(p pdf.Page) []pdf.TextRun {
	runs := printedTextRuns(p)
	out := append([]pdf.TextRun(nil), runs...)
	used := make([]bool, len(runs))
	for i := range runs {
		if used[i] {
			continue
		}
		var idxs []int
		for j := i; j < len(runs); j++ {
			if !used[j] && math.Abs(runs[j].Y-runs[i].Y) <= 1.0 {
				used[j] = true
				idxs = append(idxs, j)
			}
		}
		sort.SliceStable(idxs, func(a, b int) bool { return runs[idxs[a]].X < runs[idxs[b]].X })
		type segment struct {
			start, end, idx int
		}
		var concat strings.Builder
		segs := make([]segment, len(idxs))
		for k, idx := range idxs {
			start := concat.Len()
			concat.WriteString(runs[idx].Text)
			segs[k] = segment{start: start, end: concat.Len(), idx: idx}
		}
		text := concat.String()
		spans := findURLSpans(text)
		if len(spans) == 0 {
			continue
		}
		for _, sg := range segs {
			var b strings.Builder
			pos := sg.start
			for _, sp := range spans {
				if sp[1] <= pos {
					continue
				}
				if sp[0] >= sg.end {
					break
				}
				cutStart := sp[0]
				if cutStart < pos {
					cutStart = pos
				}
				cutEnd := sp[1]
				if cutEnd > sg.end {
					cutEnd = sg.end
				}
				if cutStart > pos {
					b.WriteString(text[pos:cutStart])
				}
				for k := cutStart; k < cutEnd; k++ {
					b.WriteByte('#')
				}
				pos = cutEnd
			}
			if pos < sg.end {
				b.WriteString(text[pos:sg.end])
			}
			out[sg.idx].Text = b.String()
		}
	}
	return out
}

func checkP11(doc *pdf.Document, xmlData []byte) Outcome {
	if doc == nil || len(doc.Pages) == 0 {
		return fail("PDF sem páginas")
	}
	expected, hasExpected := extractChaveAcesso(xmlData)
	if len(bytes.TrimSpace(xmlData)) > 0 && !hasExpected {
		return fail("XML sem chave de acesso válida (Id da NFS-e com 50 dígitos)")
	}
	p := doc.Pages[0]
	keyPage := p
	keyPage.TextRuns = sanitizePrintedRuns(p)
	note := hiddenTextNote(doc)
	withNote := func(evidence string) string {
		if note == "" {
			return evidence
		}
		return evidence + "; " + note
	}
	for _, r := range keyPage.TextRuns {
		if ok, _ := hasDigitBlock(r.Text, expected); ok {
			return pass(withNote("chave de acesso impressa em bloco único de 50 dígitos"))
		}
	}
	wrong := ""
	for _, c := range buildTextClusters(keyPage) {
		if ok, found := hasDigitBlock(c.text, expected); ok {
			return pass(withNote("chave de acesso impressa em bloco único de 50 dígitos"))
		} else if wrong == "" && found != "" {
			wrong = found
		}
		if ok, found := hasDigitBlock(removeWhitespace(c.text), expected); ok {
			return pass(withNote("chave de acesso impressa em bloco único de 50 dígitos"))
		} else if wrong == "" && found != "" {
			wrong = found
		}
	}
	if wrong != "" {
		return fail(withNote(fmt.Sprintf("chave de acesso impressa diverge da chave do XML: encontrado %s", wrong)))
	}
	if expected != "" {
		return fail(withNote(fmt.Sprintf("chave de acesso %s não impressa em bloco único de 50 dígitos", expected)))
	}
	return fail(withNote("chave de acesso com 50 dígitos não encontrada na página"))
}
