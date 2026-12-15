package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestDONE103RevNEXTMarker(t *testing.T) {
	data, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "- [x] DONE-1.03-REV ") {
		t.Error("NEXT.md não marca DONE-1.03-REV como concluído")
	}
	if strings.Contains(content, "- [ ] DONE-1.03-REV ") {
		t.Error("NEXT.md ainda mantém DONE-1.03-REV pendente")
	}
}

func TestDONE103RevCatalogsHaveSameCoverage(t *testing.T) {
	cat102 := CatalogFor(Version102)
	cat103 := CatalogFor(Version103)
	if len(cat102) != len(cat103) {
		t.Fatalf("catálogos com tamanhos diferentes: 1.02=%d, 1.03=%d", len(cat102), len(cat103))
	}
	for i := range cat102 {
		a, b := cat102[i], cat103[i]
		if a.ID != b.ID || a.Section != b.Section || a.Severity != b.Severity {
			t.Errorf("regra %d diverge entre perfis: 1.02=%v, 1.03=%v", i, a, b)
		}
		if a.Check == nil || b.Check == nil {
			t.Errorf("regra %s sem função de checagem em algum perfil", a.ID)
		}
		if strings.TrimSpace(a.Description) == "" || strings.TrimSpace(b.Description) == "" {
			t.Errorf("regra %s sem descrição em algum perfil", a.ID)
		}
	}
}

func TestDONE103RevRulesHandleNilInputBothVersions(t *testing.T) {
	for _, v := range []Version{Version102, Version103} {
		for _, r := range CatalogFor(v) {
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Errorf("perfil %s: regra %s entrou em pânico com entrada nula: %v", v, r.ID, recovered)
					}
				}()
				res := r.Evaluate(nil, nil)
				if res.Status == report.StatusPass {
					t.Errorf("perfil %s: regra %s passou sem PDF/XML", v, r.ID)
				}
			}()
		}
	}
}

func TestDONE103RevCoverageDocumented(t *testing.T) {
	content := mustReadFile(t, "../../docs/done-1.03-rev.md")
	for _, want := range []string{
		"NT 008 v1.03",
		"--nt 1.02",
		"--nt 1.03",
		"M14",
		"M15",
		"DONE-1.03-REV",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"grep -q '^- \\[x\\] DONE-1.03-REV' NEXT.md",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/done-1.03-rev.md sem %q", want)
		}
	}
}
