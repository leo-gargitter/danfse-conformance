package fixtures_test

import (
	"encoding/xml"
	"os"
	"strings"
	"testing"
)

func TestHomologacaoFixture(t *testing.T) {
	data, err := os.ReadFile("homologacao.xml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		XMLName xml.Name `xml:"NFSe"`
		Inf     struct {
			ID  string `xml:"Id,attr"`
			DPS struct {
				Inf struct {
					TpAmb int `xml:"tpAmb"`
				} `xml:"infDPS"`
			} `xml:"DPS"`
		} `xml:"infNFSe"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("fixture não é XML válido: %v", err)
	}
	if doc.XMLName.Local != "NFSe" {
		t.Fatalf("elemento raiz = %q", doc.XMLName.Local)
	}
	chave := strings.TrimPrefix(doc.Inf.ID, "NFS")
	if doc.Inf.ID != "NFS"+chave || len(chave) != 50 {
		t.Errorf("Id da NFS-e não contém chave de 50 dígitos: %q", doc.Inf.ID)
	}
	for _, r := range chave {
		if r < '0' || r > '9' {
			t.Fatalf("chave contém caractere não numérico: %q", chave)
		}
	}
	if doc.Inf.DPS.Inf.TpAmb != 2 {
		t.Errorf("tpAmb = %d, esperado 2 (homologação)", doc.Inf.DPS.Inf.TpAmb)
	}
}
