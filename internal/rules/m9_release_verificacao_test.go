package rules

import (
	"strings"
	"testing"
)

func TestREADMEAndTaskfileCoverReleaseVerification(t *testing.T) {
	readme := mustReadFile(t, "../../README.md")
	if !strings.Contains(readme, "docs/verificacao.md") {
		t.Error("README.md não referencia docs/verificacao.md")
	}
	if !strings.Contains(readme, "docs/release-v0.1.0.md") {
		t.Error("README.md não referencia docs/release-v0.1.0.md")
	}

	taskfile := mustReadFile(t, "../../Taskfile.yml")
	for _, want := range []string{
		"release:",
		"git tag -a \"v{{.VERSION}}\"",
		"task: build",
		"task: vet",
		"task: test",
		"task: lint",
	} {
		if !strings.Contains(taskfile, want) {
			t.Errorf("Taskfile.yml sem %q", want)
		}
	}

	verificacao := mustReadFile(t, "../../docs/verificacao.md")
	if !strings.Contains(verificacao, "docs/verificacao.md") && !strings.Contains(verificacao, "regras.md") {
		t.Error("docs/verificacao.md sem links de documentação")
	}
}
