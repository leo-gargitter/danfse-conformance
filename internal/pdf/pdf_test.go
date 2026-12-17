package pdf

import (
	"bytes"
	"compress/zlib"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testObject struct {
	num    int
	body   string
	stream []byte
}

func buildTestPDF(t *testing.T, objects []testObject) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")
	for _, obj := range objects {
		buf.WriteString(itoa(obj.num) + " 0 obj\n")
		if obj.stream != nil {
			buf.WriteString("<< " + obj.body + " /Length " + itoa(len(obj.stream)) + " >>\nstream\n")
			buf.Write(obj.stream)
			buf.WriteString("\nendstream\nendobj\n")
		} else {
			buf.WriteString(obj.body)
			buf.WriteString("\nendobj\n")
		}
	}
	buf.WriteString("trailer\n<< /Root 1 0 R >>\n%%EOF\n")
	return buf.Bytes()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}

func flate(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParseSyntheticPDF(t *testing.T) {
	content1 := []byte(`q
0.95 g
10 20 100 30 re f
Q
0.5 w
1 0 0 RG
10 10 m
110 10 l
S
BT
/F1 9 Tf
0 0 1 rg
72 700 Td
(Hello) Tj
ET
BT
/F1 7 Tf
0 g
100 600 Td
[(A) -120 (B)] TJ
ET
q
100 0 0 100 400 500 cm
/Im1 Do
Q
`)
	content2a := []byte("BT /F2 8 Tf 10 50 Td <0102> Tj ET\n")
	content2b := []byte("0.5 g 5 5 20 10 re f\n")
	cmap := []byte(`/CIDInit /ProcSet findresource begin
begincmap
1 beginbfchar
<01> <0041>
<02> <00E7>
endbfchar
endcmap
`)
	imageData := flate(t, make([]byte, 100))

	objects := []testObject{
		{num: 1, body: "<< /Type /Catalog /Pages 2 0 R >>"},
		{num: 2, body: "<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 595 842] " +
			"/Resources << /Font << /F1 6 0 R /F2 7 0 R >> /XObject << /Im1 8 0 R >> >> >>"},
		{num: 3, body: "<< /Type /Page /Parent 2 0 R /Contents 5 0 R >>"},
		{num: 4, body: "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 400] /Rotate 90 /Contents [9 0 R 10 0 R] >>"},
		{num: 5, body: "/Filter /FlateDecode", stream: flate(t, content1)},
		{num: 6, body: "<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Arial-BoldMT /FontDescriptor << /FontFile2 99 0 R >> /FirstChar 32 /LastChar 126 /Widths [500] >>"},
		{num: 7, body: "<< /Type /Font /Subtype /Type1 /BaseFont /Custom /FontDescriptor << /FontFile2 99 0 R >> /FirstChar 0 /Widths [500 500] /ToUnicode 11 0 R >>"},
		{num: 8, body: "/Type /XObject /Subtype /Image /Width 10 /Height 10 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode", stream: imageData},
		{num: 9, body: "", stream: content2a},
		{num: 10, body: "", stream: content2b},
		{num: 11, body: "", stream: cmap},
	}
	data := buildTestPDF(t, objects)
	doc, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Pages) != 2 {
		t.Fatalf("páginas = %d, esperado 2", len(doc.Pages))
	}

	p1 := doc.Pages[0]
	if p1.Number != 1 {
		t.Errorf("Number = %d", p1.Number)
	}
	if p1.MediaBox.Width() != 595 || p1.MediaBox.Height() != 842 {
		t.Errorf("MediaBox p1 = %+v", p1.MediaBox)
	}
	if len(p1.TextRuns) != 2 {
		t.Fatalf("runs p1 = %d: %+v", len(p1.TextRuns), p1.TextRuns)
	}
	r := p1.TextRuns[0]
	if r.Text != "Hello" || r.Font != "ABCDEF+Arial-BoldMT" || r.Size != 9 {
		t.Errorf("run 0 = %+v", r)
	}
	if math.Abs(r.X-72) > 0.001 || math.Abs(r.Y-700) > 0.001 {
		t.Errorf("posição run 0 = (%v,%v)", r.X, r.Y)
	}
	if r.Color != (Color{R: 0, G: 0, B: 1}) {
		t.Errorf("cor run 0 = %+v", r.Color)
	}
	r = p1.TextRuns[1]
	if r.Text != "AB" || r.Size != 7 || r.Color != (Color{}) {
		t.Errorf("run 1 = %+v", r)
	}
	if math.Abs(r.X-100) > 0.001 || math.Abs(r.Y-600) > 0.001 {
		t.Errorf("posição run 1 = (%v,%v)", r.X, r.Y)
	}

	if len(p1.Rects) != 1 {
		t.Fatalf("rects p1 = %+v", p1.Rects)
	}
	rect := p1.Rects[0]
	if rect.X != 10 || rect.Y != 20 || rect.Width != 100 || rect.Height != 30 {
		t.Errorf("rect = %+v", rect)
	}
	if math.Abs(rect.Color.R-0.95) > 1e-9 || rect.Color != Gray(rect.Color.R) {
		t.Errorf("cor rect = %+v", rect.Color)
	}

	if len(p1.Lines) != 1 {
		t.Fatalf("lines p1 = %+v", p1.Lines)
	}
	ln := p1.Lines[0]
	if ln.X1 != 10 || ln.Y1 != 10 || ln.X2 != 110 || ln.Y2 != 10 || ln.Width != 0.5 {
		t.Errorf("linha = %+v", ln)
	}
	if ln.Color != (Color{R: 1, G: 0, B: 0}) {
		t.Errorf("cor linha = %+v", ln.Color)
	}

	if len(p1.Images) != 1 {
		t.Fatalf("imagens p1 = %+v", p1.Images)
	}
	img := p1.Images[0]
	if img.Name != "Im1" || img.X != 400 || img.Y != 500 || img.Width != 100 || img.Height != 100 {
		t.Errorf("imagem = %+v", img)
	}
	if img.PixelWidth != 10 || img.PixelHeight != 10 || img.Filter != "FlateDecode" {
		t.Errorf("metadados imagem = %+v", img)
	}

	p2 := doc.Pages[1]
	if p2.MediaBox.Width() != 300 || p2.MediaBox.Height() != 400 {
		t.Errorf("MediaBox p2 = %+v", p2.MediaBox)
	}
	if p2.Rotate != 90 {
		t.Errorf("Rotate p2 = %d", p2.Rotate)
	}
	if len(p2.TextRuns) != 1 || p2.TextRuns[0].Text != "Aç" {
		t.Errorf("runs p2 = %+v", p2.TextRuns)
	}
	if len(p2.Rects) != 1 || p2.Rects[0].X != 5 || p2.Rects[0].Width != 20 {
		t.Errorf("rects p2 = %+v", p2.Rects)
	}
	if math.Abs(p2.Rects[0].Color.R-0.5) > 1e-9 {
		t.Errorf("cor rect p2 = %+v", p2.Rects[0].Color)
	}
}

func TestParseObjectStream(t *testing.T) {
	header := "2 0 3 29 4 101 "
	obj2 := "<< /Type /Catalog /Pages 3 0 R >>\n"
	obj3 := "<< /Type /Pages /Kids [4 0 R] /Count 1 /MediaBox [0 0 200 200] /Resources << /Font << /F1 7 0 R >> >> >>\n"
	obj4 := "<< /Type /Page /Parent 3 0 R /Contents 5 0 R >>\n"
	// Ajusta os offsets para corresponderem ao tamanho real dos objetos.
	header = "2 0 3 " + itoa(len(obj2)) + " 4 " + itoa(len(obj2)+len(obj3)) + " "
	streamBody := []byte(header + obj2 + obj3 + obj4)
	objects := []testObject{
		{num: 10, body: "/Type /ObjStm /N 3 /First " + itoa(len(header)) + " /Filter /FlateDecode", stream: flate(t, streamBody)},
		{num: 5, body: "", stream: []byte("BT /F1 12 Tf 15 25 Td (Oi) Tj ET")},
		{num: 7, body: "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FontDescriptor << /FontFile2 99 0 R >> >>"},
	}
	doc, err := Parse(buildTestPDF(t, objects))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Pages) != 1 {
		t.Fatalf("páginas = %d", len(doc.Pages))
	}
	if len(doc.Pages[0].TextRuns) != 1 || doc.Pages[0].TextRuns[0].Text != "Oi" {
		t.Fatalf("runs = %+v", doc.Pages[0].TextRuns)
	}
	if doc.Pages[0].MediaBox.Width() != 200 {
		t.Errorf("MediaBox = %+v", doc.Pages[0].MediaBox)
	}
}

func TestParseFormXObjectAndColorOperators(t *testing.T) {
	formContent := []byte("0 1 0 rg 20 30 40 50 re f 0.25 G 0 0 m 10 0 l S")
	objects := []testObject{
		{num: 1, body: "<< /Type /Catalog /Pages 2 0 R >>"},
		{num: 2, body: "<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 400 500] /Resources << /XObject << /Fm1 5 0 R >> >> >>"},
		{num: 3, body: "<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>"},
		{num: 4, body: "", stream: []byte("q 10 0 0 10 5 6 cm /Fm1 Do Q")},
		{num: 5, body: "/Type /XObject /Subtype /Form /BBox [0 0 60 60] /Matrix [1 0 0 1 2 3] /Resources << >> /Filter /FlateDecode", stream: flate(t, formContent)},
	}
	doc, err := Parse(buildTestPDF(t, objects))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	p := doc.Pages[0]
	if len(p.Rects) != 1 {
		t.Fatalf("rects = %+v", p.Rects)
	}
	// Form: scale 10 + translate (5,6), depois Matrix translate (2,3):
	// ponto do form vira 10*(p+2)+5, 10*(p_y+3)+6.
	// Rect 20,30 40x50 => x 225..625, y 336..836.
	r := p.Rects[0]
	if r.X != 225 || r.Y != 336 || r.Width != 400 || r.Height != 500 {
		t.Errorf("rect transformado = %+v", r)
	}
	if r.Color != (Color{R: 0, G: 1, B: 0}) {
		t.Errorf("cor = %+v", r.Color)
	}
	if len(p.Lines) != 1 {
		t.Fatalf("lines = %+v", p.Lines)
	}
	if math.Abs(p.Lines[0].Width-10) > 1e-9 {
		t.Errorf("largura efetiva da linha = %v", p.Lines[0].Width)
	}
	if math.Abs(p.Lines[0].Color.R-0.25) > 1e-9 {
		t.Errorf("cor da linha = %+v", p.Lines[0].Color)
	}
}

func TestParseInvalidPDF(t *testing.T) {
	if _, err := Parse([]byte("isto não é um PDF")); err == nil {
		t.Fatal("esperado erro para conteúdo não-PDF")
	}
	if _, err := Parse([]byte("%PDF-1.7\n")); err == nil {
		t.Fatal("esperado erro para PDF sem objetos")
	}
}

func TestOpen(t *testing.T) {
	objects := []testObject{
		{num: 1, body: "<< /Type /Catalog /Pages 2 0 R >>"},
		{num: 2, body: "<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 100 100] >>"},
		{num: 3, body: "<< /Type /Page /Parent 2 0 R >>"},
	}
	path := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(path, buildTestPDF(t, objects), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if len(doc.Pages) != 1 || doc.Pages[0].Width() != 100 {
		t.Fatalf("documento = %+v", doc)
	}
	if _, err := Open(filepath.Join(t.TempDir(), "ausente.pdf")); err == nil {
		t.Fatal("esperado erro para arquivo inexistente")
	}
}

func TestParseMultipleContentStreamsAndTjHex(t *testing.T) {
	objects := []testObject{
		{num: 1, body: "<< /Type /Catalog /Pages 2 0 R >>"},
		{num: 2, body: "<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 100 100] /Resources << /Font << /F1 4 0 R >> >> >>"},
		{num: 3, body: "<< /Type /Page /Parent 2 0 R /Contents [5 0 R 6 0 R] >>"},
		{num: 4, body: "<< /Type /Font /Subtype /Type1 /BaseFont /Arial /FontDescriptor << /FontFile2 99 0 R >> >>"},
		{num: 5, body: "", stream: []byte("BT /F1 10 Tf 1 2 Td <4869> Tj")},
		{num: 6, body: "", stream: []byte(" ( there) Tj ET")},
	}
	doc, err := Parse(buildTestPDF(t, objects))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	runs := doc.Pages[0].TextRuns
	if len(runs) != 2 {
		t.Fatalf("runs = %+v", runs)
	}
	if runs[0].Text != "Hi" || runs[1].Text != " there" {
		t.Errorf("textos = %+v", runs)
	}
	if !strings.HasPrefix(runs[0].Font, "Arial") {
		t.Errorf("fonte = %q", runs[0].Font)
	}
}

func TestParseEscapedNames(t *testing.T) {
	objects := []testObject{
		{num: 1, body: "<< /Type /Catalog /Pages 2 0 R >>"},
		{num: 2, body: "<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 100 100] /Resources << /Font << /F1 4 0 R >> >> >>"},
		{num: 3, body: "<< /Type /Page /Parent 2 0 R /Contents 5 0 R >>"},
		{num: 4, body: "<< /Type /Font /Subtype /Type1 /BaseFont /A#20B /FontDescriptor << /FontFile2 99 0 R >> >>"},
		{num: 5, body: "", stream: []byte("BT /F1 8 Tf 0 0 Td (x) Tj ET")},
	}
	doc, err := Parse(buildTestPDF(t, objects))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Pages[0].TextRuns) != 1 || doc.Pages[0].TextRuns[0].Font != "A B" {
		t.Fatalf("runs = %+v", doc.Pages[0].TextRuns)
	}
}
