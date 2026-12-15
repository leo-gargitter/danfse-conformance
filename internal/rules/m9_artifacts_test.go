package rules

import (
	"os"
	"strings"
	"testing"
)

func TestM9ReleaseArtifactsDocumented(t *testing.T) {
	data, err := os.ReadFile("../../docs/release-v0.1.0.md")
	if err != nil {
		t.Fatalf("lendo docs/release-v0.1.0.md: %v", err)
	}
	content := string(data)

	for _, artifact := range []string{
		"danfse-conformidade_0.1.0_linux_amd64.tar.gz",
		"danfse-conformidade_0.1.0_linux_arm64.tar.gz",
		"danfse-conformidade_0.1.0_darwin_amd64.tar.gz",
		"danfse-conformidade_0.1.0_darwin_arm64.tar.gz",
		"danfse-conformidade_0.1.0_windows_amd64.zip",
		"danfse-conformidade_0.1.0_windows_arm64.zip",
	} {
		if !strings.Contains(content, artifact) {
			t.Errorf("docs/release-v0.1.0.md sem o artefato %s", artifact)
		}
	}
}
