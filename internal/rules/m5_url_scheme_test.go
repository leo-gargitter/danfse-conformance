package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR009QRUrlRejectsInsecureSchemeAndUppercaseHost(t *testing.T) {
	r := ruleByID(t, "R-009")
	variants := map[string]string{
		"http":          strings.Replace(qrURLPrefix, "https://", "http://", 1) + testChave,
		"host caixa":    strings.Replace(qrURLPrefix, "www.nfse.gov.br", "WWW.NFSE.GOV.BR", 1) + testChave,
		"parametro":     strings.Replace(qrURLPrefix, "tpc=1", "tpc=2", 1) + testChave,
		"sem protocolo": strings.TrimPrefix(qrURLPrefix, "https://") + testChave,
	}
	for name, payload := range variants {
		t.Run(name, func(t *testing.T) {
			doc := buildRasterQRDoc(t, payload)
			res := r.Evaluate(doc, testXML("2"))
			assertStatus(t, res, report.StatusFail)
			if !strings.Contains(res.Evidence, "URL esperada") {
				t.Errorf("evidência sem URL esperada: %s", res.Evidence)
			}
		})
	}
}
