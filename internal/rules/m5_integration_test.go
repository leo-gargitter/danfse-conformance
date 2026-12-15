package rules

import (
	"os"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5AllHeaderQRRulesWithHomologacaoFixture(t *testing.T) {
	xmlData, err := os.ReadFile("../../fixtures/homologacao.xml")
	if err != nil {
		t.Fatalf("lendo fixture de homologação: %v", err)
	}
	chave, ok := extractChaveAcesso(xmlData)
	if !ok {
		t.Fatal("fixture de homologação sem chave de acesso válida")
	}

	doc := buildRasterQRDoc(t, qrURLPrefix+chave)
	page := &doc.Pages[0]
	black := pdf.Color{}
	red := pdf.Color{R: 1}
	arialBold := "ABCDEF+Arial-BoldMT"
	msSans := "MicrosoftSansSerif"
	page.TextRuns = append(page.TextRuns,
		pdf.TextRun{Text: "DANFSe v2.1", Font: arialBold, Size: 9, Color: black, X: 20, Y: 810},
		pdf.TextRun{Text: "Documento Auxiliar da NFS-e", Font: arialBold, Size: 9, Color: black, X: 20, Y: 798},
		pdf.TextRun{Text: "NFS-e SEM VALIDADE JURÍDICA", Font: arialBold, Size: 9, Color: red, X: 20, Y: 780},
		pdf.TextRun{Text: "A autenticidade desta NFS-e pode ser verificada", Font: msSans, Size: 6, Color: black, X: 250, Y: 760},
		pdf.TextRun{Text: "pela leitura deste código QR ou pela consulta da", Font: msSans, Size: 6, Color: black, X: 250, Y: 752},
		pdf.TextRun{Text: "chave de acesso no portal nacional da NFS-e", Font: msSans, Size: 6, Color: black, X: 250, Y: 744},
		pdf.TextRun{Text: "Chave de acesso: " + chave, Font: msSans, Size: 7, Color: black, X: 20, Y: 700},
	)

	for _, id := range []string{"R-006", "R-007", "R-008", "R-009", "R-010", "R-011"} {
		res := ruleByID(t, id).Evaluate(doc, xmlData)
		assertStatus(t, res, report.StatusPass)
	}
}
