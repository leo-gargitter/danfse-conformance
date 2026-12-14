package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRulesCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"rules"}, &out, &errBuf); code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "R-001") || !strings.Contains(out.String(), "R-018") {
		t.Errorf("saída sem regras:\n%s", out.String())
	}
}

func TestRulesCommandJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"rules", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), `"schema_version"`) || !strings.Contains(out.String(), `"R-018"`) {
		t.Errorf("JSON inesperado:\n%s", out.String())
	}
}

func TestCheckRequiresFlags(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"check"}, &out, &errBuf); code != 2 {
		t.Fatalf("código = %d, esperado 2", code)
	}
	if !strings.Contains(errBuf.String(), "--xml") {
		t.Errorf("stderr = %s", errBuf.String())
	}
}

func TestCheckWritesReport(t *testing.T) {
	var gotPath, gotMethod, gotCT, gotSTC, gotCanhoto, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotCT = r.Header.Get("Content-Type")
		gotSTC = r.URL.Query().Get("stc")
		gotCanhoto = r.URL.Query().Get("canhoto")
		gotBody = string(body)
		_, _ = w.Write([]byte("%PDF-1.4 fake"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte("<NFSe/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(dir, "report.json")
	pdfPath := filepath.Join(dir, "danfse.pdf")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL, "--report", reportPath, "--pdf", pdfPath}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if gotMethod != http.MethodPost || gotPath != "/api/danfse" || gotCT != "application/xml" {
		t.Errorf("requisição inesperada: method=%s path=%s ct=%s", gotMethod, gotPath, gotCT)
	}
	if gotSTC != "0" || gotCanhoto != "true" || gotBody != "<NFSe/>" {
		t.Errorf("parâmetros inesperados: stc=%s canhoto=%s body=%s", gotSTC, gotCanhoto, gotBody)
	}
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"R-001"`) || !strings.Contains(string(data), `"summary"`) {
		t.Errorf("relatório inesperado:\n%s", data)
	}
	if !strings.Contains(out.String(), "18 SKIP") {
		t.Errorf("saída inesperada:\n%s", out.String())
	}
	pdfData, err := os.ReadFile(pdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(pdfData) != "%PDF-1.4 fake" {
		t.Errorf("PDF salvo = %q", pdfData)
	}
}

func TestCheckGeneratorHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "XML recusado", http.StatusBadRequest)
	}))
	defer srv.Close()

	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte("<NFSe/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL}, &out, &errBuf)
	if code == 0 {
		t.Fatalf("código = 0, esperado falha; stderr = %s", errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "400") {
		t.Errorf("stderr = %s", errBuf.String())
	}
}

func TestCheckSubprocessGenerator(t *testing.T) {
	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte("<NFSe/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "gerador.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ncat >/dev/null\nprintf '%%PDF-1.4 sub'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	pdfPath := filepath.Join(dir, "out.pdf")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator-cmd", script, "--pdf", pdfPath}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	data, err := os.ReadFile(pdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "%PDF-1.4 sub" {
		t.Errorf("PDF = %q", data)
	}
}
