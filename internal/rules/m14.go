package rules

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
)

type m14Line struct {
	y   float64
	raw string
}

func m14DocLines(doc *pdf.Document) []m14Line {
	var out []m14Line
	for _, p := range doc.Pages {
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
		for _, ln := range lines {
			sort.SliceStable(ln.runs, func(i, j int) bool { return ln.runs[i].X < ln.runs[j].X })
			parts := make([]string, 0, len(ln.runs))
			for _, r := range ln.runs {
				parts = append(parts, r.Text)
			}
			out = append(out, m14Line{y: ln.y, raw: strings.Join(parts, " ")})
		}
	}
	return out
}

func m14IsValueOnly(raw string) bool {
	n := normalizeText(raw)
	if n == "" {
		return false
	}
	allowed := true
	for _, r := range n {
		if (r >= '0' && r <= '9') || r == '.' || r == ',' || r == '%' || r == '$' || r == 'R' || r == '-' || r == '+' || r == ' ' || r == '(' || r == ')' {
			continue
		}
		allowed = false
		break
	}
	return allowed && strings.ContainsAny(n, "0123456789")
}

func m14LabelContext(doc *pdf.Document, phrases ...string) string {
	lines := m14DocLines(doc)
	want := make([]string, len(phrases))
	for i, p := range phrases {
		want[i] = normalizeText(p)
	}
	for i, line := range lines {
		n := normalizeText(line.raw)
		matched := false
		for _, w := range want {
			if w != "" && strings.Contains(n, w) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		parts := []string{line.raw}
		if i+1 < len(lines) && m14IsValueOnly(lines[i+1].raw) {
			parts = append(parts, lines[i+1].raw)
		}
		return strings.Join(parts, " ")
	}
	return ""
}

func m14HasAlgebraicMinus(ctx string) bool {
	n := normalizeText(ctx)
	if n == "" {
		return false
	}
	if strings.Contains(n, "(-)") || strings.Contains(n, "R$ -") {
		return true
	}
	for i := 0; i < len(n); i++ {
		if n[i] != '-' {
			continue
		}
		prevOK := i == 0 || n[i-1] == ' ' || n[i-1] == '(' || n[i-1] == '$'
		j := i + 1
		for j < len(n) && n[j] == ' ' {
			j++
		}
		if prevOK && j < len(n) {
			if n[j] == 'R' && j+1 < len(n) && n[j+1] == '$' {
				return true
			}
			if n[j] >= '0' && n[j] <= '9' {
				return true
			}
		}
	}
	return false
}

func m14Float(root *xmlNode, tags ...string) (float64, bool) {
	if root == nil {
		return 0, false
	}
	for _, tag := range tags {
		for _, raw := range root.values(tag) {
			f, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
			if err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
				return f, true
			}
		}
	}
	return 0, false
}

func m14FormatBR(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	frac := parts[1]
	var grouped strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(r)
	}
	return grouped.String() + "," + frac
}

func m14ValueAppears(doc *pdf.Document, f float64) bool {
	raw := m14DocLinesRaw(doc)
	return hasFormattedValue(raw, strconv.FormatFloat(f, 'f', 2, 64))
}

func m14ValueWithMinus(doc *pdf.Document, f float64) bool {
	variants := []string{
		m14FormatBR(f),
		strconv.FormatFloat(f, 'f', 2, 64),
		strconv.FormatFloat(f, 'f', 2, 64),
	}
	with, without, ok := formatBRDecimal(strconv.FormatFloat(f, 'f', 2, 64))
	if ok {
		variants = append(variants, with, without)
	}
	for _, line := range m14DocLines(doc) {
		n := normalizeText(line.raw)
		for _, v := range variants {
			if v != "" && strings.Contains(n, normalizeText(v)) && m14HasAlgebraicMinus(n) {
				return true
			}
		}
	}
	return false
}

func m14DocLinesRaw(doc *pdf.Document) string {
	var b strings.Builder
	for _, l := range m14DocLines(doc) {
		b.WriteString(l.raw)
		b.WriteByte('\n')
	}
	return b.String()
}

func m14TotalAjustesISSQN(root *xmlNode) (float64, bool) {
	total := 0.0
	found := false
	if f, ok := m14Float(root, "vCalcAjusteBCISSQN", "vAjusteBCISSQN"); ok {
		total += f
		found = true
	}
	if f, ok := m14Float(root, "vCalcAjusteBCIBSCBS", "vAjusteBCIBSCBS"); ok {
		total += f
		found = true
	}
	return total, found
}

func m14AjustesBaseCalculo(root *xmlNode) (float64, bool) {
	total := 0.0
	core := false
	add := func(isCore bool, tags ...string) {
		if f, ok := m14Float(root, tags...); ok {
			total += f
			if isCore {
				core = true
			}
		}
	}
	add(true, "vDescIncond")
	add(true, "vCalcAjusteBCIBSCBS", "vAjusteBCIBSCBS")
	add(false, "vISSQN")
	add(false, "vPis", "vPIS")
	add(false, "vCofins", "vCOFINS")
	add(true, "vAjusteBCIBSCBSComExt")
	return total, core
}

func m14ContribRetidas(root *xmlNode) (float64, bool) {
	tp := firstXMLValue(root, "tpRetPisCofins")
	total := 0.0
	found := false
	if f, ok := m14Float(root, "vRetCSLL", "vRetCSL"); ok {
		total += f
		found = true
	}
	if tp == "1" {
		if f, ok := m14Float(root, "vPis", "vPIS"); ok {
			total += f
			found = true
		}
		if f, ok := m14Float(root, "vCofins", "vCOFINS"); ok {
			total += f
			found = true
		}
	}
	return total, found
}

func m14CompetenciaYear(root *xmlNode) int {
	comp := firstXMLValue(root, "dCompet")
	if len(comp) < 4 {
		return 0
	}
	y, err := strconv.Atoi(comp[:4])
	if err != nil {
		return 0
	}
	return y
}

func m14NotSubjectISSQN(root *xmlNode) bool {
	tp := firstXMLValue(root, "tribISSQN")
	return tp != "" && tp != "1"
}

func m14HasDPSIBSCBS(root *xmlNode) bool {
	if root == nil {
		return false
	}
	infDPS := root.find("infDPS")
	if infDPS == nil {
		return root.hasTag("IBSCBS")
	}
	for _, c := range infDPS.children {
		if c.tag == "IBSCBS" {
			return true
		}
	}
	return false
}

func m14InfoOrderProblems(doc *pdf.Document, root *xmlNode) []string {
	norm := normalizeText(m14DocLinesRaw(doc))
	var problems []string
	order := []string{
		"INF. CONT.",
		"NFS-E SUBST.",
		"DOC. REF.",
		"INF. OBRA",
		"INF. IMOVEL",
		"INSC. IMOB",
		"COD. EVT.",
		"DOC. TEC.",
		"NUM. PED.",
		"ITEM PED.",
		"INF. A. T. MUN.",
	}
	lastPos := -1
	lastTok := ""
	for _, tok := range order {
		pos := strings.Index(norm, tok)
		if pos < 0 {
			continue
		}
		if lastPos >= 0 && pos < lastPos {
			problems = append(problems, fmt.Sprintf("Informações Complementares: %q fora da ordem fixa (deve vir após %q)", tok, lastTok))
		}
		lastPos = pos
		lastTok = tok
	}

	if root != nil {
		var imovel *xmlNode
		for _, tag := range []string{"imovel", "gUnidImob"} {
			if n := root.find(tag); n != nil {
				imovel = n
				break
			}
		}
		if imovel != nil {
			if len(imovel.values("cCIB")) > 0 && !strings.Contains(norm, "INF. IMOVEL - CIB") && !strings.Contains(norm, "INF. IMOVEL - CIB/CEP") {
				problems = append(problems, "Informações Complementares: \"Inf. Imóvel - CIB\" ausente para cCIB do XML")
			}
			if len(imovel.values("CEP")) > 0 && !strings.Contains(norm, "INF. IMOVEL - CEP") && !strings.Contains(norm, "INF. IMOVEL - CIB/CEP") {
				problems = append(problems, "Informações Complementares: \"Inf. Imóvel - CEP\" ausente para CEP do XML")
			}
			if len(imovel.values("inscImobFisc")) > 0 && !strings.Contains(norm, "INSC. IMOB") {
				problems = append(problems, "Informações Complementares: \"Insc. Imob.\" ausente para inscImobFisc do XML")
			}
		}
	}

	if !strings.Contains(norm, "TOTAIS APROXIMADOS") && !strings.Contains(norm, "ALIQUOTA NO SIMPLES NACIONAL") {
		problems = append(problems, "Informações Complementares: Totais Aproximados dos Tributos/\"Alíquota no Simples Nacional\" ausente")
	}
	return problems
}

func m14P15Problems(doc *pdf.Document, root *xmlNode) []string {
	text := docNormalizedText(doc)
	var missing []string
	if m14NotSubjectISSQN(root) {
		if !containsAnyNormalized(text, []string{"OPERACAO NAO SUJEITA AO ISSQN"}) {
			missing = append(missing, "ISSQN: texto \"OPERAÇÃO NÃO SUJEITA AO ISSQN\" ausente na operação não sujeita")
		}
	} else {
		if _, hasAjustes := m14TotalAjustesISSQN(root); hasAjustes && !containsAnyNormalized(text, []string{"TOTAL DE AJUSTES"}) {
			missing = append(missing, "ISSQN: Total de Ajustes (Deduções/Reduções) ausente")
		}
	}

	if !containsAnyNormalized(text, []string{"CONTRIBUICOES SOCIAIS - RETIDAS", "CONTRIBUICOES SOCIAIS RETIDAS"}) {
		missing = append(missing, "Federal: Contribuições Sociais - Retidas ausente")
	}

	year := m14CompetenciaYear(root)
	hasPIS := containsAnyNormalized(text, []string{"PIS - DEBITO APURACAO PROPRIA"})
	hasCOFINS := containsAnyNormalized(text, []string{"COFINS - DEBITO APURACAO PROPRIA"})
	if year > 0 && year <= 2026 {
		if !hasPIS {
			missing = append(missing, "Federal: PIS - Débito Apuração Própria ausente (competência até 2026)")
		}
		if !hasCOFINS {
			missing = append(missing, "Federal: COFINS - Débito Apuração Própria ausente (competência até 2026)")
		}
	} else if year > 2026 {
		if hasPIS {
			missing = append(missing, "Federal: PIS - Débito Apuração Própria não deve ser impressa para competência posterior a 2026")
		}
		if hasCOFINS {
			missing = append(missing, "Federal: COFINS - Débito Apuração Própria não deve ser impressa para competência posterior a 2026")
		}
	}

	missing = append(missing, m14InfoOrderProblems(doc, root)...)
	return missing
}

func m14P17Problems(doc *pdf.Document, root *xmlNode) []string {
	var problems []string

	if total, ok := m14TotalAjustesISSQN(root); ok {
		if !m14ValueAppears(doc, total) {
			problems = append(problems, fmt.Sprintf("ISSQN: Total de Ajustes (Deduções/Reduções) XML (%s) não encontrado no PDF", m14FormatBR(total)))
		}
	}

	if total, ok := m14AjustesBaseCalculo(root); ok {
		expected := math.Abs(total)
		ctx := m14LabelContext(doc, "AJUSTES DA BASE DE CALCULO")
		if (ctx != "" && m14HasAlgebraicMinus(ctx)) || m14ValueWithMinus(doc, expected) {
			problems = append(problems, "Tributação IBS/CBS: Ajustes da Base de Cálculo impresso com sinal algébrico")
		}
		if !m14ValueAppears(doc, expected) {
			problems = append(problems, fmt.Sprintf("Tributação IBS/CBS: Ajustes da Base de Cálculo XML (%s) não encontrado no PDF", m14FormatBR(expected)))
		}
	}

	if total, ok := m14ContribRetidas(root); ok {
		if !m14ValueAppears(doc, total) {
			problems = append(problems, fmt.Sprintf("Federal: Contribuições Sociais - Retidas XML (%s) não encontrado no PDF", m14FormatBR(total)))
		}
	}

	tpRet := firstXMLValue(root, "tpRetPisCofins")
	year := m14CompetenciaYear(root)
	if year <= 2026 || year == 0 {
		pisCtx := m14LabelContext(doc, "PIS - DEBITO APURACAO PROPRIA")
		if pisCtx != "" && strings.ContainsAny(pisCtx, "0123456789") {
			expected, ok := m14Float(root, "vPis", "vPIS")
			if tpRet == "1" {
				expected, ok = 0, true
			}
			if ok && !hasFormattedValue(pisCtx, strconv.FormatFloat(expected, 'f', 2, 64)) && !strings.Contains(pisCtx, m14FormatBR(expected)) {
				problems = append(problems, fmt.Sprintf("Federal: PIS - Débito Apuração Própria esperado %s no PDF", m14FormatBR(expected)))
			}
		}
		cofinsCtx := m14LabelContext(doc, "COFINS - DEBITO APURACAO PROPRIA")
		if cofinsCtx != "" && strings.ContainsAny(cofinsCtx, "0123456789") {
			expected, ok := m14Float(root, "vCofins", "vCOFINS")
			if tpRet == "1" {
				expected, ok = 0, true
			}
			if ok && !hasFormattedValue(cofinsCtx, strconv.FormatFloat(expected, 'f', 2, 64)) && !strings.Contains(cofinsCtx, m14FormatBR(expected)) {
				problems = append(problems, fmt.Sprintf("Federal: COFINS - Débito Apuração Própria esperado %s no PDF", m14FormatBR(expected)))
			}
		}
	}

	if !m14HasDPSIBSCBS(root) {
		if vLiq, ok := m14Float(root, "vLiq"); ok {
			ctx := m14LabelContext(doc, "VALOR LIQUIDO DA NFS-E + IBS/CBS", "VALOR LIQUIDO DA NFS E + IBS CBS")
			if ctx != "" && !hasFormattedValue(ctx, strconv.FormatFloat(vLiq, 'f', 2, 64)) && !strings.Contains(ctx, m14FormatBR(vLiq)) {
				problems = append(problems, fmt.Sprintf("Totais: Valor Líquido da NFS-e + IBS/CBS deveria refletir vLiq (%s) na ausência do grupo IBS/CBS na DPS", m14FormatBR(vLiq)))
			}
		}
	}
	return problems
}
