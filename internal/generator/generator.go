// Package generator integra com o serviço oficial de geração do DANFSe.
package generator

import (
	"context"
	"errors"
	"strings"
)

// Options representa os parâmetros opcionais aceitos pelo gerador.
type Options struct {
	// STC é a situação da nota: "0" válida, "1" substituída ou "2" cancelada.
	// Vazio usa o padrão do gerador ("0").
	STC string
	// Canhoto controla a exibição do recibo. nil usa o padrão do gerador (true).
	Canhoto *bool
}

// Generator é implementado pelo cliente HTTP e pelo modo subprocesso.
type Generator interface {
	Generate(ctx context.Context, xmlData []byte, opts Options) ([]byte, error)
}

// New escolhe o modo de execução conforme o alvo: URLs http(s) usam o cliente
// HTTP e qualquer outro caminho não vazio é executado como subprocesso local.
func New(target string) (Generator, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, errors.New("gerador não informado")
	}
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return NewClient(target)
	}
	return NewSubprocess(target), nil
}

func validateOptions(opts Options) error {
	if opts.STC != "" && opts.STC != "0" && opts.STC != "1" && opts.STC != "2" {
		return errors.New("stc inválido: deve ser 0, 1 ou 2")
	}
	return nil
}

func validateXML(xmlData []byte) error {
	if len(strings.TrimSpace(string(xmlData))) == 0 {
		return errors.New("XML da NFS-e vazio")
	}
	return nil
}
