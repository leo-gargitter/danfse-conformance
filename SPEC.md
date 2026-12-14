# danfse-conformance — especificação

## Objetivo

Dado um XML de NFS-e, gerar o DANFSe com o serviço oficial e julgar, de forma **independente**,
se o PDF adere à NT 008 v1.02. O validador não importa código do gerador: lê o PDF final e o XML
de entrada e compara com as regras da nota técnica.

## Arquitetura (Go, CGO_ENABLED=0)

- `cmd/danfse-conformance` — CLI: `check --xml F --generator URL [--report F] [--json]`, `rules` (lista o catálogo).
- `internal/generator` — cliente HTTP `POST /api/danfse` (content-type application/xml; query `stc`, `canhoto`) + modo subprocesso.
- `internal/pdf` — leitura do PDF: páginas, MediaBox, runs de texto (texto, fonte, tamanho, cor, x/y), operadores de linha (largura), retângulos preenchidos (cor), imagens (QR).
- `internal/rules` — catálogo `R-*` com: id, seção da NT, severidade (erro/aviso), descrição, função de checagem recebendo (pdfDoc, xmlNfse).
- `internal/report` — relatório JSON + texto; exit code.

## Catálogo de regras (v1, extraído da NT)

| id | NT | regra |
|---|---|---|
| R-001 | 2.2 | PDF tem exatamente 1 página |
| R-002 | 2.2.1 | Retrato, papel no mínimo A4 (210×297 mm = 595×842 pt) |
| R-003 | 2.2.2 | Margens entre o corpo impresso e a borda: 0,15–0,20 cm |
| R-004 | 2.2.3 | Borda da página 1 pt; linhas divisórias 0,5 pt |
| R-005 | 2.2.3 | Cabeçalho, títulos de bloco, "Emitente da NFS-e" e "Valor Líquido da NFS-e + IBS/CBS" com fundo cinza 5% |
| R-006 | 2.4.3 | Cabeçalho contém "DANFSe v2.0" e "Documento Auxiliar da NFS-e" em negrito, 9 pt, Arial |
| R-007 | 2.4.3 | QR Code com ≥ 1,52×1,52 cm em X=17,48 cm / Y=1,67 cm |
| R-008 | 2.4.3 | Texto complementar do QR em 3 linhas, 6 pt, Microsoft Sans Serif |
| R-009 | 2.4.3 | Texto do QR aponta para `https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=` + chave |
| R-010 | 2.4.3 | Com `<tpAmb>=2`, cabeçalho contém "NFS-e SEM VALIDADE JURÍDICA" em negrito 9 pt, vermelho |
| R-011 | 2.1.1/2.4.5 | Chave de acesso impressa em bloco único com 50 dígitos |
| R-012 | 2.4 | Títulos de bloco: 7 pt, negrito, Arial, caixa alta |
| R-013 | 2.4.2 | Labels de campo: 6 pt, negrito (7 pt caixa alta nos campos do bloco 2.1.2) |
| R-014 | 2.4.3/2.4.4 | Conteúdo: 7 pt, normal, Microsoft Sans Serif |
| R-015 | 2.1.x | Campos mínimos por bloco presentes (Identificação, Prestador, Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS, Totais, Complementares) |
| R-016 | 2.3 | Supressões permitidas respeitadas (blocos suprimidos trazem os textos de substituição; canhoto opcional) |
| R-017 | 2.1 | Valores impressos conferem com o XML (CNPJ/CPF, número, datas, valores) e nada é inventado |
| R-018 | 2.4.5 | Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5) |

Cada regra tem teste próprio com PDF sintético (fixture) — caso conforme e caso violando.

## Critérios de aceite do projeto

- `danfse-conformance check --xml fixtures/homologacao.xml --generator URL` gera relatório com todas as regras `PASS`.
- Um relatório onde ao menos uma regra falha para um PDF mutado (fixture inválido) → exit code 1, e a regra violada é apontada com evidência.
- `go test ./...` verde; CI (build, vet, test); release tag v0.1.0 com binários.
- Documentação: README com uso e `docs/regras.md` listando cada regra com a seção da NT.
