package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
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

func TestVersionCommand(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}, {"-version"}} {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 0 {
			t.Fatalf("%v: código = %d, stderr = %s", args, code, errBuf.String())
		}
		if !strings.Contains(out.String(), "danfse-conformidade "+Version) {
			t.Errorf("%v: saída inesperada: %s", args, out.String())
		}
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
	pdfData, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "mutado_r018.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodPost || r.URL.Path != "/api/danfse" {
			http.Error(w, "requisição inesperada: "+r.Method+" "+r.URL.Path, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(pdfData)
	}))
	defer srv.Close()

	dir := t.TempDir()
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	reportPath := filepath.Join(dir, "report.json")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL, "--report", reportPath}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if !called {
		t.Fatal("gerador não foi chamado")
	}
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	report := string(data)
	if !strings.Contains(report, `"R-001"`) || !strings.Contains(report, `"summary"`) {
		t.Errorf("relatório inesperado:\n%s", report)
	}
	if !strings.Contains(report, `"status": "FAIL"`) || strings.Contains(report, `"status": "SKIP"`) {
		t.Errorf("relatório deveria avaliar as regras:\n%s", report)
	}
	if !strings.Contains(report, `"id": "R-018"`) || !strings.Contains(report, `"R-018"`) {
		t.Errorf("relatório deveria conter R-018:\n%s", report)
	}
	if !strings.Contains(out.String(), "FAIL R-018") {
		t.Errorf("saída deveria apontar R-018 FAIL:\n%s", out.String())
	}
}

func TestCheckMutadoSubprocessGenerator(t *testing.T) {
	pdfPath, err := filepath.Abs(filepath.Join("..", "..", "fixtures", "mutado_r018.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	generatorPath := filepath.Join(dir, "gerador-mutado.sh")
	script := "#!/bin/sh\ncat \"" + pdfPath + "\"\n"
	if err := os.WriteFile(generatorPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	reportPath := filepath.Join(dir, "mutado.json")
	var out, errBuf bytes.Buffer
	code := run([]string{
		"check", "--xml", xmlPath, "--generator", generatorPath, "--report", reportPath,
	}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, esperado 1; stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "FAIL R-018") {
		t.Errorf("saída deveria apontar R-018 FAIL:\n%s", out.String())
	}

	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var rep report.Report
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, data)
	}
	if rep.Summary.Skip != 0 {
		t.Errorf("resumo deveria avaliar todas as regras sem SKIP: %+v", rep.Summary)
	}
	var found bool
	for _, res := range rep.Results {
		if res.ID == "R-018" {
			found = true
			if res.Status != "FAIL" {
				t.Errorf("R-018 status = %q, esperado FAIL", res.Status)
			}
			if res.Evidence == "" {
				t.Error("R-018 FAIL sem evidência")
			}
		}
	}
	if !found {
		t.Error("relatório sem R-018")
	}
}

func TestCheckFlagsAndRequest(t *testing.T) {
	pdfData, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "mutado_r018.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	var gotQuery, gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotContentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(pdfData)
	}))
	defer srv.Close()

	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	var out, errBuf bytes.Buffer
	code := run([]string{
		"check", "--xml", xmlPath, "--generator", srv.URL,
		"--stc", "1", "--canhoto", "false", "--json",
	}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if gotContentType != "application/xml" {
		t.Errorf("content-type = %q", gotContentType)
	}
	if gotQuery != "canhoto=false&stc=1" {
		t.Errorf("query = %q", gotQuery)
	}
	if !strings.Contains(out.String(), `"schema_version"`) {
		t.Errorf("saída JSON inesperada:\n%s", out.String())
	}
}

func TestCheckRejectsInvalidFlags(t *testing.T) {
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	cases := [][]string{
		{"check", "--xml", xmlPath, "--generator", "http://127.0.0.1:8080", "--stc", "9"},
		{"check", "--xml", xmlPath, "--generator", "http://127.0.0.1:8080", "--canhoto", "talvez"},
	}
	for _, args := range cases {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 2 {
			t.Errorf("%v: código = %d, esperado 2; stderr = %s", args, code, errBuf.String())
		}
	}
}

func TestCheckRejectsMissingXML(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{
		"check", "--xml", filepath.Join("..", "..", "fixtures", "nao-existe.xml"),
		"--generator", "http://127.0.0.1:8080",
	}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2; stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "XML") {
		t.Errorf("stderr deveria indicar falha de leitura do XML: %s", errBuf.String())
	}
}

func TestCheckFromPDF(t *testing.T) {
	pdfPath, err := filepath.Abs(filepath.Join("..", "..", "fixtures", "mutado_r018.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	dir := t.TempDir()
	reportPath := filepath.Join(dir, "report.json")

	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--pdf", pdfPath, "--report", reportPath}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, esperado 1; stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "FAIL R-018") {
		t.Errorf("saída deveria apontar R-018 FAIL:\n%s", out.String())
	}
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var rep report.Report
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, data)
	}
	if rep.SchemaVersion != report.SchemaVersion {
		t.Errorf("schema_version = %q, esperado %q", rep.SchemaVersion, report.SchemaVersion)
	}
	wantSource := "arquivo: " + pdfPath
	if rep.Generator != wantSource {
		t.Errorf("generator = %q, esperado %q", rep.Generator, wantSource)
	}
	if rep.Summary.Skip != 0 {
		t.Errorf("resumo deveria avaliar todas as regras sem SKIP: %+v", rep.Summary)
	}
}

func TestCheckPDFMissing(t *testing.T) {
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	missing := filepath.Join(t.TempDir(), "nao-existe.pdf")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--pdf", missing}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2; stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "PDF") {
		t.Errorf("stderr deveria indicar falha de leitura do PDF: %s", errBuf.String())
	}
}

func TestCheckRequiresOrigemDoPDF(t *testing.T) {
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2; stderr = %s", code, errBuf.String())
	}
	msg := errBuf.String()
	if !strings.Contains(msg, "--generator") || !strings.Contains(msg, "--pdf") {
		t.Errorf("stderr deveria explicar as duas formas: %s", msg)
	}
}

func TestCheckRejectsPDFAndGenerator(t *testing.T) {
	pdfPath := filepath.Join("..", "..", "fixtures", "mutado_r018.pdf")
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	var out, errBuf bytes.Buffer
	code := run([]string{
		"check", "--xml", xmlPath, "--pdf", pdfPath, "--generator", "http://127.0.0.1:8080",
	}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2; stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "mutuamente exclusivos") {
		t.Errorf("stderr deveria indicar ambiguidade: %s", errBuf.String())
	}
}

func TestCheckInvalidPDF(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("não é um pdf"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte("<NFSe/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL, "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, esperado 1 (stderr: %s)", code, errBuf.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out.String())
	}
	if rep.Summary.Fail != 18 || rep.Summary.Pass != 0 {
		t.Errorf("resumo inesperado: %+v", rep.Summary)
	}
	for _, res := range rep.Results {
		if !strings.Contains(res.Evidence, "interpretar o PDF") {
			t.Errorf("evidência inesperada para %s: %s", res.ID, res.Evidence)
		}
	}
}

func TestCheckGeneratorFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "falhou", http.StatusInternalServerError)
	}))
	defer srv.Close()

	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte("<NFSe/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL}, &out, &errBuf); code != 2 {
		t.Fatalf("código = %d, esperado 2 (stderr: %s)", code, errBuf.String())
	}
}

func TestCheckNTProfileDefaultAnd102(t *testing.T) {
	pdfData, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "mutado_r018.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(pdfData)
	}))
	defer srv.Close()
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"default", []string{"check", "--xml", xmlPath, "--generator", srv.URL, "--json"}, "1.03"},
		{"102", []string{"check", "--xml", xmlPath, "--generator", srv.URL, "--json", "--nt", "1.02"}, "1.02"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			_ = run(tc.args, &out, &errBuf)
			var rep report.Report
			if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
				t.Fatalf("JSON inválido: %v\n%s", err, out.String())
			}
			if rep.NT != tc.want {
				t.Errorf("nt = %q, esperado %q", rep.NT, tc.want)
			}
		})
	}
}

func TestCheckRejectsInvalidNT(t *testing.T) {
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	var out, errBuf bytes.Buffer
	code := run([]string{
		"check", "--xml", xmlPath, "--generator", "http://127.0.0.1:8080", "--nt", "2.0",
	}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2", code)
	}
	if !strings.Contains(errBuf.String(), "--nt") && !strings.Contains(errBuf.String(), "1.02") {
		t.Errorf("stderr sem orientação de versão: %s", errBuf.String())
	}
}

func TestRulesNTProfile(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"rules", "--nt", "1.02"}, &out, &errBuf); code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "DANFSe v2.0") {
		t.Errorf("catálogo 1.02 sem DANFSe v2.0:\n%s", out.String())
	}
}

func TestCheckWritesHTML(t *testing.T) {
	pdfPath, err := filepath.Abs(filepath.Join("..", "..", "fixtures", "mutado_r018.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "rel.html")
	reportPath := filepath.Join(dir, "rel.json")

	var out, errBuf bytes.Buffer
	code := run([]string{
		"check", "--xml", xmlPath, "--pdf", pdfPath, "--nt", "1.02",
		"--html", htmlPath, "--report", reportPath,
	}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, esperado 1; stderr = %s", code, errBuf.String())
	}
	if _, err := os.Stat(reportPath); err != nil {
		t.Errorf("relatório JSON não gravado: %v", err)
	}
	if !strings.Contains(out.String(), "FAIL R-018") {
		t.Errorf("saída texto inesperada:\n%s", out.String())
	}
	data, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{
		"<!DOCTYPE html>", "NT aplicada</dt><dd>1.02", "FAIL", "R-018",
		"danfse-conformidade " + Version,
		sha256Hex(mustReadFile(t, pdfPath)),
		sha256Hex(mustReadFile(t, xmlPath)),
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML sem %q", want)
		}
	}
}

func TestCheckHTMLWriteFailure(t *testing.T) {
	pdfPath := filepath.Join("..", "..", "fixtures", "mutado_r018.pdf")
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao.xml")
	htmlPath := filepath.Join(t.TempDir(), "pasta-inexistente", "rel.html")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--pdf", pdfPath, "--html", htmlPath}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2; stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "HTML") {
		t.Errorf("stderr deveria indicar falha no HTML: %s", errBuf.String())
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
