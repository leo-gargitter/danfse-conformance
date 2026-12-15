# Relatório de conclusão do DONE-1.02 — NT 008 v1.02

Relatório consolidado do fechamento do escopo **NT 008 v1.02** do
`danfse-conformidade`. O marco DONE-1.02 exige todos os marcos da NT 1.02
marcados, `go test ./...` verde e o relatório completo das regras e da
verificação.

## Marcos da NT 1.02

| Marco | Escopo | Status |
|---|---|---|
| M1 | bootstrap: go.mod, CLI `check`/`rules`, schema do relatório JSON, CI | [x] concluído |
| M2 | cliente do gerador (`POST /api/danfse`) + runner local; fixture `homologacao.xml` | [x] concluído |
| M3 | leitura de PDF: páginas, MediaBox, runs de texto, linhas, retângulos, imagens | [x] concluído |
| M4 | regras estruturais R-001..R-005 com testes | [x] concluído |
| M5 | regras de cabeçalho/QR R-006..R-011 | [x] concluído |
| M6 | regras de fonte/cor R-012..R-014 | [x] concluído |
| M7 | regras de campos e valores R-015..R-017 | [x] concluído |
| M8 | regra de posição/tamanho R-018 e fixture mutado `mutado_r018.pdf` | [x] concluído |
| M9 | README/docs finais e release v0.1.0 | [x] concluído |
| DONE-1.02 | todos os marcos da NT 1.02 marcados, `go test ./...` verde e relatório completo | [x] concluído |

Todos os marcos estão marcados como `[x]` em [`NEXT.md`](../NEXT.md).

## Catálogo completo de regras (R-001 a R-018)

| ID | Seção da NT | Severidade | Regra | Implementação | Testes |
|---|---|---|---|---|---|
| R-001 | 2.2 | erro | PDF tem exatamente 1 página | sim | conforme e violação |
| R-002 | 2.2.1 | erro | Retrato, papel no mínimo A4 (595×842 pt) | sim | conforme e violação |
| R-003 | 2.2.2 | erro | Margens entre o corpo impresso e a borda: 0,15–0,20 cm | sim | conforme e violação |
| R-004 | 2.2.3 | erro | Borda da página 1 pt; linhas divisórias 0,5 pt | sim | conforme e violação |
| R-005 | 2.2.3 | erro | Cabeçalho, títulos de bloco e destaques com fundo cinza 5% | sim | conforme e violação |
| R-006 | 2.4.3 | erro | Cabeçalho com "DANFSe v2.0" e "Documento Auxiliar da NFS-e" em negrito, 9 pt, Arial | sim | conforme e violação |
| R-007 | 2.4.3 | erro | QR Code com ≥ 1,52×1,52 cm em X=17,48 cm / Y=1,67 cm | sim | conforme e violação |
| R-008 | 2.4.3 | erro | Texto complementar do QR em 3 linhas, 6 pt, Microsoft Sans Serif | sim | conforme e violação |
| R-009 | 2.4.3 | erro | Texto do QR aponta para `https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=` + chave | sim | conforme e violação |
| R-010 | 2.4.3 | erro | Com `<tpAmb>=2`, cabeçalho com "NFS-e SEM VALIDADE JURÍDICA" em negrito 9 pt, vermelho | sim | conforme e violação |
| R-011 | 2.1.1/2.4.5 | erro | Chave de acesso impressa em bloco único com 50 dígitos | sim | conforme e violação |
| R-012 | 2.4 | erro | Títulos de bloco: 7 pt, negrito, Arial, caixa alta | sim | conforme e violação |
| R-013 | 2.4.2 | erro | Labels de campo: 6 pt, negrito (7 pt caixa alta no bloco 2.1.2) | sim | conforme e violação |
| R-014 | 2.4.3/2.4.4 | erro | Conteúdo: 7 pt, normal, Microsoft Sans Serif | sim | conforme e violação |
| R-015 | 2.1.x | erro | Campos mínimos por bloco presentes | sim | conforme e violação |
| R-016 | 2.3 | aviso | Supressões permitidas respeitadas (canhoto opcional) | sim | conforme e violação |
| R-017 | 2.1 | erro | Valores impressos conferem com o XML e nada é inventado | sim | conforme e violação |
| R-018 | 2.4.5 | erro | Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5) | sim | conforme e violação |

O catálogo não possui regras `SKIP`: todas as 18 regras têm função de checagem
associada. O relatório JSON (`schema_version` 1) avalia R-001 a R-018 e traz
`id`, `section`, `severity`, `description`, `status` e `evidence`, além do
resumo `pass`/`fail`/`skip`.

## Relatório de execução da verificação

Ambiente: Go 1.26, `CGO_ENABLED=0`, worktree isolado sobre `main`, em 15/12/2026.

| Verificação | Comando | Resultado |
|---|---|---|
| Build | `go build ./...` | verde, exit code 0 |
| Vet | `go vet ./...` | verde, exit code 0 |
| Testes | `go test -count=1 ./...` | todos os pacotes `ok`, exit code 0 |
| Formatação | `test -z "$(gofmt -l .)"` | sem arquivos pendentes |
| Versão | `go run ./cmd/danfse-conformidade version` | `danfse-conformidade 0.1.0` |
| Catálogo | `go run ./cmd/danfse-conformidade rules --json` | 18 regras (`R-001` a `R-018`), `schema_version` 1 |
| Marco M9 | `grep -q '^- \[x\] M9' NEXT.md` | presente |
| Marco DONE-1.02 | `grep -q '^- \[x\] DONE-1.02' NEXT.md` | presente |

Pacotes com testes verdes:

- `cmd/danfse-conformidade`
- `fixtures`
- `internal/generator`
- `internal/pdf`
- `internal/report`
- `internal/rules`
- `internal/runner`

## Cobertura funcional

- **CLI**: comandos `check`, `rules` e `version`, com `check --xml --generator
  [--report] [--json] [--stc] [--canhoto]`.
- **Gerador**: cliente HTTP `POST /api/danfse` (`application/xml`, query `stc` e
  `canhoto`) e modo subprocesso.
- **PDF**: interpretação independente de páginas, MediaBox, rotação, runs de
  texto (fonte, tamanho, cor, posição), linhas, retângulos preenchidos e
  imagens/QR.
- **Regras**: catálogo `R-001` a `R-018` da NT 008 v1.02, com testes sintéticos
  de caso conforme e caso violando para cada regra.
- **Relatório**: JSON e texto, com exit code `0` (sem falhas), `1` (ao menos
  uma regra `FAIL`) e `2` (erro de uso ou entrada).
- **Fixtures**: `fixtures/homologacao.xml` (NFS-e de homologação) e
  `fixtures/mutado_r018.pdf` (violação de R-018 detectada com evidência).
- **Documentação**: [`README.md`](../README.md), [`docs/regras.md`](regras.md),
  [`docs/release-v0.1.0.md`](release-v0.1.0.md),
  [`docs/verificacao.md`](verificacao.md), [`docs/m9-entrega.md`](m9-entrega.md)
  e [`docs/m9-verificacao-final.md`](m9-verificacao-final.md).

## Limitações e próximos passos

O escopo DONE-1.02 encerra somente a NT 008 v1.02. O suporte dual às versões
1.02 e 1.03 da NT (`--nt 1.02|1.03`, default `1.03`), o bloco do Simples
Nacional, o DANFSe Especial e as fixtures correspondentes permanecem nos marcos
M10–M13, ainda pendentes em [`NEXT.md`](../NEXT.md).
