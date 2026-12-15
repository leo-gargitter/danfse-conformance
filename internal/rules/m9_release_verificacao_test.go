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

func TestReleaseWorkflowAndGoreleaserCoverV010(t *testing.T) {
	workflow := mustReadFile(t, "../../.github/workflows/release.yml")
	for _, want := range []string{
		"tags:",
		"'v*'",
		"goreleaser/goreleaser-action",
		"GITHUB_TOKEN",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf(".github/workflows/release.yml sem %q", want)
		}
	}

	goreleaser := mustReadFile(t, "../../.goreleaser.yaml")
	for _, want := range []string{
		"CGO_ENABLED=0",
		"-X main.Version={{ .Version }}",
		"windows",
		"darwin",
		"linux",
		"amd64",
		"arm64",
		"checksums.txt",
	} {
		if !strings.Contains(goreleaser, want) {
			t.Errorf(".goreleaser.yaml sem %q", want)
		}
	}

	if !strings.Contains(mustReadFile(t, "../../NEXT.md"), "- [x] M9") {
		t.Error("NEXT.md não marca M9 como concluído")
	}
}
