# Catálogo de regras

Regras da NT 008 v1.02 implementadas em `internal/rules/catalog.go`. A coluna de seção
indica o item da Nota Técnica Nº 008 – v1.02 (14/07/2026) que fundamenta a regra.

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

## Severidade e exit code

- `erro` (`FAIL`) faz o `check` retornar exit code `1`.
- `aviso` (`FAIL`) também é contabilizado no relatório e retorna exit code `1`.
- `PASS` e `SKIP` não alteram o exit code.

A lista vigente também pode ser consultada pela CLI:

```bash
danfse-conformidade rules
danfse-conformidade rules --json
```

## NT 008 v1.03

O suporte dual às versões 1.02 e 1.03 da NT (`--nt 1.02|1.03`, default `1.03`) está previsto
nos marcos M10–M13 em `NEXT.md`. A v0.1.0 cobre a NT 008 v1.02.
