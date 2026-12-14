package main

import (
	"bytes"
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
	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte("<NFSe/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(dir, "report.json")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", "http://127.0.0.1:8080", "--report", reportPath}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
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
}
