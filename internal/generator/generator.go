// Package generator envia o XML de uma NFS-e para um gerador de DANFSe.
package generator

import (
	"context"
	"net/url"
	"strconv"
)

// Options configura os parâmetros opcionais do gerador.
type Options struct {
	// STC é a situação da nota: "0" válida, "1" substituída ou "2" cancelada.
	// Vazio omite o parâmetro.
	STC string
	// Canhoto controla a exibição do canhoto. Nil omite o parâmetro e deixa o
	// padrão do gerador.
	Canhoto *bool
}

// Bool devolve um ponteiro para v, facilitando o preenchimento de Options.
func Bool(v bool) *bool { return &v }

func (o Options) queryValues() url.Values {
	q := url.Values{}
	if o.STC != "" {
		q.Set("stc", o.STC)
	}
	if o.Canhoto != nil {
		q.Set("canhoto", strconv.FormatBool(*o.Canhoto))
	}
	return q
}

// Generator gera o PDF do DANFSe a partir do XML da NFS-e.
type Generator interface {
	Generate(ctx context.Context, xmlData []byte, opts Options) ([]byte, error)
}
