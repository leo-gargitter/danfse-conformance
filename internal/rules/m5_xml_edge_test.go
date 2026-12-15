package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR010SkipsWhenTpAmbIsAbsentOrXMLIsInvalid(t *testing.T) {
	r := ruleByID(t, "R-010")
	doc := buildTestDoc(t, testPage{content: ""})

	for name, xmlData := range map[string][]byte{
		"nil":        nil,
		"vazio":      []byte("   "),
		"malformado": []byte("<NFSe><infNFSe>"),
		"sem tpAmb":  []byte(`<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse"><infNFSe Id="NFS1"><DPS><infDPS></infDPS></DPS></infNFSe></NFSe>`),
	} {
		res := r.Evaluate(doc, xmlData)
		assertStatus(t, res, report.StatusSkip)
		if !strings.Contains(res.Evidence, "tpAmb") {
			t.Errorf("%s: evidência sem tpAmb: %s", name, res.Evidence)
		}
	}
}

func TestM5RulesRejectMalformedXMLWhereKeyIsRequired(t *testing.T) {
	malformed := []byte("<NFSe><infNFSe>")

	r9 := ruleByID(t, "R-009")
	qrDoc := buildRasterQRDoc(t, qrURLPrefix+testChave)
	res9 := r9.Evaluate(qrDoc, malformed)
	assertStatus(t, res9, report.StatusFail)
	if !strings.Contains(res9.Evidence, "XML sem chave") {
		t.Errorf("R-009: evidência inesperada: %s", res9.Evidence)
	}

	r11 := ruleByID(t, "R-011")
	keyDoc := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET", testChave),
	})
	res11 := r11.Evaluate(keyDoc, malformed)
	assertStatus(t, res11, report.StatusFail)
	if !strings.Contains(res11.Evidence, "XML sem chave") {
		t.Errorf("R-011: evidência inesperada: %s", res11.Evidence)
	}
}

func TestR010PassesWhenTpAmbIsNotRestrictedTest(t *testing.T) {
	r := ruleByID(t, "R-010")
	doc := buildTestDoc(t, testPage{content: ""})
	res := r.Evaluate(doc, testXML("1"))
	assertStatus(t, res, report.StatusPass)
	if !strings.Contains(res.Evidence, "tpAmb=1") {
		t.Errorf("evidência sem tpAmb=1: %s", res.Evidence)
	}
}
