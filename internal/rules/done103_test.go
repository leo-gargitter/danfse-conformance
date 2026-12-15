package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDONE103TwoProfilesDocumented(t *testing.T) {
	next, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	if !strings.Contains(string(next), "- [x] DONE-1.03 ") {
		t.Error("NEXT.md não marca DONE-1.03 como concluído")
	}
	if strings.Contains(string(next), "- [ ] DONE-1.03 ") {
		t.Error("NEXT.md ainda mantém DONE-1.03 pendente")
	}

	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("lendo README.md: %v", err)
	}
	for _, want := range []string{"--nt 1.02|1.03", "DONE-1.03", "docs/done-1.03.md", "DANFSe v2.1"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README.md sem %q", want)
		}
	}
	if strings.Contains(string(readme), "previsto nos marcos M10–M13") {
		t.Error("README.md ainda trata o suporte dual como previsto")
	}

	doc, err := os.ReadFile("../../docs/done-1.03.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.03.md: %v", err)
	}
	for _, want := range []string{"--nt 1.02", "--nt 1.03", "NT aplicada", "DONE-1.03", "opSimpNac"} {
		if !strings.Contains(string(doc), want) {
			t.Errorf("docs/done-1.03.md sem %q", want)
		}
	}

	for _, v := range []Version{Version102, Version103} {
		cat := CatalogFor(v)
		if len(cat) != 18 {
			t.Errorf("perfil %s: %d regras, esperado 18", v, len(cat))
		}
		found := false
		for _, r := range cat {
			if r.ID == "R-006" {
				found = true
				if !strings.Contains(r.Description, headerLabelFor(v)) {
					t.Errorf("perfil %s: R-006 sem %q", v, headerLabelFor(v))
				}
			}
		}
		if !found {
			t.Errorf("perfil %s: R-006 ausente", v)
		}
	}
}
