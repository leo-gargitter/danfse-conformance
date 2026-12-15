package rules

import (
	"strings"
	"testing"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

func headerDoc(t *testing.T, header string) *pdf.Document {
	t.Helper()
	res := fontResource("ABCDEF+Arial-BoldMT")
	content := strings.Join([]string{
		"BT /F1 9 Tf 20 810 Td (" + header + ") Tj ET",
		"BT /F1 9 Tf 20 798 Td (Documento Auxiliar da NFS-e) Tj ET",
	}, "\n")
	return buildTestDoc(t, testPage{resources: res, content: content})
}

func ruleForVersion(t *testing.T, v Version, id string) Rule {
	t.Helper()
	for _, r := range CatalogFor(v) {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("regra %s não encontrada no perfil %s", id, v)
	return Rule{}
}

func TestParseVersionM10(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Version
	}{
		{"1.02", Version102},
		{"1.03", Version103},
	} {
		got, err := ParseVersion(tc.in)
		if err != nil {
			t.Fatalf("ParseVersion(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("ParseVersion(%q) = %q, esperado %q", tc.in, got, tc.want)
		}
	}
	for _, bad := range []string{"", "2.0", "1.04", "1,03"} {
		if _, err := ParseVersion(bad); err == nil {
			t.Errorf("ParseVersion(%q) deveria falhar", bad)
		}
	}
}

func TestM10DefaultVersionIs103(t *testing.T) {
	if DefaultVersion != Version103 {
		t.Fatalf("DefaultVersion = %q, esperado 1.03", DefaultVersion)
	}
	r := ruleByID(t, "R-006")
	if !strings.Contains(r.Description, "DANFSe v2.1") {
		t.Errorf("descrição padrão de R-006 sem DANFSe v2.1: %s", r.Description)
	}
	assertStatus(t, r.Evaluate(headerDoc(t, "DANFSe v2.1"), nil), report.StatusPass)
	assertStatus(t, r.Evaluate(headerDoc(t, "DANFSe v2.0"), nil), report.StatusFail)
}

func TestM10Version102HeaderV20(t *testing.T) {
	r := ruleForVersion(t, Version102, "R-006")
	if !strings.Contains(r.Description, "DANFSe v2.0") {
		t.Errorf("descrição de R-006 em 1.02 sem DANFSe v2.0: %s", r.Description)
	}
	assertStatus(t, r.Evaluate(headerDoc(t, "DANFSe v2.0"), nil), report.StatusPass)
	res := r.Evaluate(headerDoc(t, "DANFSe v2.1"), nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "DANFSe v2.0") {
		t.Errorf("evidência de R-006 em 1.02 sem o texto esperado: %s", res.Evidence)
	}
}

func TestM10Version103HeaderV21(t *testing.T) {
	r := ruleForVersion(t, Version103, "R-006")
	if !strings.Contains(r.Description, "DANFSe v2.1") {
		t.Errorf("descrição de R-006 em 1.03 sem DANFSe v2.1: %s", r.Description)
	}
	assertStatus(t, r.Evaluate(headerDoc(t, "DANFSe v2.1"), nil), report.StatusPass)
	res := r.Evaluate(headerDoc(t, "DANFSe v2.0"), nil)
	assertStatus(t, res, report.StatusFail)
	if !strings.Contains(res.Evidence, "DANFSe v2.1") {
		t.Errorf("evidência de R-006 em 1.03 sem o texto esperado: %s", res.Evidence)
	}
}

func TestM10CatalogForKeepsRuleSet(t *testing.T) {
	for _, v := range []Version{Version102, Version103} {
		catalog := CatalogFor(v)
		if len(catalog) != 18 {
			t.Errorf("perfil %s tem %d regras, esperado 18", v, len(catalog))
		}
		for i, r := range catalog {
			want := i + 1
			if r.ID != "R-"+pad3(want) {
				t.Errorf("perfil %s regra %d = %s", v, i, r.ID)
			}
		}
	}
}

func pad3(n int) string {
	if n < 10 {
		return "00" + strings.TrimSpace(string(rune('0'+n)))
	}
	if n < 100 {
		return "0" + string(rune('0'+n/10)) + string(rune('0'+n%10))
	}
	return string(rune('0'+n/100)) + string(rune('0'+(n/10)%10)) + string(rune('0'+n%10))
}
