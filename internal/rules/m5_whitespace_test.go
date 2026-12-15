package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5HeaderPhrasesIgnoreExtraWhitespace(t *testing.T) {
	t.Run("R-006", func(t *testing.T) {
		res := fontResource("ABCDEF+Arial-BoldMT")
		content := "BT /F1 9 Tf 20 810 Td (DANFSe  v2.0) Tj ET\n" +
			"BT /F1 9 Tf 20 798 Td (Documento   Auxiliar da NFS-e) Tj ET"
		doc := buildTestDoc(t, testPage{resources: res, content: content})
		assertStatus(t, ruleByID(t, "R-006").Evaluate(doc, nil), report.StatusPass)
	})

	t.Run("R-010", func(t *testing.T) {
		res := fontResource("Arial-BoldMT")
		content := "1 0 0 rg\nBT /F1 9 Tf 20 780 Td (NFS-e  SEM   VALIDADE JURIDICA) Tj ET"
		doc := buildTestDoc(t, testPage{resources: res, content: content})
		assertStatus(t, ruleByID(t, "R-010").Evaluate(doc, testXML("2")), report.StatusPass)
	})
}
