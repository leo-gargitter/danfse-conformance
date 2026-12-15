package rules

import (
	"os"
	"strings"
	"testing"
)

func TestDocsVerificacaoV010(t *testing.T) {
	data, err := os.ReadFile("../../docs/verificacao.md")
	if err != nil {
		t.Fatalf("lendo docs/verificacao.md: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"v0.1.0",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"danfse-conformidade version",
		"danfse-conformidade rules --json",
		"grep -q '^- \\[x\\] M9' NEXT.md",
		"[`regras.md`](regras.md)",
		"[`release-v0.1.0.md`](release-v0.1.0.md)",
		"danfse-conformidade 0.1.0",
		"18 regras",
		"R-001",
		"R-018",
		"schema_version",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("docs/verificacao.md sem %q", want)
		}
	}
}
