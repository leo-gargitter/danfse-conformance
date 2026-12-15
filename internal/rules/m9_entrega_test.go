package rules

import (
	"os"
	"strings"
	"testing"
)

func TestM9EntregaReferencesDocumentacaoFinal(t *testing.T) {
	root := "../../"
	entrega := mustReadFile(t, root+"docs/m9-entrega.md")
	for _, want := range []string{
		"README.md",
		"docs/regras.md",
		"docs/release-v0.1.0.md",
		"docs/verificacao.md",
		"docs/m9-verificacao-final.md",
		"CHANGELOG.md",
		"NEXT.md",
		"task release",
		"v0.1.0",
	} {
		if !strings.Contains(entrega, want) {
			t.Errorf("docs/m9-entrega.md sem %q", want)
		}
	}

	verificacao := mustReadFile(t, root+"docs/m9-verificacao-final.md")
	for _, want := range []string{
		"m9-entrega.md",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"grep -q '^- \\[x\\] M9' NEXT.md",
		"danfse-conformidade 0.1.0",
		"R-001",
		"R-018",
		"v0.1.0",
	} {
		if !strings.Contains(verificacao, want) {
			t.Errorf("docs/m9-verificacao-final.md sem %q", want)
		}
	}

	readme := mustReadFile(t, root+"README.md")
	for _, doc := range []string{
		"SPEC.md",
		"NEXT.md",
		"CHANGELOG.md",
		"docs/regras.md",
		"docs/release-v0.1.0.md",
		"docs/verificacao.md",
		"docs/m9-entrega.md",
		"docs/m9-verificacao-final.md",
	} {
		if !strings.Contains(readme, "("+doc+")") {
			t.Errorf("README.md não referencia %s", doc)
		}
	}

	if _, err := os.Stat(root + "docs/m9-entrega.md"); err != nil {
		t.Fatalf("docs/m9-entrega.md ausente: %v", err)
	}
}
