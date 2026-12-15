package rules

import (
	"os"
	"strings"
	"testing"
)

func TestReleaseTaskV010(t *testing.T) {
	data, err := os.ReadFile("../../Taskfile.yml")
	if err != nil {
		t.Fatalf("lendo Taskfile.yml: %v", err)
	}
	content := string(data)
	for _, want := range []string{
		"release:",
		"verify:",
		"grep -q '^- \\[x\\] M9' NEXT.md",
		"VERSION: '{{default \"0.1.0\" .VERSION}}'",
		"task: build",
		"task: vet",
		"task: test",
		"task: lint",
		`git tag -a "v{{.VERSION}}" -m "release v{{.VERSION}}"`,
	} {
		if !strings.Contains(content, want) {
			t.Errorf("Taskfile.yml sem %q", want)
		}
	}
}
