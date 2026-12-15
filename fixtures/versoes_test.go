package fixtures_test

import (
	"encoding/xml"
	"os"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
)

type xmlFixture struct {
	XMLName xml.Name `xml:"NFSe"`
	Inf     struct {
		ID  string `xml:"Id,attr"`
		DPS struct {
			Inf struct {
				TpAmb int `xml:"tpAmb"`
				Prest struct {
					RegTrib struct {
						OpSimpNac int `xml:"opSimpNac"`
					} `xml:"regTrib"`
				} `xml:"prest"`
			} `xml:"infDPS"`
		} `xml:"DPS"`
	} `xml:"infNFSe"`
}

func loadXMLFixture(t *testing.T, name string) (xmlFixture, string) {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("lendo %s: %v", name, err)
	}
	var doc xmlFixture
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s não é XML válido: %v", name, err)
	}
	return doc, string(data)
}

func TestFixtureXMLPorVersao(t *testing.T) {
	cases := []struct {
		file    string
		opSimp  int
		simples bool
	}{
		{"homologacao_nt102.xml", 1, false},
		{"homologacao_nt103.xml", 2, true},
	}
	for _, tc := range cases {
		doc, raw := loadXMLFixture(t, tc.file)
		if doc.XMLName.Local != "NFSe" {
			t.Errorf("%s: raiz = %q", tc.file, doc.XMLName.Local)
		}
		chave := strings.TrimPrefix(doc.Inf.ID, "NFS")
		if doc.Inf.ID != "NFS"+chave || len(chave) != 50 {
			t.Errorf("%s: Id sem chave de 50 dígitos: %q", tc.file, doc.Inf.ID)
		}
		if doc.Inf.DPS.Inf.TpAmb != 2 {
			t.Errorf("%s: tpAmb = %d, esperado 2", tc.file, doc.Inf.DPS.Inf.TpAmb)
		}
		if got := doc.Inf.DPS.Inf.Prest.RegTrib.OpSimpNac; got != tc.opSimp {
			t.Errorf("%s: opSimpNac = %d, esperado %d", tc.file, got, tc.opSimp)
		}
		for _, tag := range []string{"vReceitaBrutaSN", "pIBSSN", "vIBSSN", "pCBSSN", "vCBSSN"} {
			has := strings.Contains(raw, "<"+tag+">")
			if has != tc.simples {
				t.Errorf("%s: tag %s presente=%v, esperado %v", tc.file, tag, has, tc.simples)
			}
		}
	}
}

func TestFixtureCabecalhoPDFPorVersao(t *testing.T) {
	cases := []struct {
		file   string
		header string
	}{
		{"cabecalho_nt102.pdf", "DANFSe v2.0"},
		{"cabecalho_nt103.pdf", "DANFSe v2.1"},
	}
	for _, tc := range cases {
		data, err := os.ReadFile(tc.file)
		if err != nil {
			t.Fatalf("lendo %s: %v", tc.file, err)
		}
		doc, err := pdf.Parse(data)
		if err != nil {
			t.Fatalf("%s: PDF inválido: %v", tc.file, err)
		}
		if len(doc.Pages) != 1 {
			t.Fatalf("%s: %d páginas, esperado 1", tc.file, len(doc.Pages))
		}
		found := false
		for _, run := range doc.Pages[0].TextRuns {
			if strings.Contains(run.Text, tc.header) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s não contém %q", tc.file, tc.header)
		}
	}
}
