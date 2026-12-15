package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDocsRegrasCoversCatalog(t *testing.T) {
	data, err := os.ReadFile("../../docs/regras.md")
	if err != nil {
		t.Fatalf("lendo docs/regras.md: %v", err)
	}
	lines := strings.Split(string(data), "\n")
	for _, r := range Catalog() {
		prefix := "| " + r.ID + " | " + r.Section + " |"
		found := false
		for _, line := range lines {
			if strings.HasPrefix(line, prefix) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("docs/regras.md sem entrada para %s (seção %s)", r.ID, r.Section)
		}
	}
}

func TestDocsRegrasHasDetailsForCatalog(t *testing.T) {
	data, err := os.ReadFile("../../docs/regras.md")
	if err != nil {
		t.Fatalf("lendo docs/regras.md: %v", err)
	}
	content := string(data)
	for _, r := range Catalog() {
		heading := "### " + r.ID + " "
		if !strings.Contains(content, heading) {
			t.Errorf("docs/regras.md sem seção de detalhamento para %s", r.ID)
		}
	}
}

func TestDocsReleaseV010(t *testing.T) {
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("lendo %s: %v", path, err)
		}
		return string(data)
	}
	if !strings.Contains(read("../../README.md"), "v0.1.0") {
		t.Error("README.md não referencia a versão v0.1.0")
	}
	if !strings.Contains(read("../../README.md"), "docs/regras.md") {
		t.Error("README.md não referencia docs/regras.md")
	}
	if !strings.Contains(read("../../README.md"), "gh release download v0.1.0") {
		t.Error("README.md não documenta o download da release v0.1.0")
	}
	if !strings.Contains(read("../../CHANGELOG.md"), "## v0.1.0") {
		t.Error("CHANGELOG.md sem seção v0.1.0")
	}
	if !strings.Contains(read("../../NEXT.md"), "- [x] M9") {
		t.Error("NEXT.md não marca M9 como concluído")
	}
}

func TestReleaseWorkflowV010(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatalf("lendo release.yml: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"tags:",
		"v*",
		"goreleaser/goreleaser-action",
		"args: release --clean",
		"GITHUB_TOKEN",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("release.yml sem %q", want)
		}
	}

	cfg, err := os.ReadFile("../../.goreleaser.yaml")
	if err != nil {
		t.Fatalf("lendo .goreleaser.yaml: %v", err)
	}
	config := string(cfg)
	for _, want := range []string{
		"CGO_ENABLED=0",
		"-X main.Version={{ .Version }}",
		"linux",
		"darwin",
		"windows",
		"amd64",
		"arm64",
		"checksums.txt",
	} {
		if !strings.Contains(config, want) {
			t.Errorf(".goreleaser.yaml sem %q", want)
		}
	}
}

func TestREADMEDocumentsUsageAndExitCodes(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("lendo README.md: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"--xml",
		"--generator",
		"--report",
		"--json",
		"--stc",
		"--canhoto",
		"rules",
		"version",
		"POST {base}/api/danfse",
		"Exit code `0`",
		"`1` quando ao",
		"`2` para erros de uso",
		"CGO_ENABLED=0",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("README.md sem %q", want)
		}
	}
}

func TestReleaseNotesV010(t *testing.T) {
	if !strings.Contains(mustReadFile(t, "../../README.md"), "docs/release-v0.1.0.md") {
		t.Error("README.md não referencia docs/release-v0.1.0.md")
	}
	content := mustReadFile(t, "../../docs/release-v0.1.0.md")
	for _, want := range []string{
		"v0.1.0",
		"R-001",
		"R-018",
		"CGO_ENABLED=0",
		"checksums.txt",
		"gh release download v0.1.0",
		"Checklist de verificação",
		"go test -count=1 ./...",
		"M10–M13",
		"## Checklist de verificação",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"danfse-conformidade version",
		"rules --json",
		"18 regras",
		"## v0.1.0",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/release-v0.1.0.md sem %q", want)
		}
	}
	if strings.Contains(content, "- [ ]") {
		t.Error("docs/release-v0.1.0.md tem itens pendentes no checklist de verificação")
	}
}

func TestREADMEDocumentsMutatedFailure(t *testing.T) {
	content := mustReadFile(t, "../../README.md")
	for _, want := range []string{
		"mutado_r018.pdf",
		"/tmp/gerador-mutado.sh",
		"--report mutado.json",
		"R-018 FAIL",
		"echo $?  # 1",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("README.md sem %q", want)
		}
	}
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lendo %s: %v", path, err)
	}
	return string(data)
}
