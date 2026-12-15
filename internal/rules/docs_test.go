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
		"CGO_ENABLED=0",
		"linux",
		"darwin",
		"windows",
		"amd64",
		"arm64",
		"checksums.txt",
		"gh release create",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("release.yml sem %q", want)
		}
	}
}
