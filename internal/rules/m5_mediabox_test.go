package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestR007QRPositionUsesMediaBoxOrigin(t *testing.T) {
	r := ruleByID(t, "R-007")
	size := qrMinSizeCm * ptPerCm
	const mediaBox = "18 36 613 878"

	placedRelative := buildTestDoc(t, testPage{mediaBox: mediaBox})
	p := &placedRelative.Pages[0]
	p.Images = append(p.Images, pdf.Image{
		Name:   "QR",
		X:      p.MediaBox.X0 + qrPosXCm*ptPerCm,
		Y:      p.MediaBox.Y1 - qrPosYCm*ptPerCm - size,
		Width:  size,
		Height: size,
	})
	assertStatus(t, r.Evaluate(placedRelative, nil), report.StatusPass)

	placedFromAbsoluteOrigin := buildTestDoc(t, testPage{mediaBox: mediaBox})
	p = &placedFromAbsoluteOrigin.Pages[0]
	p.Images = append(p.Images, pdf.Image{
		Name:   "QR",
		X:      qrPosXCm * ptPerCm,
		Y:      p.MediaBox.Y1 - qrPosYCm*ptPerCm - size,
		Width:  size,
		Height: size,
	})
	res := r.Evaluate(placedFromAbsoluteOrigin, nil)
	assertStatus(t, res, report.StatusFail)
	if res.Evidence == "" {
		t.Error("QR fora da posição calculada a partir do MediaBox sem evidência")
	}
}
