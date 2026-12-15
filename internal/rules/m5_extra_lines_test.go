package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR008RejectsComplementSplitIntoFourLines(t *testing.T) {
	r := ruleByID(t, "R-008")
	res := fontResource("MicrosoftSansSerif")
	fourLines := qrDocWithComplement(t, []string{
		"A autenticidade desta NFS-e",
		"pode ser verificada pela leitura",
		"deste codigo QR ou pela consulta",
		"da chave de acesso no portal nacional da NFS-e",
	}, res)
	out := r.Evaluate(fourLines, nil)
	assertStatus(t, out, report.StatusFail)
	if !strings.Contains(out.Evidence, "linha") {
		t.Errorf("evidência sem contagem de linhas: %s", out.Evidence)
	}
}
