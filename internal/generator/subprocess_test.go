package generator

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSubprocessHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	if os.Getenv("HELPER_MODE") == "error" {
		fmt.Fprint(os.Stderr, "falha simulada")
		os.Exit(3)
	}
	data, _ := io.ReadAll(os.Stdin)
	fmt.Printf("%%PDF-1.4 stc=%s canhoto=%s xml=%s",
		os.Getenv("DANFSE_STC"), os.Getenv("DANFSE_CANHOTO"), string(data))
	os.Exit(0)
}

func helperSubprocess(mode string) *Subprocess {
	env := []string{"GO_WANT_HELPER_PROCESS=1", "HELPER_MODE=" + mode}
	return &Subprocess{
		Path: os.Args[0],
		Args: []string{"-test.run=TestSubprocessHelperProcess"},
		Env:  env,
	}
}

func TestSubprocessGenerate(t *testing.T) {
	sp := helperSubprocess("ok")
	pdf, err := sp.Generate(context.Background(), []byte("<NFSe/>"), Options{
		STC:     "2",
		Canhoto: Bool(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(pdf)
	for _, want := range []string{"%PDF-1.4", "stc=2", "canhoto=false", "xml=<NFSe/>"} {
		if !strings.Contains(got, want) {
			t.Errorf("saída %q não contém %q", got, want)
		}
	}
}

func TestSubprocessError(t *testing.T) {
	sp := helperSubprocess("error")
	_, err := sp.Generate(context.Background(), []byte("<NFSe/>"), Options{})
	if err == nil {
		t.Fatal("esperava erro")
	}
	if !strings.Contains(err.Error(), "falha simulada") {
		t.Errorf("erro inesperado: %v", err)
	}
}

func TestSubprocessRejectsEmptyInput(t *testing.T) {
	sp := &Subprocess{Path: "/bin/true"}
	if _, err := sp.Generate(context.Background(), []byte(" "), Options{}); err == nil {
		t.Fatal("esperava erro para XML vazio")
	}
	if _, err := (&Subprocess{}).Generate(context.Background(), []byte("<NFSe/>"), Options{}); err == nil {
		t.Fatal("esperava erro para comando vazio")
	}
}
