package generator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Subprocess executa um gerador local. O XML é enviado pela entrada padrão e o
// PDF é lido da saída padrão. As opções são expostas nas variáveis de ambiente
// DANFSE_STC e DANFSE_CANHOTO quando informadas.
type Subprocess struct {
	Path string
	Args []string
	Env  []string
}

// NewSubprocess cria um gerador local apontando para o executável informado.
func NewSubprocess(path string, args ...string) *Subprocess {
	return &Subprocess{Path: path, Args: args}
}

// Generate executa o gerador local e devolve o PDF produzido.
func (s *Subprocess) Generate(ctx context.Context, xmlData []byte, opts Options) ([]byte, error) {
	if err := validateOptions(opts); err != nil {
		return nil, err
	}
	if err := validateXML(xmlData); err != nil {
		return nil, err
	}
	if strings.TrimSpace(s.Path) == "" {
		return nil, errors.New("caminho do gerador local não informado")
	}

	cmd := exec.CommandContext(ctx, s.Path, s.Args...)
	cmd.Stdin = bytes.NewReader(xmlData)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Env = append(cmd.Environ(), s.Env...)
	if opts.STC != "" {
		cmd.Env = append(cmd.Env, "DANFSE_STC="+opts.STC)
	}
	if opts.Canhoto != nil {
		cmd.Env = append(cmd.Env, fmt.Sprintf("DANFSE_CANHOTO=%t", *opts.Canhoto))
	}

	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			return nil, fmt.Errorf("gerador local falhou: %w", err)
		}
		return nil, fmt.Errorf("gerador local falhou: %w: %s", err, detail)
	}
	if stdout.Len() == 0 {
		return nil, errors.New("gerador local retornou resposta vazia")
	}
	return stdout.Bytes(), nil
}
