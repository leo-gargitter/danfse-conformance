package rules

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

const testChave = "35503082262626262000113000000000010326110000001035"

func testXML(tpAmb string) []byte {
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse">
  <infNFSe Id="NFS%s">
    <DPS><infDPS><tpAmb>%s</tpAmb></infDPS></DPS>
  </infNFSe>
</NFSe>`, testChave, tpAmb))
}

func fontResource(baseFont string) string {
	return fmt.Sprintf("<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /%s /FontDescriptor << /FontFile2 99 0 R >> >> >> >>", baseFont)
}

func TestR006HeaderTextStyle(t *testing.T) {
	r := ruleByID(t, "R-006")
	res := fontResource("ABCDEF+Arial-BoldMT")
	okContent := strings.Join([]string{
		"BT /F1 9 Tf 20 810 Td (DANFSe v2.1) Tj ET",
		"BT /F1 9 Tf 20 798 Td (Documento Auxiliar da NFS-e) Tj ET",
	}, "\n")
	ok := buildTestDoc(t, testPage{resources: res, content: okContent})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	wrongSize := buildTestDoc(t, testPage{resources: res, content: strings.Replace(okContent, "/F1 9 Tf 20 810", "/F1 8 Tf 20 810", 1)})
	assertStatus(t, r.Evaluate(wrongSize, nil), report.StatusFail)

	notBold := buildTestDoc(t, testPage{resources: fontResource("ArialMT"), content: okContent})
	assertStatus(t, r.Evaluate(notBold, nil), report.StatusFail)

	wrongFont := buildTestDoc(t, testPage{resources: fontResource("Helvetica-Bold"), content: okContent})
	assertStatus(t, r.Evaluate(wrongFont, nil), report.StatusFail)

	missing := buildTestDoc(t, testPage{resources: res, content: "BT /F1 9 Tf 20 810 Td (DANFSe v2.1) Tj ET"})
	resMissing := r.Evaluate(missing, nil)
	assertStatus(t, resMissing, report.StatusFail)
	if !strings.Contains(resMissing.Evidence, "Documento Auxiliar") {
		t.Errorf("evidência sem o texto ausente: %s", resMissing.Evidence)
	}
}

func TestR007QRSizeAndPosition(t *testing.T) {
	r := ruleByID(t, "R-007")
	size := qrMinSizeCm * ptPerCm
	docWithImage := func(w, h, x, yTop float64) *pdf.Document {
		doc := buildTestDoc(t, testPage{content: ""})
		pageH := doc.Pages[0].MediaBox.Y1
		doc.Pages[0].Images = append(doc.Pages[0].Images, pdf.Image{
			Name:   "QR",
			X:      x,
			Y:      pageH - yTop - h,
			Width:  w,
			Height: h,
		})
		return doc
	}

	ok := docWithImage(size, size, qrPosXCm*ptPerCm, qrPosYCm*ptPerCm)
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	larger := docWithImage(size+5, size+5, qrPosXCm*ptPerCm, qrPosYCm*ptPerCm)
	assertStatus(t, r.Evaluate(larger, nil), report.StatusPass)

	small := docWithImage(1.4*ptPerCm, 1.4*ptPerCm, qrPosXCm*ptPerCm, qrPosYCm*ptPerCm)
	res := r.Evaluate(small, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "mínimo") {
		t.Errorf("evidência sem tamanho mínimo: %s", res.Evidence)
	}

	shifted := docWithImage(size, size, 10*ptPerCm, qrPosYCm*ptPerCm)
	res = r.Evaluate(shifted, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "esperado X=") {
		t.Errorf("evidência sem posição esperada: %s", res.Evidence)
	}

	shiftedY := docWithImage(size, size, qrPosXCm*ptPerCm, 3*ptPerCm)
	res = r.Evaluate(shiftedY, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "esperado X=") {
		t.Errorf("evidência sem posição esperada: %s", res.Evidence)
	}

	missing := buildTestDoc(t, testPage{content: ""})
	assertStatus(t, r.Evaluate(missing, nil), report.StatusFail)

	wrongQRWithLogoAtExpectedSpot := buildRasterQRDoc(t, qrURLPrefix+testChave)
	qrPage := wrongQRWithLogoAtExpectedSpot.Pages[0]
	qrPage.Images[0].X = 10 * ptPerCm
	qrPage.Images[0].Y = qrPage.MediaBox.Y1 - qrPosYCm*ptPerCm - size
	qrPage.Images = append([]pdf.Image{{
		Name:   "Logo",
		X:      qrPosXCm * ptPerCm,
		Y:      qrPage.MediaBox.Y1 - qrPosYCm*ptPerCm - size,
		Width:  size,
		Height: size,
	}}, qrPage.Images...)
	res = r.Evaluate(wrongQRWithLogoAtExpectedSpot, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "esperado X=") {
		t.Errorf("R-007 validou imagem que não é QR Code: %s", res.Evidence)
	}
}

func qrDocWithComplement(t *testing.T, lines []string, res string) *pdf.Document {
	t.Helper()
	size := qrMinSizeCm * ptPerCm
	content := ""
	for i, line := range lines {
		y := 760 - i*8
		content += fmt.Sprintf("BT /F1 6 Tf 250 %d Td (%s) Tj ET\n", y, line)
	}
	doc := buildTestDoc(t, testPage{resources: res, content: content})
	h := doc.Pages[0].MediaBox.Y1
	doc.Pages[0].Images = append(doc.Pages[0].Images, pdf.Image{
		Name:   "QR",
		X:      qrPosXCm * ptPerCm,
		Y:      h - qrPosYCm*ptPerCm - size,
		Width:  size,
		Height: size,
	})
	return doc
}

func buildRasterQRDoc(t *testing.T, payload string) *pdf.Document {
	t.Helper()
	const px = 256
	matrix, err := qrcode.NewQRCodeWriter().Encode(
		payload, gozxing.BarcodeFormat_QR_CODE, px, px, nil)
	if err != nil {
		t.Fatalf("gerando QR de teste: %v", err)
	}
	w, h := matrix.GetWidth(), matrix.GetHeight()
	pixels := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if matrix.Get(x, y) {
				pixels[y*w+x] = 0
			} else {
				pixels[y*w+x] = 255
			}
		}
	}
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(pixels); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	content := "q 43.1 0 0 43.1 495.5 751.6 cm /QR Do Q"
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")
	fmt.Fprintf(&buf, "1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	fmt.Fprintf(&buf, "2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n")
	fmt.Fprintf(&buf, "3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /XObject << /QR 5 0 R >> >> /Contents 4 0 R >>\nendobj\n")
	fmt.Fprintf(&buf, "4 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(content), content)
	fmt.Fprintf(&buf, "5 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n",
		w, h, compressed.Len())
	buf.Write(compressed.Bytes())
	buf.WriteString("\nendstream\nendobj\n")
	buf.WriteString("trailer\n<< /Root 1 0 R >>\n%%EOF\n")
	doc, err := pdf.Parse(buf.Bytes())
	if err != nil {
		t.Fatalf("parse do PDF com QR raster: %v", err)
	}
	if len(doc.Pages) != 1 || len(doc.Pages[0].Images) != 1 {
		t.Fatalf("PDF com QR não produziu imagem: %+v", doc.Pages)
	}
	return doc
}

func TestR008QRComplementText(t *testing.T) {
	r := ruleByID(t, "R-008")
	res := fontResource("MicrosoftSansSerif")
	lines := []string{
		"A autenticidade desta NFS-e pode ser verificada",
		"pela leitura deste codigo QR ou pela consulta da",
		"chave de acesso no portal nacional da NFS-e",
	}
	ok := qrDocWithComplement(t, lines, res)
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	twoLines := qrDocWithComplement(t, []string{lines[0], lines[1] + " " + lines[2]}, res)
	resTwo := r.Evaluate(twoLines, nil)
	assertStatus(t, resTwo, report.StatusFail)
	if !strings.Contains(resTwo.Evidence, "linha") {
		t.Errorf("evidência sem contagem de linhas: %s", resTwo.Evidence)
	}

	wrongFont := qrDocWithComplement(t, lines, fontResource("ArialMT"))
	assertStatus(t, r.Evaluate(wrongFont, nil), report.StatusFail)

	wrongSizeContent := strings.Join([]string{
		"BT /F1 7 Tf 250 760 Td (A autenticidade desta NFS-e pode ser verificada) Tj ET",
		"BT /F1 7 Tf 250 752 Td (pela leitura deste codigo QR ou pela consulta da) Tj ET",
		"BT /F1 7 Tf 250 744 Td (chave de acesso no portal nacional da NFS-e) Tj ET",
	}, "\n")
	wrongSize := buildTestDoc(t, testPage{resources: res, content: wrongSizeContent})
	assertStatus(t, r.Evaluate(wrongSize, nil), report.StatusFail)

	arbitrary := qrDocWithComplement(t, []string{
		"linha um qualquer",
		"linha dois qualquer",
		"linha tres qualquer",
	}, res)
	assertStatus(t, r.Evaluate(arbitrary, nil), report.StatusFail)
}

func TestR009QRUrl(t *testing.T) {
	r := ruleByID(t, "R-009")
	expected := qrURLPrefix + testChave

	ok := buildRasterQRDoc(t, expected)
	assertStatus(t, r.Evaluate(ok, testXML("2")), report.StatusPass)

	wrongKey := buildRasterQRDoc(t, qrURLPrefix+strings.Repeat("9", 50))
	res := r.Evaluate(wrongKey, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "URL esperada") {
		t.Errorf("evidência sem URL esperada: %s", res.Evidence)
	}

	asciiBytesOnly := buildTestDoc(t, testPage{content: ""})
	asciiBytesOnly.Pages[0].Images = append(asciiBytesOnly.Pages[0].Images, pdf.Image{
		Name: "QR", PixelWidth: 10, PixelHeight: 10, Data: []byte(expected),
		ColorSpace: "DeviceGray", BitsPerComponent: 8,
	})
	res = r.Evaluate(asciiBytesOnly, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "decodificar") {
		t.Errorf("evidência sem falha de decodificação: %s", res.Evidence)
	}

	textOnly := buildTestDoc(t, testPage{content: fmt.Sprintf("BT /F1 6 Tf 10 10 Td (%s) Tj ET", expected)})
	assertStatus(t, r.Evaluate(textOnly, testXML("2")), report.StatusFail)

	missing := buildTestDoc(t, testPage{content: ""})
	assertStatus(t, r.Evaluate(missing, testXML("2")), report.StatusFail)
	assertStatus(t, r.Evaluate(missing, nil), report.StatusFail)
}

func TestR010TestEnvironmentWarning(t *testing.T) {
	r := ruleByID(t, "R-010")
	redContent := "1 0 0 rg\nBT /F1 9 Tf 20 780 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET"
	res := fontResource("Arial-BoldMT")
	ok := buildTestDoc(t, testPage{resources: res, content: redContent})
	assertStatus(t, r.Evaluate(ok, testXML("2")), report.StatusPass)

	black := buildTestDoc(t, testPage{resources: res, content: "0 g\nBT /F1 9 Tf 20 780 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET"})
	resBlack := r.Evaluate(black, testXML("2"))
	assertStatus(t, resBlack, report.StatusFail)
	if !strings.Contains(resBlack.Evidence, "estilo incorreto") {
		t.Errorf("evidência sem estilo incorreto: %s", resBlack.Evidence)
	}

	wrongSize := buildTestDoc(t, testPage{resources: res, content: "1 0 0 rg\nBT /F1 8 Tf 20 780 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET"})
	assertStatus(t, r.Evaluate(wrongSize, testXML("2")), report.StatusFail)

	notBold := buildTestDoc(t, testPage{
		resources: fontResource("ArialMT"),
		content:   "1 0 0 rg\nBT /F1 9 Tf 20 780 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET",
	})
	assertStatus(t, r.Evaluate(notBold, testXML("2")), report.StatusFail)

	missing := buildTestDoc(t, testPage{resources: res, content: ""})
	assertStatus(t, r.Evaluate(missing, testXML("2")), report.StatusFail)

	notRequired := buildTestDoc(t, testPage{resources: res, content: ""})
	assertStatus(t, r.Evaluate(notRequired, testXML("1")), report.StatusPass)

	noXML := buildTestDoc(t, testPage{resources: res, content: ""})
	assertStatus(t, r.Evaluate(noXML, nil), report.StatusSkip)
}

func TestM5WithHomologacaoFixture(t *testing.T) {
	xmlData, err := os.ReadFile("../../fixtures/homologacao.xml")
	if err != nil {
		t.Fatalf("lendo fixture de homologação: %v", err)
	}
	chave, ok := extractChaveAcesso(xmlData)
	if !ok {
		t.Fatal("fixture de homologação sem chave de acesso válida")
	}
	tpAmb, ok := parseTpAmb(xmlData)
	if !ok || tpAmb != "2" {
		t.Fatalf("fixture de homologação com tpAmb = %q, esperado 2", tpAmb)
	}

	r9 := ruleByID(t, "R-009")
	qrDoc := buildRasterQRDoc(t, qrURLPrefix+chave)
	assertStatus(t, r9.Evaluate(qrDoc, xmlData), report.StatusPass)

	r10 := ruleByID(t, "R-010")
	warnDoc := buildTestDoc(t, testPage{
		resources: fontResource("Arial-BoldMT"),
		content:   "1 0 0 rg\nBT /F1 9 Tf 20 780 Td (NFS-e SEM VALIDADE JURIDICA) Tj ET",
	})
	assertStatus(t, r10.Evaluate(warnDoc, xmlData), report.StatusPass)

	r11 := ruleByID(t, "R-011")
	keyDoc := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (Chave de acesso: %s) Tj ET", chave),
	})
	assertStatus(t, r11.Evaluate(keyDoc, xmlData), report.StatusPass)

	wrongKeyDoc := buildTestDoc(t, testPage{
		content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET", chave[:49]+"9"),
	})
	assertStatus(t, r11.Evaluate(wrongKeyDoc, xmlData), report.StatusFail)
}

func TestR011AccessKeyBlock(t *testing.T) {
	r := ruleByID(t, "R-011")
	okContent := fmt.Sprintf("BT /F1 7 Tf 20 700 Td (Chave de acesso: %s) Tj ET", testChave)
	ok := buildTestDoc(t, testPage{content: okContent})
	assertStatus(t, r.Evaluate(ok, testXML("2")), report.StatusPass)

	withoutXML := buildTestDoc(t, testPage{content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET", testChave)})
	assertStatus(t, r.Evaluate(withoutXML, nil), report.StatusPass)

	wrongKey := testChave[:49] + "9"
	wrong := buildTestDoc(t, testPage{content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET", wrongKey)})
	res := r.Evaluate(wrong, testXML("2"))
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "diverge") {
		t.Errorf("evidência sem divergência de chave: %s", res.Evidence)
	}

	split := buildTestDoc(t, testPage{content: fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (%s) Tj ET\nBT /F1 7 Tf 20 690 Td (%s) Tj ET",
		testChave[:25], testChave[25:])})
	assertStatus(t, r.Evaluate(split, testXML("2")), report.StatusFail)

	short := buildTestDoc(t, testPage{content: fmt.Sprintf("BT /F1 7 Tf 20 700 Td (%s) Tj ET", testChave[:48])})
	assertStatus(t, r.Evaluate(short, testXML("2")), report.StatusFail)

	urlOnly := buildTestDoc(t, testPage{content: fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (%s%s) Tj ET", qrURLPrefix, testChave)})
	assertStatus(t, r.Evaluate(urlOnly, testXML("2")), report.StatusFail)

	splitURL := buildTestDoc(t, testPage{content: fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (%s) Tj (%s) Tj ET", qrURLPrefix, testChave)})
	assertStatus(t, r.Evaluate(splitURL, testXML("2")), report.StatusFail)

	farSplitURL := buildTestDoc(t, testPage{content: fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (%s) Tj ET\nBT /F1 7 Tf 300 700 Td (%s) Tj ET",
		qrURLPrefix, testChave)})
	assertStatus(t, r.Evaluate(farSplitURL, testXML("2")), report.StatusFail)

	urlPlusPrintedKey := buildTestDoc(t, testPage{content: fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (%s%s Chave: %s) Tj ET",
		qrURLPrefix, testChave, testChave)})
	assertStatus(t, r.Evaluate(urlPlusPrintedKey, testXML("2")), report.StatusPass)

	urlInRunAndPrintedKeyInAnother := buildTestDoc(t, testPage{content: fmt.Sprintf(
		"BT /F1 7 Tf 20 700 Td (%s) Tj (%s) Tj ET\nBT /F1 7 Tf 20 690 Td (Chave: %s) Tj ET",
		qrURLPrefix, testChave, testChave)})
	assertStatus(t, r.Evaluate(urlInRunAndPrintedKeyInAnother, testXML("2")), report.StatusPass)
}

func TestR006HeaderPhrasesSplitAcrossRuns(t *testing.T) {
	r := ruleByID(t, "R-006")
	res := fontResource("ABCDEF+Arial-BoldMT")
	content := strings.Join([]string{
		"BT /F1 9 Tf 20 810 Td (DANFSe) Tj (v2.1) Tj ET",
		"BT /F1 9 Tf 20 798 Td (Documento Auxiliar) Tj (da NFS-e) Tj ET",
	}, "\n")
	doc := buildTestDoc(t, testPage{resources: res, content: content})
	assertStatus(t, r.Evaluate(doc, nil), report.StatusPass)
}

func TestR010WarningSplitAcrossRuns(t *testing.T) {
	r := ruleByID(t, "R-010")
	res := fontResource("Arial-BoldMT")
	content := "1 0 0 rg\nBT /F1 9 Tf 20 780 Td (NFS-e SEM VALIDADE) Tj (JURIDICA) Tj ET"
	doc := buildTestDoc(t, testPage{resources: res, content: content})
	assertStatus(t, r.Evaluate(doc, testXML("2")), report.StatusPass)
}
