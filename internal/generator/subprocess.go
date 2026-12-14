package generator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Subprocess executa um gerador local: envia o XML na entrada padrão e lê o
// PDF da saída padrão. STC e Canhoto são expostos nas variáveis de ambiente
// DANFSE_STC e DANFSE_CANHOTO.
type Subprocess struct {
	Path string
	Args []string
	Env  []string
	Dir  string
}

// Generate executa o comando configurado e devolve o PDF produzido.
func (s *Subprocess) Generate(ctx context.Context, xmlData []byte, opts Options) ([]byte, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, errors.New("caminho do gerador em subprocesso vazio")
	}
	if len(bytes.TrimSpace(xmlData)) == 0 {
		return nil, errors.New("XML da NFS-e vazio")
	}

	cmd := exec.CommandContext(ctx, s.Path, s.Args...)
	cmd.Stdin = bytes.NewReader(xmlData)
	if s.Dir != "" {
		cmd.Dir = s.Dir
	}
	env := append(os.Environ(), s.Env...)
	if opts.STC != "" {
		env = append(env, "DANFSE_STC="+opts.STC)
	}
	if opts.Canhoto != nil {
		env = append(env, "DANFSE_CANHOTO="+strconv.FormatBool(*opts.Canhoto))
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("gerador em subprocesso falhou: %w: %s", err, msg)
		}
		return nil, fmt.Errorf("gerador em subprocesso falhou: %w", err)
	}
	if stdout.Len() == 0 {
		return nil, errors.New("gerador em subprocesso não produziu PDF")
	}
	return stdout.Bytes(), nil
}
