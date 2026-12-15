package rules

import (
	"strconv"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6RulesSeverityAndDescription(t *testing.T) {
	want := []string{"R-012", "R-013", "R-014"}
	found := make(map[string]bool, len(want))
	for _, r := range Catalog() {
		if r.ID < "R-012" || r.ID > "R-014" {
			continue
		}
		found[r.ID] = true
		if r.Severity != report.SeverityError {
			t.Errorf("%s com severidade %q, esperado %q", r.ID, r.Severity, report.SeverityError)
		}
		if strings.TrimSpace(r.Description) == "" {
			t.Errorf("%s sem descrição", r.ID)
		}
		if r.Check == nil {
			t.Errorf("%s sem função de checagem", r.ID)
		}
	}
	for _, id := range want {
		if !found[id] {
			t.Errorf("regra %s ausente do catálogo", id)
		}
	}
}

func TestR013Block212LabelsAreSevenPtUpperCase(t *testing.T) {
	r := ruleByID(t, "R-013")
	labels := []string{
		"NUMERO DA NFS-E",
		"COMPETENCIA",
		"DATA DE EMISSAO",
		"NUMERO DA DPS",
		"SERIE",
	}
	var content strings.Builder
	for i, label := range labels {
		y := 700 - i*12
		content.WriteString("BT /F1 7 Tf 20 ")
		content.WriteString(strconv.Itoa(y))
		content.WriteString(" Td (")
		content.WriteString(label)
		content.WriteString(":) Tj ET\n")
	}
	ok := buildTestDoc(t, testPage{content: content.String()})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	lower := strings.Replace(content.String(), "COMPETENCIA", "Competencia", 1)
	badCase := buildTestDoc(t, testPage{content: lower})
	assertStatus(t, r.Evaluate(badCase, nil), report.StatusFail)

	small := strings.Replace(content.String(), "/F1 7 Tf 20 688 Td (COMPETENCIA:)", "/F1 6 Tf 20 688 Td (COMPETENCIA:)", 1)
	badSize := buildTestDoc(t, testPage{content: small})
	assertStatus(t, r.Evaluate(badSize, nil), report.StatusFail)
}

func TestR014IgnoresNonContentRuns(t *testing.T) {
	r := ruleByID(t, "R-014")
	content := strings.Join([]string{
		"BT /F2 9 Tf 20 810 Td (DANFSe v2.1) Tj ET",
		"BT /F2 7 Tf 20 505 Td (IDENTIFICACAO) Tj ET",
		"BT /F2 6 Tf 20 465 Td (CNPJ/CPF:) Tj ET",
		"BT /F2 6 Tf 20 445 Td (https://www.nfse.gov.br/ConsultaPublica/?tpc=1) Tj ET",
		"BT /F3 7 Tf 20 415 Td (PRESTADORA FICTICIA LTDA) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{content: content})
	assertStatus(t, r.Evaluate(doc, nil), report.StatusPass)
}
