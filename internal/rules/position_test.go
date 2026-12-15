package rules

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformance/internal/pdf"
	"github.com/leo-gargitter/danfse-conformance/internal/report"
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
	x, yTop float64
	remove  bool
}

func identificationContent(overrides map[string]fieldOverride) string {
	var b strings.Builder
	for _, f := range identificationFields() {
		ov, hasOverride := overrides[f.name]
		if hasOverride && ov.remove {
			continue
		}
		left, top := f.left, f.top
		if hasOverride {
			left, top = ov.x, ov.yTop
		}
		x := left*ptPerCm + 3
		y := 842 - (top+f.height)*ptPerCm + 4
		fmt.Fprintf(&b, "BT /F1 7 Tf %.2f %.2f Td (%s) Tj ET\n", x, y, identificationFieldLabels[f.name])
	}
	return b.String()
}

func TestR018IdentificationFieldPositions(t *testing.T) {
	r := ruleByID(t, "R-018")

	ok := buildTestDoc(t, testPage{content: identificationContent(nil)})
	assertStatus(t, r.Evaluate(ok, nil), report.StatusPass)

	moved := buildTestDoc(t, testPage{content: identificationContent(map[string]fieldOverride{
		"Chave de Acesso da NFS-e": {x: 5.41, yTop: 2.27},
	})})
	res := r.Evaluate(moved, nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "Chave de Acesso") || !strings.Contains(res.Evidence, "fora da posição") {
		t.Errorf("evidência sem campo deslocado: %s", res.Evidence)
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
	if !strings.Contains(res.Evidence, "Chave de Acesso") {
		t.Errorf("evidência sem o campo mutado: %s", res.Evidence)
	}
}
