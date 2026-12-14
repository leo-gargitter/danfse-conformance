package runner

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformance/internal/generator"
)

type fakeGenerator struct {
	pdf     []byte
	err     error
	called  bool
	xml     []byte
	options generator.Options
}

func (f *fakeGenerator) Generate(_ context.Context, xmlData []byte, opts generator.Options) ([]byte, error) {
	f.called = true
	f.xml = append([]byte(nil), xmlData...)
	f.options = opts
	return f.pdf, f.err
}

func writeXML(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nota.xml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunGeneratesAndWritesPDF(t *testing.T) {
	xmlPath := writeXML(t, `<NFSe><infNFSe Id="NFS1"/></NFSe>`)
	outPath := filepath.Join(t.TempDir(), "danfse.pdf")
	gen := &fakeGenerator{pdf: []byte("%PDF-1.4 fake")}
	opts := generator.Options{STC: "0", Canhoto: generator.Bool(true)}

	res, err := Run(context.Background(), Config{
		XMLPath:    xmlPath,
		OutputPath: outPath,
		Generator:  gen,
		Options:    opts,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !gen.called {
		t.Fatal("gerador não foi chamado")
	}
	if string(gen.xml) != `<NFSe><infNFSe Id="NFS1"/></NFSe>` {
		t.Errorf("XML enviado = %q", gen.xml)
	}
	if gen.options.STC != "0" || gen.options.Canhoto == nil || !*gen.options.Canhoto {
		t.Errorf("opções repassadas = %+v", gen.options)
	}
	if string(res.PDF) != "%PDF-1.4 fake" || res.OutputPath != outPath {
		t.Errorf("resultado = %+v", res)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "%PDF-1.4 fake" {
		t.Errorf("PDF gravado = %q", data)
	}
}

func TestRunInvalidXMLDoesNotCallGenerator(t *testing.T) {
	xmlPath := writeXML(t, `<NFSe><infNFSe></NFSe>`)
	gen := &fakeGenerator{pdf: []byte("%PDF-1.4")}
	_, err := Run(context.Background(), Config{XMLPath: xmlPath, Generator: gen})
	if err == nil {
		t.Fatal("esperava erro de XML inválido")
	}
	if gen.called {
		t.Error("gerador não deveria ser chamado")
	}
	if !strings.Contains(err.Error(), "XML inválido") {
		t.Errorf("erro inesperado: %v", err)
	}
}

func TestRunGeneratorError(t *testing.T) {
	xmlPath := writeXML(t, `<NFSe/>`)
	gen := &fakeGenerator{err: errors.New("serviço indisponível")}
	_, err := Run(context.Background(), Config{XMLPath: xmlPath, Generator: gen})
	if err == nil || !strings.Contains(err.Error(), "serviço indisponível") {
		t.Fatalf("erro inesperado: %v", err)
	}
}

func TestRunEmptyPDF(t *testing.T) {
	xmlPath := writeXML(t, `<NFSe/>`)
	gen := &fakeGenerator{}
	if _, err := Run(context.Background(), Config{XMLPath: xmlPath, Generator: gen}); err == nil {
		t.Fatal("esperava erro para PDF vazio")
	}
}

func TestRunMissingGeneratorAndFile(t *testing.T) {
	if _, err := Run(context.Background(), Config{XMLPath: "a.xml"}); err == nil {
		t.Fatal("esperava erro sem gerador")
	}
	if _, err := Run(context.Background(), Config{Generator: &fakeGenerator{}}); err == nil {
		t.Fatal("esperava erro sem XML")
	}
	if _, err := Run(context.Background(), Config{XMLPath: "/nao/existe.xml", Generator: &fakeGenerator{}}); err == nil {
		t.Fatal("esperava erro de arquivo inexistente")
	}
}

func TestRunHomologacaoFixture(t *testing.T) {
	fixture := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	gen := &fakeGenerator{pdf: []byte("%PDF-1.4 homologacao")}
	res, err := Run(context.Background(), Config{
		XMLPath:   fixture,
		Generator: gen,
		Options:   generator.Options{STC: "0", Canhoto: generator.Bool(true)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(res.PDF) != "%PDF-1.4 homologacao" {
		t.Fatalf("PDF = %q", res.PDF)
	}
	text := string(gen.xml)
	if !strings.Contains(text, `<NFSe`) || !strings.Contains(text, `<tpAmb>2</tpAmb>`) {
		t.Error("fixture não contém NFSe em homologação")
	}
	const key = "35503081123456780001950000000000000000000000000001"
	if !strings.Contains(text, `Id="NFS`+key+`"`) {
		t.Error("fixture não contém chave de acesso de 50 dígitos")
	}
}

func TestHomologacaoFixtureStructure(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "homologacao.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Versao string `xml:"versao,attr"`
		Inf    struct {
			ID    string `xml:"Id,attr"`
			NNFSe string `xml:"nNFSe"`
			Emit  struct {
				CNPJ string `xml:"CNPJ"`
				Nome string `xml:"xNome"`
			} `xml:"emit"`
			DPS struct {
				Inf struct {
					TpAmb string `xml:"tpAmb"`
					Toma  struct {
						CNPJ string `xml:"CNPJ"`
					} `xml:"toma"`
					IBSCBS struct {
						FinNFSe string `xml:"finNFSe"`
					} `xml:"IBSCBS"`
				} `xml:"infDPS"`
			} `xml:"DPS"`
		} `xml:"infNFSe"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("fixture não é XML válido: %v", err)
	}
	if doc.Versao != "1.00" {
		t.Errorf("versao = %q", doc.Versao)
	}
	chave := strings.TrimPrefix(doc.Inf.ID, "NFS")
	if len(chave) != 50 {
		t.Errorf("chave com %d dígitos, esperado 50: %q", len(chave), chave)
	}
	for _, c := range chave {
		if c < '0' || c > '9' {
			t.Errorf("chave contém caractere não numérico: %q", chave)
			break
		}
	}
	if doc.Inf.NNFSe == "" || doc.Inf.DPS.Inf.TpAmb != "2" {
		t.Errorf("dados de identificação/homologação ausentes: %+v", doc.Inf)
	}
	if doc.Inf.Emit.CNPJ == "" || doc.Inf.Emit.Nome == "" {
		t.Errorf("emitente ausente: %+v", doc.Inf.Emit)
	}
	if doc.Inf.DPS.Inf.Toma.CNPJ == "" || doc.Inf.DPS.Inf.IBSCBS.FinNFSe == "" {
		t.Errorf("tomador ou IBSCBS ausentes no DPS")
	}
}
