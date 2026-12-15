package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM6RecognizesTitleAndLabelAliases(t *testing.T) {
	titleDoc := buildTestDoc(t, testPage{
		resources: m6BaseResources,
		content: strings.Join([]string{
			"BT /FT 7 Tf 20 760 Td (INTERMEDIARIO DO SERVICO PRESTADO:) Tj ET",
			"BT /FT 7 Tf 20 740 Td (VALOR LIQUIDO DA NFS-E + IBS/CBS (TOTAL)) Tj ET",
		}, "\n"),
	})
	assertStatus(t, ruleByID(t, "R-012").Evaluate(titleDoc, nil), report.StatusPass)

	labelDoc := buildTestDoc(t, testPage{
		resources: m6BaseResources,
		content: strings.Join([]string{
			"BT /FL 6 Tf 20 700 Td (CPF/CNPJ:) Tj ET",
			"BT /FL 6 Tf 20 680 Td (INSCRICAO MUNICIPAL/ESTADUAL:) Tj ET",
			"BT /FL 7 Tf 20 660 Td (SERIE DA DPS:) Tj ET",
		}, "\n"),
	})
	assertStatus(t, ruleByID(t, "R-013").Evaluate(labelDoc, nil), report.StatusPass)

	contentDoc := buildTestDoc(t, testPage{
		resources: m6BaseResources,
		content: strings.Join([]string{
			"BT /FC 7 Tf 20 700 Td (Valor total: R$ 10,00) Tj ET",
			"BT /FC 7 Tf 20 680 Td (Emissao: 31/12/2026 10:30) Tj ET",
		}, "\n"),
	})
	assertStatus(t, ruleByID(t, "R-014").Evaluate(contentDoc, nil), report.StatusPass)

	badLabel := buildTestDoc(t, testPage{
		resources: m6BaseResources,
		content:   "BT /FL 6 Tf 20 700 Td (Serie da DPS:) Tj ET",
	})
	assertStatus(t, ruleByID(t, "R-013").Evaluate(badLabel, nil), report.StatusFail)
}
