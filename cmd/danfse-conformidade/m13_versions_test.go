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

func serveFixturePDF(t *testing.T, name string) *httptest.Server {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/danfse" {
			http.Error(w, "requisição inesperada", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func resultByID(t *testing.T, rep report.Report, id string) report.RuleResult {
	t.Helper()
	for _, res := range rep.Results {
		if res.ID == id {
			return res
		}
	}
	t.Fatalf("relatório sem %s", id)
	return report.RuleResult{}
}

func TestM13CheckReportDeclaresNTPerVersion(t *testing.T) {
	cases := []struct {
		nt         string
		xml        string
		pdf        string
		wantHeader string
	}{
		{"1.02", "homologacao_nt102.xml", "cabecalho_nt102.pdf", "DANFSe v2.0"},
		{"1.03", "homologacao_nt103.xml", "cabecalho_nt103.pdf", "DANFSe v2.1"},
	}
	for _, tc := range cases {
		srv := serveFixturePDF(t, tc.pdf)
		xmlPath := filepath.Join("..", "..", "fixtures", tc.xml)
		reportPath := filepath.Join(t.TempDir(), "report.json")
		var out, errBuf bytes.Buffer
		code := run([]string{
			"check", "--xml", xmlPath, "--generator", srv.URL,
			"--nt", tc.nt, "--report", reportPath, "--json",
		}, &out, &errBuf)
		if code != 1 {
			t.Fatalf("nt %s: código = %d, stderr = %s", tc.nt, code, errBuf.String())
		}
		var rep report.Report
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("nt %s: JSON inválido: %v\n%s", tc.nt, err, out.String())
		}
		if rep.NT != tc.nt {
			t.Errorf("nt %s: relatório declarou nt = %q", tc.nt, rep.NT)
		}
		r006 := resultByID(t, rep, "R-006")
		if r006.Status != report.StatusPass {
			t.Errorf("nt %s: R-006 = %s (%s)", tc.nt, r006.Status, r006.Evidence)
		}
		if !strings.Contains(r006.Description, tc.wantHeader) {
			t.Errorf("nt %s: descrição de R-006 sem %q: %s", tc.nt, tc.wantHeader, r006.Description)
		}
		fileData, err := os.ReadFile(reportPath)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(fileData), `"nt": "`+tc.nt+`"`) {
			t.Errorf("nt %s: arquivo de relatório sem campo nt:\n%s", tc.nt, fileData)
		}
	}

	srv := serveFixturePDF(t, "cabecalho_nt103.pdf")
	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte(`<NFSe/>`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL, "--json"}, &out, &errBuf); code != 1 {
		t.Fatalf("default: código = %d, stderr = %s", code, errBuf.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("default: JSON inválido: %v", err)
	}
	if rep.NT != "1.03" {
		t.Errorf("default: nt = %q, esperado 1.03", rep.NT)
	}
	if r006 := resultByID(t, rep, "R-006"); r006.Status != report.StatusPass {
		t.Errorf("default: R-006 = %s (%s)", r006.Status, r006.Evidence)
	}
}

func TestM13CheckCrossProfileHeaderFails(t *testing.T) {
	srv := serveFixturePDF(t, "cabecalho_nt102.pdf")
	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "nota.xml")
	if err := os.WriteFile(xmlPath, []byte(`<NFSe/>`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL, "--nt", "1.03", "--json"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if rep.NT != "1.03" {
		t.Errorf("nt = %q, esperado 1.03", rep.NT)
	}
	r006 := resultByID(t, rep, "R-006")
	if r006.Status != report.StatusFail {
		t.Fatalf("R-006 = %s, esperado FAIL", r006.Status)
	}
	if !strings.Contains(r006.Evidence, "DANFSe v2.1") {
		t.Errorf("evidência sem expectativa do perfil 1.03: %s", r006.Evidence)
	}
}

func TestM13CheckTextOutputDeclaresNT(t *testing.T) {
	srv := serveFixturePDF(t, "cabecalho_nt102.pdf")
	xmlPath := filepath.Join("..", "..", "fixtures", "homologacao_nt102.xml")
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "--xml", xmlPath, "--generator", srv.URL, "--nt", "1.02"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "NT aplicada: 1.02") {
		t.Errorf("saída em texto não declara a NT aplicada:\n%s", out.String())
	}
}
