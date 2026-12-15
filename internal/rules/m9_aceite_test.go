package rules

import (
	"os"
	"strings"
	"testing"
)

func TestM9AcceptanceCriteriaDocumented(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatalf("lendo %s: %v", path, err)
		}
		return string(data)
	}

	verificacao := read("docs/verificacao.md")
	for _, want := range []string{
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		`grep -q '^- \[x\] M9' NEXT.md`,
	} {
		if !strings.Contains(verificacao, want) {
			t.Errorf("docs/verificacao.md sem %q", want)
		}
	}

	if !strings.Contains(read("NEXT.md"), "- [x] M9 — README/docs finais e release v0.1.0") {
		t.Error("NEXT.md não marca M9 como concluído")
	}
	if !strings.Contains(read("CHANGELOG.md"), "## v0.1.0") {
		t.Error("CHANGELOG.md sem seção v0.1.0")
	}
}
