// Package runner coordena a leitura do XML e a geração do PDF do DANFSe.
package runner

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/leo-gargitter/danfse-conformidade/internal/generator"
)

type Config struct {
	XMLPath    string
	OutputPath string
	PDFPath    string
	Generator  generator.Generator
	Options    generator.Options
}

type Result struct {
	PDF        []byte
	OutputPath string
}

// Run lê o XML informado e obtém o PDF de PDFPath (quando informado) ou do
// generator configurado. Se OutputPath estiver definido, grava o PDF no disco.
// Quando PDFPath é informado, o generator nunca é chamado e não é obrigatório.
func Run(ctx context.Context, cfg Config) (Result, error) {
	if cfg.PDFPath == "" && cfg.Generator == nil {
		return Result{}, errors.New("gerador não configurado")
	}
	if cfg.XMLPath == "" {
		return Result{}, errors.New("caminho do XML é obrigatório")
	}
	xmlData, err := os.ReadFile(cfg.XMLPath)
	if err != nil {
		return Result{}, fmt.Errorf("não foi possível ler o XML: %w", err)
	}
	if len(bytes.TrimSpace(xmlData)) == 0 {
		return Result{}, errors.New("XML da NFS-e vazio")
	}
	if err := validateXML(xmlData); err != nil {
		return Result{}, err
	}

	var pdf []byte
	if cfg.PDFPath != "" {
		pdf, err = os.ReadFile(cfg.PDFPath)
		if err != nil {
			return Result{}, fmt.Errorf("não foi possível ler o PDF: %w", err)
		}
		if len(pdf) == 0 {
			return Result{}, errors.New("PDF informado vazio")
		}
	} else {
		pdf, err = cfg.Generator.Generate(ctx, xmlData, cfg.Options)
		if err != nil {
			return Result{}, fmt.Errorf("falha ao gerar DANFSe: %w", err)
		}
		if len(pdf) == 0 {
			return Result{}, errors.New("gerador retornou PDF vazio")
		}
	}

	if cfg.OutputPath != "" {
		if err := os.WriteFile(cfg.OutputPath, pdf, 0o644); err != nil {
			return Result{}, fmt.Errorf("não foi possível gravar o PDF: %w", err)
		}
	}
	return Result{PDF: pdf, OutputPath: cfg.OutputPath}, nil
}

func validateXML(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("XML inválido: %w", err)
		}
	}
}
