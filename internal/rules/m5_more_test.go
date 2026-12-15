package rules

import (
	"fmt"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR009QRUrlWithBareNumericId(t *testing.T) {
	r := ruleByID(t, "R-009")
	xmlData := []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse">
  <infNFSe Id="%s"><DPS><infDPS><tpAmb>2</tpAmb></infDPS></DPS></infNFSe>
</NFSe>`, testChave))
	doc := buildRasterQRDoc(t, qrURLPrefix+testChave)
	assertStatus(t, r.Evaluate(doc, xmlData), report.StatusPass)
}

func TestR010WithoutTpAmbSkips(t *testing.T) {
	r := ruleByID(t, "R-010")
	xmlData := []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse">
  <infNFSe Id="NFS%s"></infNFSe>
</NFSe>`, testChave))
	doc := buildTestDoc(t, testPage{})
	res := r.Evaluate(doc, xmlData)
	if res.Status != report.StatusSkip {
		t.Fatalf("R-010 sem tpAmb: status = %s, esperado %s (evidência: %s)",
			res.Status, report.StatusSkip, res.Evidence)
	}
}

func TestR006HeaderCaseAndSpacingInsensitive(t *testing.T) {
	r := ruleByID(t, "R-006")
	res := fontResource("ABCDEF+Arial-BoldMT")
	content := "BT /F1 9 Tf 20 810 Td (danfse   v2.0) Tj ET\n" +
		"BT /F1 9 Tf 20 798 Td (documento auxiliar da nfs-e) Tj ET"
	doc := buildTestDoc(t, testPage{resources: res, content: content})
	assertStatus(t, r.Evaluate(doc, nil), report.StatusPass)
}
