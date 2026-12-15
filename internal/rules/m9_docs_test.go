package rules

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestM9DocsRegrasCoversCatalog(t *testing.T) {
	data, err := os.ReadFile("../../docs/regras.md")
	if err != nil {
		t.Fatalf("lendo docs/regras.md: %v", err)
	}
	content := string(data)
	for _, r := range Catalog() {
		row := "| " + r.ID + " | " + r.Section + " |"
		if !strings.Contains(content, row) {
			t.Errorf("docs/regras.md sem linha para %s (seção %s)", r.ID, r.Section)
		}
		if !strings.Contains(content, "### "+r.ID+" ") {
			t.Errorf("docs/regras.md sem detalhamento para %s", r.ID)
		}
	}
}

func TestM9ReleaseDocs(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatalf("lendo %s: %v", path, err)
		}
		return string(data)
	}

	readme := read("README.md")
	for _, want := range []string{
		"v0.1.0",
		"docs/regras.md",
		"docs/release-v0.1.0.md",
		"--xml",
		"--generator",
		"--report",
		"--json",
		"--stc",
		"--canhoto",
		"POST {base}/api/danfse",
		"gh release download v0.1.0",
		"CGO_ENABLED=0",
		"Exit code `0`",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md sem %q", want)
		}
	}
	if !strings.Contains(read("CHANGELOG.md"), "## v0.1.0") {
		t.Error("CHANGELOG.md sem seção v0.1.0")
	}
	if !strings.Contains(read("NEXT.md"), "- [x] M9") {
		t.Error("NEXT.md não marca M9 como concluído")
	}
	release := read("docs/release-v0.1.0.md")
	for _, want := range []string{"R-001", "R-018", "checksums.txt", "gh release download v0.1.0", "## Checklist de verificação"} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/release-v0.1.0.md sem %q", want)
		}
	}
	if strings.Contains(release, "- [ ]") {
		t.Error("docs/release-v0.1.0.md tem itens pendentes")
	}
}

func TestM9ReleaseWorkflowAndTask(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatalf("lendo %s: %v", path, err)
		}
		return string(data)
	}

	workflow := read(".github/workflows/release.yml")
	for _, want := range []string{"tags:", "v*", "goreleaser/goreleaser-action", "args: release --clean", "GITHUB_TOKEN"} {
		if !strings.Contains(workflow, want) {
			t.Errorf("release.yml sem %q", want)
		}
	}
	cfg := read(".goreleaser.yaml")
	for _, want := range []string{"CGO_ENABLED=0", "-X main.Version={{ .Version }}", "linux", "darwin", "windows", "amd64", "arm64", "checksums.txt"} {
		if !strings.Contains(cfg, want) {
			t.Errorf(".goreleaser.yaml sem %q", want)
		}
	}
	taskfile := read("Taskfile.yml")
	for _, want := range []string{"release:", "task: build", "task: vet", "task: test", "task: lint", `git tag -a "v{{.VERSION}}"`} {
		if !strings.Contains(taskfile, want) {
			t.Errorf("Taskfile.yml sem %q", want)
		}
	}
}

func TestM9DocsLocalLinksResolve(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"README.md", "docs/regras.md", "docs/release-v0.1.0.md", "docs/verificacao.md"}
	link := regexp.MustCompile(`\]\(([^)#]+)\)`)
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("lendo %s: %v", name, err)
		}
		base := filepath.Dir(filepath.Join(root, name))
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			target := m[1]
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
				continue
			}
			if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(target))); err != nil {
				t.Errorf("%s: link local quebrado %q: %v", name, target, err)
			}
		}
	}
}
