package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestM9ReleaseAssetsAndPermissions(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatalf("lendo %s: %v", path, err)
		}
		return string(data)
	}

	workflow := read(".github/workflows/release.yml")
	for _, want := range []string{
		"permissions:",
		"contents: write",
		"fetch-depth: 0",
		"go-version-file: go.mod",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("release.yml sem %q", want)
		}
	}

	cfg := read(".goreleaser.yaml")
	for _, want := range []string{
		"tar.gz",
		"zip",
		"name_template: \"{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}\"",
		"name_template: checksums.txt",
		"owner: leo-gargitter",
		"name: danfse-conformidade",
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf(".goreleaser.yaml sem %q", want)
		}
	}

	taskfile := read("Taskfile.yml")
	for _, want := range []string{
		`VERSION: '{{default "0.1.0" .VERSION}}'`,
		`test -z "$(git tag -l v{{.VERSION}})"`,
		`git tag -a "v{{.VERSION}}" -m "release v{{.VERSION}}"`,
	} {
		if !strings.Contains(taskfile, want) {
			t.Errorf("Taskfile.yml sem %q", want)
		}
	}
}
