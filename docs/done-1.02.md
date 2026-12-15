# Relatório de encerramento — DONE-1.02

Encerramento dos marcos da **NT 008 v1.02** (14/07/2026) no `danfse-conformidade`.
Todos os marcos da NT 1.02 estão concluídos, a suíte de testes está verde e o
relatório de validação está completo (18 regras avaliadas, nenhuma pendente).

## Marcos da NT 1.02

| Marco | Entrega | Status |
|---|---|---|
| M1 | bootstrap: `go.mod`, CLI `check`/`rules`, schema do relatório JSON, CI | [x] |
| M2 | cliente HTTP `POST /api/danfse` + modo subprocesso; fixture `homologacao.xml` | [x] |
| M3 | leitura de PDF: páginas, MediaBox, textos, linhas, retângulos e imagens | [x] |
| M4 | regras estruturais `R-001`..`R-005` com testes | [x] |
| M5 | regras de cabeçalho/QR `R-006`..`R-011` | [x] |
| M6 | regras de fonte/cor `R-012`..`R-014` | [x] |
| M7 | regras de campos e valores `R-015`..`R-017` | [x] |
| M8 | posição/tamanho `R-018` (tabela 2.4.5) e fixture mutado | [x] |
| M9 | README/docs finais e release `v0.1.0` | [x] |

Os marcos da NT 1.03 (`M10`–`M13`) permanecem pendentes em `NEXT.md`, conforme o
planejamento.

## Relatório completo do catálogo (NT 1.02)

Todas as regras abaixo têm implementação em `internal/rules` e teste próprio; o
`check` sempre avalia o catálogo inteiro, sem deixar regras em `SKIP`.

| ID | NT | Severidade | Status da implementação |
|---|---|---|---|
| R-001 | 2.2 | erro | implementada e testada |
| R-002 | 2.2.1 | erro | implementada e testada |
| R-003 | 2.2.2 | erro | implementada e testada |
| R-004 | 2.2.3 | erro | implementada e testada |
| R-005 | 2.2.3 | erro | implementada e testada |
| R-006 | 2.4.3 | erro | implementada e testada |
| R-007 | 2.4.3 | erro | implementada e testada |
| R-008 | 2.4.3 | erro | implementada e testada |
| R-009 | 2.4.3 | erro | implementada e testada |
| R-010 | 2.4.3 | erro | implementada e testada |
| R-011 | 2.1.1/2.4.5 | erro | implementada e testada |
| R-012 | 2.4 | erro | implementada e testada |
| R-013 | 2.4.2 | erro | implementada e testada |
| R-014 | 2.4.3/2.4.4 | erro | implementada e testada |
| R-015 | 2.1.x | erro | implementada e testada |
| R-016 | 2.3 | aviso | implementada e testada |
| R-017 | 2.1 | erro | implementada e testada |
| R-018 | 2.4.5 | erro | implementada e testada |

A tabela detalhada, com a seção da NT e a descrição de cada regra, está em
[`regras.md`](regras.md).

## Evidência ponta a ponta (fixture mutado)

Execução de `check` com `fixtures/homologacao.xml` e o PDF mutado
`fixtures/mutado_r018.pdf` devolvido por um gerador local, conforme o roteiro de
[`verificacao.md`](verificacao.md):

- exit code `1`;
- relatório JSON com `schema_version` `1`;
- 18 regras avaliadas: `2 PASS`, `16 FAIL`, `0 SKIP`;
- `R-018` em `FAIL` com a evidência da posição divergente do campo
  "Número da NFS-e" (X=5,52 cm / Y=2,59 cm; esperado X=0,30 cm / Y=2,27 cm).

## Critérios de aceite

```bash
go build ./...
go vet ./...
go test -count=1 ./...
grep -q '^- \[x\] DONE-1.02' NEXT.md
test -z "$(gofmt -l .)"
```

Em 15/12/2026 os critérios passaram com código de saída `0`; `gofmt -l .` não
listou arquivos e o catálogo exposto por `rules --json` contém as 18 regras
(`R-001` a `R-018`).

## Próximos passos

A partir de `DONE-1.02`, os marcos `M10`–`M13` implementam o suporte dual às
NTs 1.02 e 1.03 (`--nt 1.02|1.03`, default 1.03), incluindo o bloco "Dados do
Simples Nacional", a Seção 3 (DANFSe Especial) e o Anexo II.
