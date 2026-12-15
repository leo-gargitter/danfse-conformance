package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestReleaseBuildMatchesGoReleaserConfig(t *testing.T) {
	root := filepath.Join("..", "..")
	cfgData, err := os.ReadFile(filepath.Join(root, ".goreleaser.yaml"))
	if err != nil {
		t.Fatalf("lendo .goreleaser.yaml: %v", err)
	}
	cfg := string(cfgData)

	for _, want := range []string{
		"main: ./cmd/danfse-conformidade",
		"binary: danfse-conformidade",
		"CGO_ENABLED=0",
		"checksums.txt",
		"linux", "darwin", "windows",
		"amd64", "arm64",
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf(".goreleaser.yaml sem %q", want)
		}
	}

	ldflagsRE := regexp.MustCompile(`-s -w -X main\.Version=\{\{ \.Version \}\}`)
	if !ldflagsRE.MatchString(cfg) {
		t.Fatal(".goreleaser.yaml não injeta a versão da tag em main.Version")
	}
	ldflags := strings.Replace(ldflagsRE.FindString(cfg), "{{ .Version }}", Version, 1)

	workflowData, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatalf("lendo release.yml: %v", err)
	}
	workflow := string(workflowData)
	for _, want := range []string{"tags:", "'v*'", "goreleaser/goreleaser-action", "args: release --clean", "contents: write"} {
		if !strings.Contains(workflow, want) {
			t.Errorf("release.yml sem %q", want)
		}
	}

	bin := filepath.Join(t.TempDir(), "danfse-conformidade")
	build := exec.Command("go", "build", "-trimpath", "-ldflags", ldflags, "-o", bin, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build da release falhou: %v\n%s", err, out)
	}

	versionOut, err := exec.Command(bin, "version").CombinedOutput()
	if err != nil {
		t.Fatalf("version falhou: %v\n%s", err, versionOut)
	}
	if got, want := strings.TrimSpace(string(versionOut)), "danfse-conformidade "+Version; got != want {
		t.Errorf("version = %q, esperado %q", got, want)
	}

	rulesOut, err := exec.Command(bin, "rules", "--json").Output()
	if err != nil {
		t.Fatalf("rules --json falhou: %v", err)
	}
	var catalog struct {
		SchemaVersion string `json:"schema_version"`
		Results       []struct {
			ID string `json:"id"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rulesOut, &catalog); err != nil {
		t.Fatalf("rules --json inválido: %v\n%s", err, rulesOut)
	}
	if catalog.SchemaVersion != "1" {
		t.Errorf("schema_version = %q, esperado 1", catalog.SchemaVersion)
	}
	if len(catalog.Results) != 18 {
		t.Fatalf("rules --json listou %d regras, esperado 18", len(catalog.Results))
	}
	for i, r := range catalog.Results {
		want := fmt.Sprintf("R-%03d", i+1)
		if r.ID != want {
			t.Errorf("regra %d = %q, esperado %q", i, r.ID, want)
		}
	}
}
