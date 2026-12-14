package generator

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPClient gera DANFSe chamando POST /api/danfse no serviço oficial.
type HTTPClient struct {
	Endpoint string
	Client   *http.Client
}

// NewHTTPClient cria um cliente para a URL base do gerador.
func NewHTTPClient(baseURL string) (*HTTPClient, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("URL do gerador inválida: %q", baseURL)
	}
	path := strings.TrimRight(u.Path, "/")
	if !strings.HasSuffix(path, "/api/danfse") {
		path += "/api/danfse"
	}
	u.Path = path
	u.RawQuery = ""
	u.Fragment = ""
	return &HTTPClient{
		Endpoint: u.String(),
		Client:   &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// Generate envia o XML como application/xml e devolve o PDF recebido.
func (c *HTTPClient) Generate(ctx context.Context, xmlData []byte, opts Options) ([]byte, error) {
	if len(bytes.TrimSpace(xmlData)) == 0 {
		return nil, fmt.Errorf("XML da NFS-e vazio")
	}
	u, err := url.Parse(c.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("endpoint do gerador inválido: %w", err)
	}
	q := u.Query()
	for key, values := range opts.queryValues() {
		q.Set(key, values[0])
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(xmlData))
	if err != nil {
		return nil, fmt.Errorf("não foi possível criar requisição ao gerador: %w", err)
	}
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("Accept", "application/pdf")

	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao chamar o gerador: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta do gerador: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 512 {
			msg = msg[:512]
		}
		if msg != "" {
			return nil, fmt.Errorf("gerador respondeu %d: %s", resp.StatusCode, msg)
		}
		return nil, fmt.Errorf("gerador respondeu %d", resp.StatusCode)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("gerador retornou PDF vazio")
	}
	return body, nil
}
