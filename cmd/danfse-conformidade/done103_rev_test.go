package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestDONE103RevCLICheckPDFModeBothVersions(t *testing.T) {
	cases := []struct {
		nt      string
		pdf     string
		xml     string
		wantHdr string
	}{
		{"1.02", "cabecalho_nt102.pdf", "homologacao_nt102.xml", "DANFSe v2.0"},
		{"1.03", "cabecalho_nt103.pdf", "homologacao_nt103.xml", "DANFSe v2.1"},
	}
	for _, tc := range cases {
		pdfPath := filepath.Join("..", "..", "fixtures", tc.pdf)
		xmlPath := filepath.Join("..", "..", "fixtures", tc.xml)
		var out, errBuf bytes.Buffer
		code := run([]string{"check", "--xml", xmlPath, "--pdf", pdfPath, "--nt", tc.nt, "--json"}, &out, &errBuf)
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
		if len(rep.Results) != 18 {
			t.Errorf("nt %s: %d resultados, esperado 18", tc.nt, len(rep.Results))
		}
		r006 := resultByID(t, rep, "R-006")
		if r006.Status != report.StatusPass {
			t.Errorf("nt %s: R-006 = %s (%s)", tc.nt, r006.Status, r006.Evidence)
		}
		if !strings.Contains(r006.Description, tc.wantHdr) {
			t.Errorf("nt %s: descrição de R-006 sem %q: %s", tc.nt, tc.wantHdr, r006.Description)
		}
		if rep.Generator == "" || !strings.HasPrefix(rep.Generator, "arquivo: ") {
			t.Errorf("nt %s: origem do PDF = %q, esperado prefixo arquivo: ", tc.nt, rep.Generator)
		}
	}
}

func TestDONE103RevCLICrossProfilePDFFails(t *testing.T) {
	cases := []struct {
		nt      string
		pdf     string
		xml     string
		wantHdr string
	}{
		{"1.03", "cabecalho_nt102.pdf", "homologacao_nt103.xml", "DANFSe v2.1"},
		{"1.02", "cabecalho_nt103.pdf", "homologacao_nt102.xml", "DANFSe v2.0"},
	}
	for _, tc := range cases {
		pdfPath := filepath.Join("..", "..", "fixtures", tc.pdf)
		xmlPath := filepath.Join("..", "..", "fixtures", tc.xml)
		var out, errBuf bytes.Buffer
		code := run([]string{"check", "--xml", xmlPath, "--pdf", pdfPath, "--nt", tc.nt, "--json"}, &out, &errBuf)
		if code != 1 {
			t.Fatalf("nt %s: código = %d, stderr = %s", tc.nt, code, errBuf.String())
		}
		var rep report.Report
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("nt %s: JSON inválido: %v", tc.nt, err)
		}
		if rep.NT != tc.nt {
			t.Errorf("nt %s: relatório declarou nt = %q", tc.nt, rep.NT)
		}
		r006 := resultByID(t, rep, "R-006")
		if r006.Status != report.StatusFail {
			t.Errorf("nt %s: R-006 = %s, esperado FAIL", tc.nt, r006.Status)
		}
		if !strings.Contains(r006.Evidence, tc.wantHdr) {
			t.Errorf("nt %s: evidência sem %q: %s", tc.nt, tc.wantHdr, r006.Evidence)
		}
	}
}

func TestDONE103RevCLIRulesListsBothProfiles(t *testing.T) {
	for _, nt := range []string{"1.02", "1.03"} {
		var out, errBuf bytes.Buffer
		code := run([]string{"rules", "--nt", nt, "--json"}, &out, &errBuf)
		if code != 0 {
			t.Fatalf("nt %s: código = %d, stderr = %s", nt, code, errBuf.String())
		}
		var rep report.Report
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("nt %s: JSON inválido: %v", nt, err)
		}
		if rep.NT != nt {
			t.Errorf("nt %s: relatório declarou nt = %q", nt, rep.NT)
		}
		if len(rep.Results) != 18 {
			t.Errorf("nt %s: %d regras, esperado 18", nt, len(rep.Results))
		}
		for i, res := range rep.Results {
			if res.ID == "" || res.Section == "" || res.Description == "" {
				t.Errorf("nt %s: regra %d incompleta: %+v", nt, i, res)
			}
			if res.Status != report.StatusSkip {
				t.Errorf("nt %s: regra %s status = %s, esperado SKIP", nt, res.ID, res.Status)
			}
		}
		r006 := resultByID(t, rep, "R-006")
		wantHdr := "DANFSe v2.0"
		if nt == "1.03" {
			wantHdr = "DANFSe v2.1"
		}
		if !strings.Contains(r006.Description, wantHdr) {
			t.Errorf("nt %s: descrição de R-006 sem %q: %s", nt, wantHdr, r006.Description)
		}
	}
}
