package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func sampleReport() *Report {
	r := New("nota.xml", "http://127.0.0.1:8080")
	r.Add(RuleResult{ID: "R-001", Section: "2.2", Severity: SeverityError, Description: "uma página", Status: StatusPass})
	r.Add(RuleResult{ID: "R-002", Section: "2.2.1", Severity: SeverityError, Description: "A4", Status: StatusFail, Evidence: "página 500x700"})
	r.Add(RuleResult{ID: "R-003", Section: "2.2.2", Severity: SeverityWarn, Description: "margens", Status: StatusSkip})
	return r
}

func TestJSONSchema(t *testing.T) {
	r := sampleReport()
	var buf bytes.Buffer
	if err := r.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["schema_version"] != SchemaVersion {
		t.Fatalf("schema_version = %v", got["schema_version"])
	}
	for _, key := range []string{"generated_at", "xml", "generator", "summary", "results"} {
		if _, ok := got[key]; !ok {
			t.Errorf("campo %q ausente no JSON", key)
		}
	}
	summary := got["summary"].(map[string]any)
	if summary["pass"] != float64(1) || summary["fail"] != float64(1) || summary["skip"] != float64(1) {
		t.Errorf("summary inesperado: %v", summary)
	}
	results := got["results"].([]any)
	if len(results) != 3 {
		t.Fatalf("results = %d", len(results))
	}
	first := results[0].(map[string]any)
	for _, key := range []string{"id", "section", "severity", "description", "status"} {
		if _, ok := first[key]; !ok {
			t.Errorf("campo %q ausente na regra", key)
		}
	}
}

func TestExitCodeAndText(t *testing.T) {
	r := sampleReport()
	var buf bytes.Buffer
	if err := r.WriteText(&buf); err != nil {
		t.Fatal(err)
	}
	text := buf.String()
	if !strings.Contains(text, "FAIL R-002") || !strings.Contains(text, "evidência: página 500x700") {
		t.Errorf("texto inesperado:\n%s", text)
	}
	if !strings.Contains(text, "resumo: 1 PASS, 1 FAIL, 1 SKIP") {
		t.Errorf("resumo ausente:\n%s", text)
	}
	if r.ExitCode() != 1 {
		t.Errorf("ExitCode com FAIL = %d", r.ExitCode())
	}

	ok := New("a.xml", "http://x")
	ok.Add(RuleResult{ID: "R-001", Status: StatusPass})
	if ok.ExitCode() != 0 {
		t.Errorf("ExitCode sem FAIL = %d", ok.ExitCode())
	}
}

func TestWriteHTML(t *testing.T) {
	r := New("nota.xml", "http://127.0.0.1:8080")
	r.NT = "1.02"
	r.ToolVersion = "0.1.0"
	r.PDFSHA256 = "abc123"
	r.XMLSHA256 = "def456"
	r.Add(RuleResult{ID: "R-001", Section: "2.2", Severity: SeverityError, Description: "uma página", Status: StatusPass})
	r.Add(RuleResult{ID: "R-002", Section: "2.2.1", Severity: SeverityError, Description: "A4", Status: StatusFail, Evidence: `<script>alert("x")</script>`})
	r.Add(RuleResult{ID: "R-003", Section: "2.2.2", Severity: SeverityWarn, Description: "margens", Status: StatusSkip})

	var buf bytes.Buffer
	if err := r.WriteHTML(&buf); err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	for _, want := range []string{
		"<!DOCTYPE html>",
		"NT aplicada</dt><dd>1.02",
		"http://127.0.0.1:8080",
		"nota.xml",
		"status-PASS", "status-FAIL", "status-SKIP",
		"danfse-conformidade 0.1.0",
		"abc123", "def456",
		"&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML sem %q", want)
		}
	}
	if strings.Contains(html, `<script>alert`) || strings.Contains(html, `<script>`) {
		t.Error("evidência não foi escapada no HTML")
	}
	for _, forbidden := range []string{`<link`, `<script src`, `src="http`, `href="http`, `@import`, "url("} {
		if strings.Contains(html, forbidden) {
			t.Errorf("HTML contém recurso externo ou tag proibida %q", forbidden)
		}
	}
}
