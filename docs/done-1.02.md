# Relatório do marco DONE-1.02

O marco **DONE-1.02** consolida a conclusão de todos os marcos da NT 008 v1.02
(`M1` a `M9`) do `danfse-conformidade`. A implementação cobre o catálogo completo
`R-001` a `R-018`, com relatório JSON/texto, CLI, fixtures, documentação e release
`v0.1.0`.

## Marcos concluídos

- [x] M1 — bootstrap: `go.mod`, CLI `check`/`rules`, schema do relatório JSON e CI.
- [x] M2 — cliente do gerador (`POST /api/danfse`), runner local e fixture `homologacao.xml`.
- [x] M3 — leitura independente de PDF (páginas, MediaBox, textos, linhas, retângulos, imagens).
- [x] M4 — regras estruturais `R-001`..`R-005` com testes.
- [x] M5 — regras de cabeçalho/QR `R-006`..`R-011` com testes.
- [x] M6 — regras de fonte/cor `R-012`..`R-014` com testes.
- [x] M7 — regras de campos e valores `R-015`..`R-017` com testes.
- [x] M8 — regra de posição/tamanho `R-018` e fixture mutado `mutado_r018.pdf`.
- [x] M9 — README/docs finais e release `v0.1.0`.

## Catálogo de regras

Todas as 18 regras da NT 008 v1.02 estão implementadas, documentadas em
[`docs/regras.md`](regras.md) e cobertas por testes com PDFs sintéticos (caso conforme e
caso violando):

- Estruturais: `R-001` (páginas), `R-002` (formato), `R-003` (margens), `R-004` (bordas e
  linhas), `R-005` (fundos cinza 5%).
- Cabeçalho e QR Code: `R-006` (cabeçalho), `R-007` (QR Code), `R-008` (texto complementar
  do QR), `R-009` (URL do QR), `R-010` (sem validade jurídica), `R-011` (chave de acesso).
- Tipografia: `R-012` (títulos de bloco), `R-013` (labels), `R-014` (conteúdo).
- Campos e valores: `R-015` (campos mínimos por bloco), `R-016` (supressões permitidas),
  `R-017` (valores conferem com o XML), `R-018` (posição/tamanho na tabela 2.4.5).

## Relatório da CLI

`danfse-conformidade check` produz relatório JSON (`schema_version` `1`) e texto com uma
entrada por regra (`PASS`/`FAIL`/`SKIP`), seção da NT, severidade, descrição e evidência,
além do resumo `pass`/`fail`/`skip` e exit code `0`/`1`/`2`. O exemplo de uso e o formato
estão em [`README.md`](../README.md), e o roteiro de verificação em
[`docs/verificacao.md`](verificacao.md).

## Critérios de aceite

Executados a partir da raiz do repositório:

```bash
go build ./...
go vet ./...
go test -count=1 ./...
grep -q '^- \[x\] DONE-1.02' NEXT.md
```

Todos os comandos passaram com código de saída `0` em 15/12/2026: build e vet sem erros,
testes verdes em todos os pacotes e o marco `DONE-1.02` marcado como concluído em
[`NEXT.md`](../NEXT.md). A conferência adicional confirmou `gofmt -l .` sem pendências,
`version` imprimindo `danfse-conformidade 0.1.0` e `rules --json` listando as 18 regras
(`R-001` a `R-018`).

## Documentação relacionada

- [`README.md`](../README.md) — instalação, uso, flags, relatório e release.
- [`docs/regras.md`](regras.md) — catálogo completo com seção da NT.
- [`docs/release-v0.1.0.md`](release-v0.1.0.md) — conteúdo e limitações da release.
- [`docs/verificacao.md`](verificacao.md) — roteiro de verificação da release.
- [`docs/m9-entrega.md`](m9-entrega.md) — entrega do marco M9.
- [`CHANGELOG.md`](../CHANGELOG.md) — histórico da versão `v0.1.0`.
- [`NEXT.md`](../NEXT.md) — status dos marcos.
- [`docs/nt-008-se-cgnfse-danfse-v1-02.pdf`](nt-008-se-cgnfse-danfse-v1-02.pdf) — Nota
  Técnica Nº 008 v1.02.
