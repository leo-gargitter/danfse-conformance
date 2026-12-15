package rules

import (
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
)

// O DANFSe Padrão também tem o bloco "TRIBUTAÇÃO FEDERAL (EXCETO CBS)" (NT 2.1.9).
// Ele não pode ser usado como marcador do DANFSe Especial, senão todo documento
// padrão cai no perfil do Anexo II e falha as regras.
func TestIsEspecialPDFIgnoraTributacaoFederalDoPadrao(t *testing.T) {
	doc := &pdf.Document{Pages: []pdf.Page{{
		MediaBox: pdf.MediaBox{X0: 0, Y0: 0, X1: 595, Y1: 842},
		TextRuns: []pdf.TextRun{
			{Text: "DANFSe v2.1", Size: 9},
			{Text: "Documento Auxiliar da NFS-e", Size: 9},
			{Text: "TRIBUTAÇÃO FEDERAL (EXCETO CBS)", Size: 7},
			{Text: "TRIBUTAÇÃO MUNICIPAL (ISSQN)", Size: 7},
		},
	}}}
	if isEspecialPDF(doc) {
		t.Fatal("DANFSe Padrão classificado como Especial por causa do bloco de tributação federal")
	}
}

func TestIsEspecialPDFReconheceMarcadorDoEspecial(t *testing.T) {
	doc := &pdf.Document{Pages: []pdf.Page{{
		MediaBox: pdf.MediaBox{X0: 0, Y0: 0, X1: 595, Y1: 842},
		TextRuns: []pdf.TextRun{
			{Text: "DANFSe Especial", Size: 9},
			{Text: "OPERAÇÃO / FORNECIMENTO", Size: 7},
		},
	}}}
	if !isEspecialPDF(doc) {
		t.Fatal("DANFSe Especial não foi reconhecido pelos marcadores da seção 3")
	}
}
