package rules

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestM9DocsLinksResolve(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{
		"README.md",
		"CHANGELOG.md",
		"NEXT.md",
		"SPEC.md",
		"docs/regras.md",
		"docs/m9-entrega.md",
		"docs/m9-verificacao-final.md",
		"docs/release-v0.1.0.md",
		"docs/verificacao.md",
	}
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
