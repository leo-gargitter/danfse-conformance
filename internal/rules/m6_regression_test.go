package rules

import (
	"strconv"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6R012RecognizesBlockTitleVariants(t *testing.T) {
	titles := []string{
		"TRIBUTOS MUNICIPAIS",
		"SERVI\xc7O PRESTADO",
		"DADOS DO TOMADOR",
		"INFORMA\xc7\xd5ES COMPLEMENTARES",
	}
	var content strings.Builder
	for i, title := range titles {
		y := 760 - i*14
		content.WriteString("BT /FT 7 Tf 20 ")
		content.WriteString(strconv.Itoa(y))
		content.WriteString(" Td (")
		content.WriteString(title)
		content.WriteString(") Tj ET\n")
	}
	doc := buildTestDoc(t, testPage{resources: m6BaseResources, content: content.String()})
	res := ruleByID(t, "R-012").Evaluate(doc, nil)
	assertStatus(t, res, report.StatusPass)
	if !strings.Contains(res.Evidence, "4 título(s)") {
		t.Errorf("evidência %q não contou os quatro títulos", res.Evidence)
	}
}

func TestM6R013Block212LongDateTimeLabel(t *testing.T) {
	doc := buildTestDoc(t, testPage{
		resources: m6BaseResources,
		content:   "BT /FT 7 Tf 20 700 Td (DATA E HORA DA EMISSAO DA NFS-E:) Tj ET",
	})
	assertStatus(t, ruleByID(t, "R-013").Evaluate(doc, nil), report.StatusPass)
}

func TestM6R014ContentWithCurrencyAndNumbers(t *testing.T) {
	doc := buildTestDoc(t, testPage{
		resources: m6BaseResources,
		content: strings.Join([]string{
			"BT /FC 7 Tf 20 700 Td (R$ 1.234,56) Tj ET",
			"BT /FC 7 Tf 20 680 Td (31/12/2026) Tj ET",
		}, "\n"),
	})
	assertStatus(t, ruleByID(t, "R-014").Evaluate(doc, nil), report.StatusPass)
}
