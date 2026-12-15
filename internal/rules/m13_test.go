package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func loadFixturePDF(t *testing.T, name string) *pdf.Document {
	t.Helper()
	data, err := os.ReadFile("../../fixtures/" + name)
	if err != nil {
		t.Fatalf("lendo fixture %s: %v", name, err)
	}
	doc, err := pdf.Parse(data)
	if err != nil {
		t.Fatalf("interpretando fixture %s: %v", name, err)
	}
	return doc
}

func TestM13FixturesCabecalhoPorVersao(t *testing.T) {
	doc102 := loadFixturePDF(t, "cabecalho_nt102.pdf")
	doc103 := loadFixturePDF(t, "cabecalho_nt103.pdf")

	r102 := ruleForVersion(t, Version102, "R-006")
	r103 := ruleForVersion(t, Version103, "R-006")

	assertStatus(t, r102.Evaluate(doc102, nil), report.StatusPass)
	res := r102.Evaluate(doc103, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "DANFSe v2.0") {
		t.Errorf("perfil 1.02 deveria exigir DANFSe v2.0: %s", res.Evidence)
	}

	assertStatus(t, r103.Evaluate(doc103, nil), report.StatusPass)
	res = r103.Evaluate(doc102, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "DANFSe v2.1") {
		t.Errorf("perfil 1.03 deveria exigir DANFSe v2.1: %s", res.Evidence)
	}
}

func TestM13FixturesXMLPorVersao(t *testing.T) {
	cases := []struct {
		file    string
		version Version
		simples bool
	}{
		{"homologacao_nt102.xml", Version102, false},
		{"homologacao_nt103.xml", Version103, true},
	}
	for _, tc := range cases {
		data, err := os.ReadFile("../../fixtures/" + tc.file)
		if err != nil {
			t.Fatalf("lendo fixture %s: %v", tc.file, err)
		}
		root, err := parseXMLNode(data)
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		op := root.values("opSimpNac")
		if len(op) == 0 {
			t.Fatalf("%s sem opSimpNac", tc.file)
		}
		if tc.simples {
			if op[0] != "2" {
				t.Errorf("%s: opSimpNac = %q, esperado 2", tc.file, op[0])
			}
			for _, tag := range []string{"vReceitaBrutaSN", "pIBSSN", "vIBSSN", "pCBSSN", "vCBSSN"} {
				if len(root.values(tag)) == 0 {
					t.Errorf("%s sem %s", tc.file, tag)
				}
			}
		} else if op[0] != "1" {
			t.Errorf("%s: opSimpNac = %q, esperado 1", tc.file, op[0])
		}

		lines := append([]string{}, r015PassLines()...)
		lines = append(lines, "84848484000113", "DESTINATARIA FICTICIA LTDA", "73737373000113", "INTERMEDIARIA FICTICIA LTDA")
		if tc.simples {
			lines = append(lines, simplesLines()...)
		}
		doc := buildTestDoc(t, testPage{content: linesContent(lines)})
		assertStatus(t, ruleForVersion(t, tc.version, "R-015").Evaluate(doc, data), report.StatusPass)
		assertStatus(t, ruleForVersion(t, tc.version, "R-016").Evaluate(doc, data), report.StatusPass)
	}
}

func TestM13DocsRegrasPorVersao(t *testing.T) {
	data, err := os.ReadFile("../../docs/regras.md")
	if err != nil {
		t.Fatalf("lendo docs/regras.md: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"### NT 008 v1.02",
		"### NT 008 v1.03",
		"DANFSe v2.0",
		"DANFSe v2.1",
		"2.1.11",
		"2.1.12",
		"2.1.13",
		"2.1.14",
		"2.3.3",
		"vReceitaBrutaSN",
		"NT aplicada",
		"--nt 1.02|1.03",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/regras.md sem %q", want)
		}
	}

	section := func(heading, next string) string {
		_, rest, ok := strings.Cut(content, heading)
		if !ok {
			t.Fatalf("docs/regras.md sem seção %q", heading)
		}
		if next != "" {
			before, _, ok := strings.Cut(rest, next)
			if ok {
				return before
			}
		}
		return rest
	}
	for _, profile := range []struct {
		heading string
		next    string
		version Version
	}{
		{"### NT 008 v1.02", "### NT 008 v1.03", Version102},
		{"### NT 008 v1.03", "### Diferenças", Version103},
	} {
		body := section(profile.heading, profile.next)
		for _, r := range CatalogFor(profile.version) {
			row := "| " + r.ID + " | " + r.Section + " |"
			if !strings.Contains(body, row) {
				t.Errorf("docs/regras.md: seção %s sem linha %q", profile.heading, row)
			}
		}
	}
}
