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
