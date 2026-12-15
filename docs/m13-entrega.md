# Entrega do marco M13 — fixtures e testes das duas versões

O marco M13 consolida o suporte dual às NTs 008 **v1.02** (14/07/2026) e **v1.03**
(02/12/2026), com fixtures, testes e documentação por versão.

## Entregas

- Fixtures XML por versão:
  - `fixtures/homologacao_nt102.xml` — `opSimpNac = 1`, sem dados do Simples Nacional.
  - `fixtures/homologacao_nt103.xml` — `opSimpNac = 2`, com `vReceitaBrutaSN`, `pIBSSN`,
    `vIBSSN`, `pCBSSN` e `vCBSSN`.
- Fixtures PDF de cabeçalho por versão:
  - `fixtures/cabecalho_nt102.pdf` — cabeçalho "DANFSe v2.0".
  - `fixtures/cabecalho_nt103.pdf` — cabeçalho "DANFSe v2.1".
- Testes de fixtures e de regras por versão:
  - `fixtures/versoes_test.go`
  - `internal/rules/m13_test.go`
  - `cmd/danfse-conformidade/m13_versions_test.go`
- Documentação por versão em `docs/regras.md` (tabelas 1.02 e 1.03, diferenças,
  renumeração 2.1.11–2.1.14 e supressão 2.3.3).
- Relatório declara a versão da NT aplicada:
  - campo `nt` no JSON;
  - linha `NT aplicada: ...` no relatório em texto;
  - `--nt 1.02|1.03` na CLI, com default `1.03`.

## Verificação

```bash
go build ./...
go vet ./...
go test -count=1 ./...
grep -q '^- \[x\] M13' NEXT.md
```

O marco M13 está marcado como concluído em `NEXT.md`; o marco M12 (DANFSe Especial)
permanece pendente.
