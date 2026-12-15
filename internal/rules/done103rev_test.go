package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestDONE103REVMarkersAndDocs(t *testing.T) {
	next, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(next)
	for _, marker := range []string{"M14", "M15", "DONE-1.03-REV"} {
		if !strings.Contains(content, "- [x] "+marker+" ") {
			t.Errorf("NEXT.md não marca %s como concluído", marker)
		}
		if strings.Contains(content, "- [ ] "+marker+" ") {
			t.Errorf("NEXT.md ainda mantém %s pendente", marker)
		}
	}

	doc, err := os.ReadFile("../../docs/regras.md")
	if err != nil {
		t.Fatalf("lendo docs/regras.md: %v", err)
	}
	docs := string(doc)
	for _, want := range []string{
		"Total de Ajustes", "Ajustes da Base de Cálculo",
		"Contribuições Sociais – Retidas", "OPERAÇÃO NÃO SUJEITA AO ISSQN",
		"Inf. Imóvel", "Insc. Imob.", "Alíquota no Simples Nacional",
		"vLiq", "regApIBSCBSSN", "cAtvSN",
	} {
		if !strings.Contains(docs, want) {
			t.Errorf("docs/regras.md sem %q", want)
		}
	}

	rev, err := os.ReadFile("../../docs/done-1.03-rev.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.03-rev.md: %v", err)
	}
	for _, want := range []string{"M14", "M15", "DONE-1.03-REV", "--nt 1.02", "--nt 1.03", "go test -count=1 ./..."} {
		if !strings.Contains(string(rev), want) {
			t.Errorf("docs/done-1.03-rev.md sem %q", want)
		}
	}
}

func TestDONE103REVTwoProfilesGreen(t *testing.T) {
	xmlData := homologacaoXML(t)

	for _, v := range []Version{Version102, Version103} {
		if got := len(CatalogFor(v)); got != 18 {
			t.Errorf("perfil %s: %d regras, esperado 18", v, got)
		}
		r15 := ruleForNT(t, v, "R-015")
		r17 := ruleForNT(t, v, "R-017")
		r06 := ruleForNT(t, v, "R-006")

		if !strings.Contains(r06.Description, headerLabelFor(v)) {
			t.Errorf("perfil %s: R-006 não declara cabeçalho %q", v, headerLabelFor(v))
		}

		doc15 := buildTestDoc(t, testPage{content: linesContent(r015PassLines())})
		assertStatus(t, r15.Evaluate(doc15, xmlData), report.StatusPass)

		doc17 := buildTestDoc(t, testPage{content: linesContent(r017PassLines())})
		assertStatus(t, r17.Evaluate(doc17, xmlData), report.StatusPass)
	}
}

func TestDONE103REVM14GatedToNT103(t *testing.T) {
	xmlData := m14ReplaceXML(string(homologacaoXML(t)), "<tribISSQN>1</tribISSQN>", "<tribISSQN>4</tribISSQN>")
	doc := buildTestDoc(t, testPage{content: linesContent(r015PassLines())})

	r102 := ruleForNT(t, Version102, "R-015")
	assertStatus(t, r102.Evaluate(doc, xmlData), report.StatusPass)

	r103 := ruleForNT(t, Version103, "R-015")
	res := r103.Evaluate(doc, xmlData)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(normalizeText(res.Evidence), "OPERACAO NAO SUJEITA AO ISSQN") {
		t.Errorf("1.03 deveria exigir texto de não sujeição: %s", res.Evidence)
	}
}

func TestDONE103REVM15GatedToNT103(t *testing.T) {
	xmlData := m15XML("1", "07")
	doc := buildTestDoc(t, testPage{content: linesContent(m15Lines("SEM DESCRICOES SIMPLES"))})

	r15_102 := ruleForNT(t, Version102, "R-015")
	assertStatus(t, r15_102.Evaluate(doc, xmlData), report.StatusPass)
	r17_102 := ruleForNT(t, Version102, "R-017")
	assertStatus(t, r17_102.Evaluate(doc, xmlData), report.StatusPass)

	r17_103 := ruleForNT(t, Version103, "R-017")
	assertStatus(t, r17_103.Evaluate(doc, xmlData), report.StatusFail)
}
