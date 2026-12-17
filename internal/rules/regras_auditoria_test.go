package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func docFakeRuns(runs ...pdf.TextRun) *pdf.Document {
	return &pdf.Document{Pages: []pdf.Page{{
		MediaBox: pdf.MediaBox{X0: 0, Y0: 0, X1: 595, Y1: 842},
		TextRuns: runs,
	}}}
}

// R-012: título em Arial declarada sem FontFile (só renomeada) deve falhar.
func TestCheckP12FalhaTituloArialNaoEmbutida(t *testing.T) {
	doc := docFakeRuns(pdf.TextRun{Text: "IDENTIFICAÇÃO DA NFS-E", Font: "Arial-BoldMT", Size: 7, NotEmbedded: true})
	out := checkP12(doc, nil)
	if out.Status != report.StatusFail {
		t.Fatalf("esperava FAIL para Arial sem embutimento, veio %v: %s", out.Status, out.Evidence)
	}
}

func TestCheckP12PassaTituloArialEmbutida(t *testing.T) {
	doc := docFakeRuns(pdf.TextRun{Text: "IDENTIFICAÇÃO DA NFS-E", Font: "Arial-BoldMT", Size: 7})
	if out := checkP12(doc, nil); out.Status != report.StatusPass {
		t.Fatalf("esperava PASS, veio %v: %s", out.Status, out.Evidence)
	}
}

func TestNomesInternosDeCamposImpressos(t *testing.T) {
	doc := docFakeRuns(pdf.TextRun{Text: "INF. COMPL.: vCalcAjusteBCISSQN: R$ 10,00", Font: "MSSansSerif", Size: 7})
	achados := nomesInternosDeCamposImpressos(doc)
	if len(achados) == 0 {
		t.Fatal("esperava detectar vCalcAjusteBCISSQN")
	}
	ok := docFakeRuns(pdf.TextRun{Text: "Serviço de manutenção predial", Font: "MSSansSerif", Size: 7})
	if got := nomesInternosDeCamposImpressos(ok); len(got) != 0 {
		t.Fatalf("texto normal não deveria acusar: %v", got)
	}
}
