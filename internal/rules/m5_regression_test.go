package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR008ComplementCaseInsensitive(t *testing.T) {
	r := ruleByID(t, "R-008")
	res := fontResource("MicrosoftSansSerif")
	content := strings.Join([]string{
		"BT /F1 6 Tf 250 760 Td (A AUTENTICIDADE DESTA NFS-E PODE SER VERIFICADA) Tj ET",
		"BT /F1 6 Tf 250 752 Td (PELA LEITURA DESTE CODIGO QR OU PELA CONSULTA DA) Tj ET",
		"BT /F1 6 Tf 250 744 Td (CHAVE DE ACESSO NO PORTAL NACIONAL DA NFS-E) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{resources: res, content: content})
	assertStatus(t, r.Evaluate(doc, nil), report.StatusPass)
}

func TestR011KeySplitAcrossRunsOnSameLine(t *testing.T) {
	r := ruleByID(t, "R-011")
	content := fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (Chave de acesso: ) Tj (%s) Tj (%s) Tj ET",
		testChave[:25], testChave[25:])
	doc := buildTestDoc(t, testPage{content: content})
	assertStatus(t, r.Evaluate(doc, testXML("2")), report.StatusPass)
}
