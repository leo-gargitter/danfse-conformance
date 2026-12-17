package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5EdgeCases(t *testing.T) {
	t.Run("R-006 mixed bold and regular runs", func(t *testing.T) {
		res := "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> >> " +
			"/F2 << /Type /Font /Subtype /Type1 /BaseFont /ArialMT /FontDescriptor << /FontFile2 99 0 R >> >> >> >>"
		content := "BT /F1 9 Tf 20 810 Td (DANFSe ) Tj /F2 9 Tf (v2.1) Tj ET\n" +
			"BT /F1 9 Tf 20 798 Td (Documento Auxiliar da NFS-e) Tj ET"
		doc := buildTestDoc(t, testPage{resources: res, content: content})
		assertStatus(t, ruleByID(t, "R-006").Evaluate(doc, nil), report.StatusFail)
	})

	t.Run("R-007 QR with insufficient height", func(t *testing.T) {
		size := qrMinSizeCm * ptPerCm
		doc := buildTestDoc(t, testPage{content: ""})
		pageH := doc.Pages[0].MediaBox.Y1
		doc.Pages[0].Images = append(doc.Pages[0].Images, pdf.Image{
			Name: "QR", X: qrPosXCm * ptPerCm, Y: pageH - qrPosYCm*ptPerCm - size,
			Width: size, Height: 1.2 * ptPerCm,
		})
		assertStatus(t, ruleByID(t, "R-007").Evaluate(doc, nil), report.StatusFail)
	})

	t.Run("R-011 grouped key accepted", func(t *testing.T) {
		grouped := testChave[:10] + " " + testChave[10:20] + " " + testChave[20:30] + " " +
			testChave[30:40] + " " + testChave[40:]
		doc := buildTestDoc(t, testPage{
			content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (Chave: %s) Tj ET", grouped),
		})
		assertStatus(t, ruleByID(t, "R-011").Evaluate(doc, testXML("2")), report.StatusPass)
	})

	t.Run("R-011 key split into distant blocks rejected", func(t *testing.T) {
		doc := buildTestDoc(t, testPage{
			content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET\nBT /F1 7 Tf 200 700 Td (%s) Tj ET",
				testChave[:25], testChave[25:]),
		})
		res := ruleByID(t, "R-011").Evaluate(doc, testXML("2"))
		assertStatus(t, res, report.StatusFail)
		if !strings.Contains(res.Evidence, "bloco único") {
			t.Errorf("evidência sem bloco único: %s", res.Evidence)
		}
	})

	t.Run("R-011 key accepted when sharing line with QR URL", func(t *testing.T) {
		doc := buildTestDoc(t, testPage{
			content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s %s) Tj ET",
				qrURLPrefix+testChave, testChave),
		})
		assertStatus(t, ruleByID(t, "R-011").Evaluate(doc, testXML("2")), report.StatusPass)
	})
}
