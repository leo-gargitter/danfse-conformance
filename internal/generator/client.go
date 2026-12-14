package generator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 64 << 20

// Client chama o endpoint POST /api/danfse do serviço gerador.
type Client struct {
	BaseURL    *url.URL
	HTTPClient *http.Client
}

// NewClient cria um cliente HTTP para a URL base do gerador.
func NewClient(baseURL string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, fmt.Errorf("URL do gerador inválida: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("URL do gerador deve usar http ou https: %q", baseURL)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("URL do gerador sem host: %q", baseURL)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/api/danfse"
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	return &Client{
		BaseURL: u,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

// Generate envia o XML para POST /api/danfse e devolve o PDF retornado.
func (c *Client) Generate(ctx context.Context, xmlData []byte, opts Options) ([]byte, error) {
	if err := validateOptions(opts); err != nil {
		return nil, err
	}
	if err := validateXML(xmlData); err != nil {
		return nil, err
	}

	endpoint := *c.BaseURL
	query := endpoint.Query()
	if opts.STC != "" {
		query.Set("stc", opts.STC)
	}
	if opts.Canhoto != nil {
		query.Set("canhoto", fmt.Sprintf("%t", *opts.Canhoto))
	}
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(xmlData))
	if err != nil {
		return nil, fmt.Errorf("montando requisição ao gerador: %w", err)
	}
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("Accept", "application/pdf")

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamando gerador: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("lendo resposta do gerador: %w", err)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("resposta do gerador excede %d bytes", maxResponseBytes)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := strings.TrimSpace(string(body))
		if len(detail) > 2048 {
			detail = detail[:2048]
		}
		if detail == "" {
			return nil, fmt.Errorf("gerador respondeu %s", resp.Status)
		}
		return nil, fmt.Errorf("gerador respondeu %s: %s", resp.Status, detail)
	}
	if len(body) == 0 {
		return nil, errors.New("gerador retornou resposta vazia")
	}
	return body, nil
}
