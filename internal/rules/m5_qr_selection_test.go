package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM5RulesIgnoreDecoyLogoWhenQRCodePresent(t *testing.T) {
	doc := buildRasterQRDoc(t, qrURLPrefix+testChave)
	page := &doc.Pages[0]
	size := qrMinSizeCm * ptPerCm
	page.Images = append([]pdf.Image{{
		Name:   "Logo",
		X:      qrPosXCm * ptPerCm,
		Y:      page.MediaBox.Y1 - qrPosYCm*ptPerCm - size,
		Width:  size,
		Height: size,
	}}, page.Images...)

	r7 := ruleByID(t, "R-007")
	assertStatus(t, r7.Evaluate(doc, nil), report.StatusPass)

	r9 := ruleByID(t, "R-009")
	assertStatus(t, r9.Evaluate(doc, testXML("2")), report.StatusPass)
}
