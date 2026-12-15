package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func TestM10RulesDefaultProfileIs103(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"rules", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out.String())
	}
	if rep.NT != "1.03" {
		t.Errorf("nt padrão = %q, esperado 1.03", rep.NT)
	}
	found := false
	for _, r := range rep.Results {
		if r.ID == "R-006" {
			found = true
			if !strings.Contains(r.Description, "DANFSe v2.1") {
				t.Errorf("descrição de R-006 no perfil padrão sem DANFSe v2.1: %s", r.Description)
			}
		}
	}
	if !found {
		t.Fatal("R-006 ausente do catálogo padrão")
	}
}

func TestM10RulesJSONProfile102(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"rules", "--json", "--nt", "1.02"}, &out, &errBuf); code != 0 {
		t.Fatalf("código = %d, stderr = %s", code, errBuf.String())
	}
	var rep report.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out.String())
	}
	if rep.NT != "1.02" {
		t.Errorf("nt = %q, esperado 1.02", rep.NT)
	}
	for _, r := range rep.Results {
		if r.ID == "R-006" && !strings.Contains(r.Description, "DANFSe v2.0") {
			t.Errorf("descrição de R-006 em 1.02 sem DANFSe v2.0: %s", r.Description)
		}
	}
}

func TestM10RulesRejectsInvalidNT(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"rules", "--nt", "2.0"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("código = %d, esperado 2", code)
	}
	if !strings.Contains(errBuf.String(), "1.02") || !strings.Contains(errBuf.String(), "1.03") {
		t.Errorf("stderr sem orientação de versão: %s", errBuf.String())
	}
}

func TestM10CheckTextDeclaresNT(t *testing.T) {
	xmlPath := "../../fixtures/homologacao.xml"
	rep := report.New(xmlPath, "local")
	rep.NT = "1.03"
	var out bytes.Buffer
	if err := rep.WriteText(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "NT aplicada: 1.03") {
		t.Errorf("relatório em texto não declara a NT:\n%s", out.String())
	}
}
