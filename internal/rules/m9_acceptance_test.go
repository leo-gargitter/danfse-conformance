package rules

import (
	"os"
	"regexp"
	"testing"
)

func TestM9AcceptanceCriteria(t *testing.T) {
	data, err := os.ReadFile("../../NEXT.md")
	if err != nil {
		t.Fatalf("lendo NEXT.md: %v", err)
	}
	if !regexp.MustCompile(`(?m)^- \[x\] M9`).Match(data) {
		t.Error("NEXT.md não marca o marco M9 como concluído")
	}
}
