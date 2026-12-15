# Relatório do marco DONE-1.02

Consolidação do encerramento da NT 008 v1.02 do `danfse-conformidade`: todos os marcos
M1–M9 concluídos, suíte de testes verde e catálogo completo `R-001` a `R-018`.

## Marcos da NT 1.02

| Marco | Escopo | Status |
|---|---|---|
| M1 | bootstrap: `go.mod`, CLI `check`/`rules`, schema do relatório JSON, CI (build/vet/test) | `[x]` |
| M2 | cliente do gerador (`POST /api/danfse`) + runner local; fixture `homologacao.xml` | `[x]` |
| M3 | leitura de PDF: páginas, MediaBox, runs de texto, linhas, retângulos preenchidos, imagens | `[x]` |
| M4 | regras estruturais `R-001`..`R-005` com testes | `[x]` |
| M5 | regras de cabeçalho/QR `R-006`..`R-011` | `[x]` |
| M6 | regras de fonte/cor `R-012`..`R-014` | `[x]` |
| M7 | regras de campos e valores `R-015`..`R-017` | `[x]` |
| M8 | regra de posição/tamanho `R-018` e fixture mutado provando detecção | `[x]` |
| M9 | README/docs finais e release `v0.1.0` | `[x]` |

## Catálogo de regras (NT 008 v1.02)

| ID | Seção da NT | Severidade | Regra |
|---|---|---|---|
| R-001 | 2.2 | erro | PDF tem exatamente 1 página |
| R-002 | 2.2.1 | erro | Retrato, papel no mínimo A4 (210×297 mm = 595×842 pt) |
| R-003 | 2.2.2 | erro | Margens entre o corpo impresso e a borda: 0,15–0,20 cm |
| R-004 | 2.2.3 | erro | Borda da página 1 pt; linhas divisórias 0,5 pt |
| R-005 | 2.2.3 | erro | Cabeçalho, títulos de bloco, "Emitente da NFS-e" e "Valor Líquido da NFS-e + IBS/CBS" com fundo cinza 5% |
| R-006 | 2.4.3 | erro | Cabeçalho contém "DANFSe v2.0" e "Documento Auxiliar da NFS-e" em negrito, 9 pt, Arial |
| R-007 | 2.4.3 | erro | QR Code com ≥ 1,52×1,52 cm em X=17,48 cm / Y=1,67 cm |
| R-008 | 2.4.3 | erro | Texto complementar do QR em 3 linhas, 6 pt, Microsoft Sans Serif |
| R-009 | 2.4.3 | erro | Texto do QR aponta para `https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=` + chave |
| R-010 | 2.4.3 | erro | Com `<tpAmb>=2`, cabeçalho contém "NFS-e SEM VALIDADE JURÍDICA" em negrito 9 pt, vermelho |
| R-011 | 2.1.1/2.4.5 | erro | Chave de acesso impressa em bloco único com 50 dígitos |
| R-012 | 2.4 | erro | Títulos de bloco: 7 pt, negrito, Arial, caixa alta |
| R-013 | 2.4.2 | erro | Labels de campo: 6 pt, negrito (7 pt caixa alta nos campos do bloco 2.1.2) |
| R-014 | 2.4.3/2.4.4 | erro | Conteúdo: 7 pt, normal, Microsoft Sans Serif |
| R-015 | 2.1.x | erro | Campos mínimos por bloco presentes (Identificação, Prestador, Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS, Totais, Complementares) |
| R-016 | 2.3 | aviso | Supressões permitidas respeitadas (blocos suprimidos trazem os textos de substituição; canhoto opcional) |
| R-017 | 2.1 | erro | Valores impressos conferem com o XML (CNPJ/CPF, número, datas, valores) e nada é inventado |
| R-018 | 2.4.5 | erro | Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5) |

O detalhamento de cada regra está em [`regras.md`](regras.md).

## Critérios de aceite do projeto

- `danfse-conformidade check --xml fixtures/homologacao.xml --generator URL` gera relatório
  com todas as regras `PASS`: exercitado pelos testes do runner/CLI e pelos testes de
  aceitação das regras com PDFs sintéticos.
- Um relatório com ao menos uma regra falha para um PDF mutado
  (`fixtures/mutado_r018.pdf`) retorna exit code `1` e aponta a regra violada com evidência:
  coberto pelos testes de aceitação de `R-018` e pela CLI.
- `go test ./...` verde; CI (build, vet, test); release `v0.1.0` com binários.
- Documentação: `README.md` com uso e `docs/regras.md` listando cada regra com a seção da
  NT.

## Verificação (2026-12-15)

```text
$ go build ./...
(sem saída, exit 0)

$ go vet ./...
(sem saída, exit 0)

$ go test -count=1 ./...
ok  github.com/leo-gargitter/danfse-conformidade/cmd/danfse-conformidade
ok  github.com/leo-gargitter/danfse-conformidade/fixtures
ok  github.com/leo-gargitter/danfse-conformidade/internal/generator
ok  github.com/leo-gargitter/danfse-conformidade/internal/pdf
ok  github.com/leo-gargitter/danfse-conformidade/internal/report
ok  github.com/leo-gargitter/danfse-conformidade/internal/rules
ok  github.com/leo-gargitter/danfse-conformidade/internal/runner

$ grep -q '^- \[x\] DONE-1.02' NEXT.md
(exit 0)
```

A conferência adicional confirmou `gofmt -l .` sem pendências, `rules` listando as 18
regras (`R-001` a `R-018`) e `version` imprimindo `danfse-conformidade 0.1.0`.

## Próximos passos

O suporte dual às NTs 1.02 e 1.03 (`--nt 1.02|1.03`, default `1.03`) permanece nos marcos
M10–M13 registrados em [`../NEXT.md`](../NEXT.md).
