package generator

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPClientGenerate(t *testing.T) {
	var gotMethod, gotPath, gotContentType, gotSTC, gotCanhoto, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		gotSTC = r.URL.Query().Get("stc")
		gotCanhoto = r.URL.Query().Get("canhoto")
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4 teste"))
	}))
	defer srv.Close()

	client, err := NewHTTPClient(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := client.Generate(context.Background(), []byte("<NFSe/>"), Options{
		STC:     "1",
		Canhoto: Bool(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(pdf) != "%PDF-1.4 teste" {
		t.Fatalf("PDF = %q", pdf)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("método = %s", gotMethod)
	}
	if gotPath != "/api/danfse" {
		t.Errorf("path = %s", gotPath)
	}
	if gotContentType != "application/xml" {
		t.Errorf("content-type = %q", gotContentType)
	}
	if gotSTC != "1" || gotCanhoto != "false" {
		t.Errorf("query stc=%q canhoto=%q", gotSTC, gotCanhoto)
	}
	if gotBody != "<NFSe/>" {
		t.Errorf("corpo = %q", gotBody)
	}
}

func TestHTTPClientOmitsUnsetOptions(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte("%PDF-1.4"))
	}))
	defer srv.Close()

	client, err := NewHTTPClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Generate(context.Background(), []byte("<NFSe/>"), Options{}); err != nil {
		t.Fatal(err)
	}
	if gotQuery != "" {
		t.Errorf("query inesperada: %q", gotQuery)
	}
}

func TestHTTPClientErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "XML inválido", http.StatusBadRequest)
	}))
	defer srv.Close()

	client, err := NewHTTPClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Generate(context.Background(), []byte("<NFSe/>"), Options{})
	if err == nil {
		t.Fatal("esperava erro")
	}
	if !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "XML inválido") {
		t.Errorf("erro inesperado: %v", err)
	}
}

func TestHTTPClientRejectsEmptyXML(t *testing.T) {
	client, err := NewHTTPClient("http://127.0.0.1:8080")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Generate(context.Background(), []byte("  \n"), Options{}); err == nil {
		t.Fatal("esperava erro para XML vazio")
	}
}

func TestNewHTTPClientInvalidURL(t *testing.T) {
	for _, raw := range []string{"", "nao-e-url", "/relativo"} {
		if _, err := NewHTTPClient(raw); err == nil {
			t.Errorf("esperava erro para %q", raw)
		}
	}
}

func TestHTTPClientAcceptsEndpointWithPath(t *testing.T) {
	client, err := NewHTTPClient("http://127.0.0.1:8080/api/danfse")
	if err != nil {
		t.Fatal(err)
	}
	if client.Endpoint != "http://127.0.0.1:8080/api/danfse" {
		t.Errorf("endpoint = %q", client.Endpoint)
	}
}
