package rules

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

var identificationFieldLabels = map[string]string{
	"Chave de Acesso da NFS-e":        "CHAVE DE ACESSO DA NFS-e",
	"Número da NFS-e":                 "NUMERO DA NFS-e",
	"Competência da NFS-e":            "COMPETENCIA DA NFS-e",
	"Data e Hora da Emissão da NFS-e": "DATA E HORA DA EMISSAO DA NFS-e",
	"Número da DPS":                   "NUMERO DA DPS",
	"Série da DPS":                    "SERIE DA DPS",
	"Data e Hora da Emissão da DPS":   "DATA E HORA DA EMISSAO DA DPS",
	"Emitente da NFS-e":               "EMITENTE DA NFS-e",
	"Situação da NFS-e":               "SITUACAO DA NFS-e",
	"Finalidade":                      "FINALIDADE",
}

type fieldOverride struct {
	x, yTop       float64
	width, height float64
	remove        bool
	noBox         bool
}

func identificationContent(overrides map[string]fieldOverride) string {
	var b strings.Builder
	for _, f := range identificationFields() {
		ov, hasOverride := overrides[f.name]
		if hasOverride && ov.remove {
			continue
		}
		left, top := f.left, f.top
		width, height := f.width, f.height
		if hasOverride {
			left, top = ov.x, ov.yTop
			if ov.width > 0 {
				width = ov.width
			}
			if ov.height > 0 {
				height = ov.height
			}
		}
		yBottom := 842 - (top+height)*ptPerCm
		if !hasOverride || !ov.noBox {
			fmt.Fprintf(&b, "1 g %.2f %.2f %.2f %.2f re f\n",
				left*ptPerCm, yBottom, width*ptPerCm, height*ptPerCm)
		}
		x := left*ptPerCm + 3
		y := yBottom + 4
		fmt.Fprintf(&b, "BT /F1 7 Tf %.2f %.2f Td (%s) Tj ET\n", x, y, identificationFieldLabels[f.name])
	}
	return b.String()
}

func TestR018IdentificationFieldPositions(t *testing.T) {
	r := ruleByID(t, "R-018")

	ok := buildTestDoc(t, testPage{content: identificationContent(nil)})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	stroked := buildTestDoc(t, testPage{content: strings.ReplaceAll(identificationContent(nil), " re f", " re S")})
	assertStatus(t, r.Evaluate(stroked, nil), report.StatusPass)

	movedVertical := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Chave de Acesso da NFS-e": {x: 0.30, yTop: 2.27},
	})})
	res := r.Evaluate(movedVertical, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Chave de Acesso") || !strings.Contains(res.Evidence, "fora da posição") {
		t.Errorf("evidência sem campo deslocado verticalmente: %s", res.Evidence)
	}

	movedHorizontal := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Número da NFS-e": {x: 5.41, yTop: 2.27},
	})})
	res = r.Evaluate(movedHorizontal, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Número da NFS-e") || !strings.Contains(res.Evidence, "fora da posição") {
		t.Errorf("evidência sem deslocamento horizontal: %s", res.Evidence)
	}

	tooNarrow := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Número da NFS-e": {x: 0.30, yTop: 2.27, width: 3.00},
	})})
	res = r.Evaluate(tooNarrow, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Número da NFS-e") || !strings.Contains(res.Evidence, "tamanho mínimo") {
		t.Errorf("evidência sem largura mínima: %s", res.Evidence)
	}

	tooShort := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Número da NFS-e": {x: 0.30, yTop: 2.27, height: 0.30},
	})})
	res = r.Evaluate(tooShort, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Número da NFS-e") || !strings.Contains(res.Evidence, "tamanho mínimo") {
		t.Errorf("evidência sem altura mínima: %s", res.Evidence)
	}

	noBox := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Número da NFS-e": {noBox: true},
	})})
	res = r.Evaluate(noBox, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Número da NFS-e") || !strings.Contains(res.Evidence, "caixa") {
		t.Errorf("evidência sem caixa ausente: %s", res.Evidence)
	}

	missing := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Finalidade": {remove: true},
	})})
	res = r.Evaluate(missing, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Finalidade") || !strings.Contains(res.Evidence, "não encontrado") {
		t.Errorf("evidência sem campo ausente: %s", res.Evidence)
	}

	smallQR := buildTestDoc(t, testPage{content: identificationContent(nil)})
	smallQR.Pages[0].Images = append(smallQR.Pages[0].Images, pdf.Image{
		Name:   "QR",
		X:      qrPosXCm * ptPerCm,
		Y:      842 - qrPosYCm*ptPerCm - 1.0*ptPerCm,
		Width:  1.0 * ptPerCm,
		Height: 1.0 * ptPerCm,
	})
	res = r.Evaluate(smallQR, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "mínimo") {
		t.Errorf("evidência sem tamanho mínimo: %s", res.Evidence)
	}
}

func TestR018MutatedFixtureDetected(t *testing.T) {
	r := ruleByID(t, "R-018")
	data, err := os.ReadFile("../../fixtures/mutado_r018.pdf")
	if err != nil {
		t.Fatalf("lendo fixture mutado_r018.pdf: %v", err)
	}
	doc, err := pdf.Parse(data)
	if err != nil {
		t.Fatalf("interpretando fixture mutado_r018.pdf: %v", err)
	}
	res := r.Evaluate(doc, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Número da NFS-e fora da posição") {
		t.Errorf("evidência sem o campo mutado horizontalmente: %s", res.Evidence)
	}
}
