# DONE-1.03 — os dois perfis verdes e documentados

Encerramento do suporte dual às NTs 008 **v1.02** (14/07/2026) e **v1.03** (02/12/2026)
da SE/CGNFS-e, consolidando os marcos M10–M13.

## Perfis

| Perfil | Seleção | Cabeçalho (R-006) | Bloco Simples Nacional | DANFSe Especial |
|---|---|---|---|---|
| NT 008 v1.02 | `--nt 1.02` | "DANFSe v2.0" | não existe | não existe |
| NT 008 v1.03 (default) | `--nt 1.03` | "DANFSe v2.1" | 2.1.11 (suprimível se `opSimpNac=1`, 2.3.3) | seção 3 e Anexo II |

Em ambos os perfis o relatório declara a versão aplicada no campo `nt` do JSON e na linha
`NT aplicada: ...` do relatório em texto. O catálogo completo por versão está em
[`regras.md`](regras.md).

## Entregas consolidadas

- M10 — perfil de versão `--nt 1.02|1.03` (default `1.03`) e cabeçalho por versão.
- M11 — bloco 2.1.11 Dados do Simples Nacional, renumeração 2.1.12/2.1.13/2.1.14 e
  supressão 2.3.3 quando `opSimpNac = 1`.
- M12 — DANFSe Especial: campos 3.1, formulário/Anexo II 3.2, supressões 3.3 e fontes 3.4.
- M13 — fixtures XML/PDF por versão, testes e documentação por versão.
- DONE-1.03 — ambos os perfis verdes na suíte e documentados (README, `docs/regras.md`,
  `docs/m13-entrega.md` e este relatório).

## Fixtures por versão

- `fixtures/homologacao_nt102.xml` — NFS-e para o perfil 1.02 (`opSimpNac = 1`, sem dados
  do Simples Nacional).
- `fixtures/homologacao_nt103.xml` — NFS-e para o perfil 1.03 (`opSimpNac = 2`, com
  `vReceitaBrutaSN`, `pIBSSN`, `vIBSSN`, `pCBSSN` e `vCBSSN`).
- `fixtures/cabecalho_nt102.pdf` — cabeçalho "DANFSe v2.0" (passa no perfil 1.02, falha
  R-006 no perfil 1.03).
- `fixtures/cabecalho_nt103.pdf` — cabeçalho "DANFSe v2.1" (passa no perfil 1.03, falha
  R-006 no perfil 1.02).

## Verificação

```bash
go build ./...
go vet ./...
go test -count=1 ./...
grep -q '^- \[x\] M10' NEXT.md
grep -q '^- \[x\] M11' NEXT.md
grep -q '^- \[x\] M12' NEXT.md
grep -q '^- \[x\] M13' NEXT.md
grep -q '^- \[x\] DONE-1.03' NEXT.md
```

Os testes `TestM10*`, `TestM11*`, `TestM12*`, `TestM13*` e `TestDONE103*` cobrem os dois
perfis; `task verify` valida build, vet, testes, lint e a marcação dos marcos em `NEXT.md`.
