package main

import (
	"bytes"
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
	if !strings.Contains(out.String(), "FAIL") || strings.Contains(out.String(), "SKIP R-") {
		t.Errorf("saída inesperada:\n%s", out.String())
	}
}
