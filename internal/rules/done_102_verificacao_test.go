package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestDone102CatalogoCompleto(t *testing.T) {
	want := []struct {
		id       string
		section  string
		severity report.Severity
	}{
		{"R-001", "2.2", report.SeverityError},
		{"R-002", "2.2.1", report.SeverityError},
		{"R-003", "2.2.2", report.SeverityError},
		{"R-004", "2.2.3", report.SeverityError},
		{"R-005", "2.2.3", report.SeverityError},
		{"R-006", "2.4.3", report.SeverityError},
		{"R-007", "2.4.3", report.SeverityError},
		{"R-008", "2.4.3", report.SeverityError},
		{"R-009", "2.4.3", report.SeverityError},
		{"R-010", "2.4.3", report.SeverityError},
		{"R-011", "2.1.1/2.4.5", report.SeverityError},
		{"R-012", "2.4", report.SeverityError},
		{"R-013", "2.4.2", report.SeverityError},
		{"R-014", "2.4.3/2.4.4", report.SeverityError},
		{"R-015", "2.1.x", report.SeverityError},
		{"R-016", "2.3", report.SeverityWarn},
		{"R-017", "2.1", report.SeverityError},
		{"R-018", "2.4.5", report.SeverityError},
	}

	catalog := Catalog()
	if len(catalog) != len(want) {
		t.Fatalf("catálogo tem %d regras, esperado %d", len(catalog), len(want))
	}
	seen := make(map[string]bool, len(catalog))
	for i, rule := range catalog {
		if seen[rule.ID] {
			t.Errorf("regra duplicada no catálogo: %s", rule.ID)
		}
		seen[rule.ID] = true
		if rule.ID != want[i].id || rule.Section != want[i].section || rule.Severity != want[i].severity {
			t.Errorf("regra %d = (%s, %s, %s), esperado (%s, %s, %s)",
				i, rule.ID, rule.Section, rule.Severity,
				want[i].id, want[i].section, want[i].severity)
		}
		if rule.Description == "" {
			t.Errorf("regra %s sem descrição", rule.ID)
		}
		if rule.Check == nil {
			t.Errorf("regra %s sem função de checagem", rule.ID)
		}
	}
}

func TestDone102RelatorioCobreTodoCatalogo(t *testing.T) {
	reportData, err := os.ReadFile("../../docs/done-1.02-relatorio.md")
	if err != nil {
		t.Fatalf("lendo docs/done-1.02-relatorio.md: %v", err)
	}
	content := string(reportData)
	for _, rule := range Catalog() {
		line := "| " + rule.ID + " | " + rule.Section + " | " + string(rule.Severity) + " |"
		if !strings.Contains(content, line) {
			t.Errorf("docs/done-1.02-relatorio.md sem linha %q", line)
		}
	}
	for _, want := range []string{
		"| M1 |", "| M9 |", "| DONE-1.02 |",
		"18 regras", "schema_version",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/done-1.02-relatorio.md sem %q", want)
		}
	}
}

func TestDone102NextSemPendenciasDaNT102(t *testing.T) {
	next, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	content := string(next)
	linha102, _, _ := strings.Cut(content, "## NT 1.03")
	if linha102 == "" {
		t.Fatal("NEXT.md sem a seção da NT 1.02")
	}
	for _, m := range []string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9", "DONE-1.02"} {
		if !strings.Contains(linha102, "- [x] "+m+" ") {
			t.Errorf("NEXT.md não marca %s como concluído na seção da NT 1.02", m)
		}
		if strings.Contains(linha102, "- [ ] "+m+" ") {
			t.Errorf("NEXT.md mantém %s pendente na seção da NT 1.02", m)
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("lendo README.md: %v", err)
	}
	for _, doc := range []string{"docs/done-1.02-relatorio.md", "docs/regras.md"} {
		if !strings.Contains(string(readme), "("+doc+")") {
			t.Errorf("README.md não referencia %s", doc)
		}
	}
}
