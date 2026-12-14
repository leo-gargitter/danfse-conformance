package generator

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func boolPtr(v bool) *bool { return &v }

func TestClientGenerate(t *testing.T) {
	var gotMethod, gotPath, gotContentType, gotAccept, gotSTC, gotCanhoto string
	var gotBody []byte
	const wantPDF = "%PDF-1.7\nconteudo"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		gotAccept = r.Header.Get("Accept")
		gotSTC = r.URL.Query().Get("stc")
		gotCanhoto = r.URL.Query().Get("canhoto")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = io.WriteString(w, wantPDF)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL + "/prefixo/?ignorado=1")
	if err != nil {
		t.Fatal(err)
	}
	xmlData := []byte("<NFSe/>")
	pdf, err := client.Generate(context.Background(), xmlData, Options{STC: "1", Canhoto: boolPtr(false)})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if string(pdf) != wantPDF {
		t.Errorf("PDF = %q, esperado %q", pdf, wantPDF)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("método = %s", gotMethod)
	}
	if gotPath != "/prefixo/api/danfse" {
		t.Errorf("path = %s", gotPath)
	}
	if gotContentType != "application/xml" {
		t.Errorf("content-type = %s", gotContentType)
	}
	if gotAccept != "application/pdf" {
		t.Errorf("accept = %s", gotAccept)
	}
	if gotSTC != "1" || gotCanhoto != "false" {
		t.Errorf("query = stc=%q canhoto=%q", gotSTC, gotCanhoto)
	}
	if !bytes.Equal(gotBody, xmlData) {
		t.Errorf("corpo = %q", gotBody)
	}
}

func TestClientOmitDefaultOptions(t *testing.T) {
	var rawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		_, _ = io.WriteString(w, "%PDF-1.7")
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Generate(context.Background(), []byte("<NFSe/>"), Options{}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if rawQuery != "" {
		t.Errorf("query inesperada: %q", rawQuery)
	}
}

func TestClientReturnsServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "XML inválido", http.StatusBadRequest)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Generate(context.Background(), []byte("<NFSe/>"), Options{})
	if err == nil {
		t.Fatal("esperado erro")
	}
	if !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "XML inválido") {
		t.Errorf("erro sem status/detalhe: %v", err)
	}
}

func TestClientRejectsInvalidInput(t *testing.T) {
	client, err := NewClient("http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Generate(context.Background(), []byte("<NFSe/>"), Options{STC: "9"}); err == nil {
		t.Error("esperado erro para stc inválido")
	}
	if _, err := client.Generate(context.Background(), []byte("  "), Options{}); err == nil {
		t.Error("esperado erro para XML vazio")
	}
	if _, err := NewClient("ftp://example.com"); err == nil {
		t.Error("esperado erro para esquema inválido")
	}
}

func TestNewChoosesMode(t *testing.T) {
	if _, err := New("http://127.0.0.1:8080"); err != nil {
		t.Fatalf("New HTTP: %v", err)
	}
	if _, err := New("/usr/local/bin/gerador"); err != nil {
		t.Fatalf("New subprocesso: %v", err)
	}
	if _, err := New("  "); err == nil {
		t.Error("esperado erro para alvo vazio")
	}
}

func TestSubprocessGenerate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gerador")
	if err := os.WriteFile(path, []byte("#!/bin/sh\ncat >/dev/null\nprintf '%s|%s' \"$DANFSE_STC\" \"$DANFSE_CANHOTO\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := NewSubprocess(path)
	got, err := sub.Generate(context.Background(), []byte("<NFSe/>"), Options{STC: "2", Canhoto: boolPtr(false)})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if string(got) != "2|false" {
		t.Errorf("saída = %q", got)
	}
}

func TestSubprocessStdinAndError(t *testing.T) {
	dir := t.TempDir()
	okPath := filepath.Join(dir, "ok")
	if err := os.WriteFile(okPath, []byte("#!/bin/sh\ncat\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := NewSubprocess(okPath).Generate(context.Background(), []byte("<NFSe>abc</NFSe>"), Options{})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if string(got) != "<NFSe>abc</NFSe>" {
		t.Errorf("stdout = %q", got)
	}

	failPath := filepath.Join(dir, "fail")
	if err := os.WriteFile(failPath, []byte("#!/bin/sh\necho 'falha simulada' >&2\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = NewSubprocess(failPath).Generate(context.Background(), []byte("<NFSe/>"), Options{})
	if err == nil || !strings.Contains(err.Error(), "falha simulada") {
		t.Errorf("erro inesperado: %v", err)
	}
}

func TestFixtureHomologacao(t *testing.T) {
	path := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root struct {
		XMLName xml.Name
		Versao  string `xml:"versao,attr"`
		Inf     struct {
			ID  string `xml:"Id,attr"`
			DPS struct {
				InfDPS struct {
					TpAmb string `xml:"tpAmb"`
					Toma  struct {
						CNPJ string `xml:"CNPJ"`
					} `xml:"toma"`
					IndDest string `xml:"indDest"`
					Dest    *struct {
						CNPJ string `xml:"CNPJ"`
					} `xml:"dest"`
					Interm struct {
						CNPJ string `xml:"CNPJ"`
					} `xml:"interm"`
					IBSCBS struct {
						IndDest *string   `xml:"indDest"`
						Dest    *struct{} `xml:"dest"`
					} `xml:"IBSCBS"`
				} `xml:"infDPS"`
			} `xml:"DPS"`
		} `xml:"infNFSe"`
	}
	if err := xml.Unmarshal(data, &root); err != nil {
		t.Fatalf("fixture não é XML válido: %v", err)
	}
	if root.XMLName.Local != "NFSe" || root.Versao != "1.01" {
		t.Errorf("raiz inesperada: %q versao=%q", root.XMLName.Local, root.Versao)
	}
	if root.Inf.DPS.InfDPS.TpAmb != "2" {
		t.Errorf("tpAmb = %q, esperado 2 (homologação)", root.Inf.DPS.InfDPS.TpAmb)
	}
	digits := 0
	for _, r := range root.Inf.ID {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	if digits != 50 {
		t.Errorf("Id com %d dígitos, esperado 50: %s", digits, root.Inf.ID)
	}
	dps := root.Inf.DPS.InfDPS
	if dps.IndDest != "1" {
		t.Errorf("indDest = %q, esperado 1 com destinatário diferente do tomador", dps.IndDest)
	}
	if dps.Dest == nil {
		t.Fatal("fixture sem grupo dest na raiz de infDPS")
	}
	if dps.Dest.CNPJ == dps.Toma.CNPJ {
		t.Errorf("dest.CNPJ = %q, deve diferir do tomador", dps.Dest.CNPJ)
	}
	if dps.IBSCBS.IndDest != nil || dps.IBSCBS.Dest != nil {
		t.Error("indDest/dest não devem ficar dentro de IBSCBS no leiaute vigente")
	}

	text := string(data)
	for _, tag := range []string{
		"<emit>", "<toma>", "<indDest>1</indDest>", "<dest>", "<interm>", "<serv>",
		"<tribMun>", "<tribFed>", "<IBSCBS>", "<valores>",
	} {
		if !strings.Contains(text, tag) {
			t.Errorf("fixture sem bloco %s", tag)
		}
	}
	idxToma := strings.Index(text, "<toma>")
	idxIndDest := strings.Index(text, "<indDest>")
	idxDest := strings.Index(text, "<dest>")
	idxInterm := strings.Index(text, "<interm>")
	if !(idxToma < idxIndDest && idxIndDest < idxDest && idxDest < idxInterm) {
		t.Error("ordem esperada em infDPS: toma, indDest, dest, interm")
	}
}
