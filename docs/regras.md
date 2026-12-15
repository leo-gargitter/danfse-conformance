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
| R-006 | 2.4.3 | erro | Cabeçalho contém "DANFSe v2.1" (1.03) ou "DANFSe v2.0" (1.02) e "Documento Auxiliar da NFS-e" em negrito, 9 pt, Arial |
| R-007 | 2.4.3 | erro | QR Code com ≥ 1,52×1,52 cm em X=17,48 cm / Y=1,67 cm |
| R-008 | 2.4.3 | erro | Texto complementar do QR em 3 linhas, 6 pt, Microsoft Sans Serif |
| R-009 | 2.4.3 | erro | Texto do QR aponta para `https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=` + chave |
| R-010 | 2.4.3 | erro | Com `<tpAmb>=2`, cabeçalho contém "NFS-e SEM VALIDADE JURÍDICA" em negrito 9 pt, vermelho |
| R-011 | 2.1.1/2.4.5 | erro | Chave de acesso impressa em bloco único com 50 dígitos |
| R-012 | 2.4 | erro | Títulos de bloco: 7 pt, negrito, Arial, caixa alta |
| R-013 | 2.4.2 | erro | Labels de campo: 6 pt, negrito (7 pt caixa alta nos campos do bloco 2.1.2) |
| R-014 | 2.4.3/2.4.4 | erro | Conteúdo: 7 pt, normal, Microsoft Sans Serif |
| R-015 | 2.1.x | erro | Campos mínimos por bloco presentes (Identificação, Prestador, Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS, Simples Nacional 2.1.11, Totais 2.1.12, Complementares 2.1.13, Canhoto 2.1.14 na NT 1.03) |
| R-016 | 2.3 | aviso | Supressões permitidas respeitadas (2.3.3: bloco Simples Nacional suprimível quando opSimpNac=1; blocos suprimidos trazem os textos de substituição; canhoto opcional) |
| R-017 | 2.1 | erro | Valores impressos conferem com o XML (CNPJ/CPF, número, datas, valores) e nada é inventado |
| R-018 | 2.4.5 | erro | Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5) |

## Detalhamento

### R-001 — Quantidade de páginas (NT 2.2)

O documento deve ter exatamente uma página.

### R-002 — Formato e orientação (NT 2.2.1)

A página deve estar em retrato e ter, no mínimo, A4 (210×297 mm, equivalentes a
595×842 pt), considerando a rotação declarada no PDF.

### R-003 — Margens (NT 2.2.2)

O corpo impresso (texto, linhas, retângulos e imagens) deve manter margens de
0,15 a 0,20 cm em relação à borda da página.

### R-004 — Espessura de bordas e linhas divisórias (NT 2.2.3)

A borda da página deve ter 1 pt e as linhas divisórias 0,5 pt.

### R-005 — Fundos cinza 5% (NT 2.2.3)

Cabeçalho, títulos de bloco, "Emitente da NFS-e" e "Valor Líquido da NFS-e +
IBS/CBS" devem ser impressos sobre fundo cinza 5%.

### R-006 — Texto do cabeçalho (NT 2.4.3)

O cabeçalho deve conter "DANFSe v2.1" (perfil NT 1.03, default) ou
"DANFSe v2.0" (perfil NT 1.02, `--nt 1.02`) e "Documento Auxiliar da NFS-e"
em negrito, 9 pt, fonte Arial.

### R-007 — Dimensão e posição do QR Code (NT 2.4.3)

O QR Code deve ter no mínimo 1,52×1,52 cm e estar posicionado em X=17,48 cm e
Y=1,67 cm.

### R-008 — Texto complementar do QR Code (NT 2.4.3)

O texto complementar do QR Code deve ter 3 linhas, 6 pt, fonte Microsoft Sans
Serif.

### R-009 — URL de consulta pública (NT 2.4.3)

O texto codificado no QR Code deve apontar para
`https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=` seguido da chave de
acesso.

### R-010 — Marca de homologação (NT 2.4.3)

Quando `<tpAmb>` for `2`, o cabeçalho deve conter "NFS-e SEM VALIDADE
JURÍDICA" em negrito, 9 pt, na cor vermelha.

### R-011 — Chave de acesso (NT 2.1.1/2.4.5)

A chave de acesso deve ser impressa em bloco único com 50 dígitos.

### R-012 — Títulos de bloco (NT 2.4)

Os títulos de bloco devem usar 7 pt, negrito, Arial e caixa alta.

### R-013 — Labels de campo (NT 2.4.2)

Os labels de campo devem usar 6 pt e negrito; nos campos do bloco 2.1.2,
7 pt e caixa alta.

### R-014 — Conteúdo dos campos (NT 2.4.3/2.4.4)

O conteúdo dos campos deve usar 7 pt, peso normal e fonte Microsoft Sans Serif.

### R-015 — Campos mínimos por bloco (NT 2.1.x)

Devem estar presentes os campos mínimos dos blocos Identificação, Prestador,
Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS,
Totais e Complementares. Na NT 1.03, o bloco 2.1.11 — Dados do Simples
Nacional (Receita Bruta, Alíquota Total do IBS, Valor Apurado do IBS,
Alíquota da CBS e Valor Apurado da CBS) também é exigido, salvo quando
`<opSimpNac> = 1` (Não Optante), hipótese em que pode ser suprimido; a
renumeração da 1.03 posiciona Valor Total em 2.1.12, Informações
Complementares em 2.1.13 e Canhoto em 2.1.14.

### R-016 — Supressões permitidas (NT 2.3)

Blocos formalmente suprimidos devem trazer os textos de substituição previstos;
o canhoto é opcional. Na NT 1.03, o item 2.3.3 permite suprimir o bloco
Simples Nacional quando `<opSimpNac> = 1`; nos demais casos o bloco é
obrigatório. Violações são reportadas como aviso.

### R-017 — Conferência com o XML (NT 2.1)

Os valores impressos (CNPJ/CPF, número, datas e valores) devem conferir com o
XML da NFS-e, sem dados inventados. Na NT 1.03, também são conferidos os
valores e alíquotas do Simples Nacional (`vReceitaBrutaSN`, `pIBSSN`,
`vIBSSN`, `pCBSSN`, `vCBSSN`) quando presentes no XML.

### R-018 — Posição e tamanho do bloco de identificação (NT 2.4.5)

Os campos do bloco de identificação devem respeitar posição e tamanho mínimo
da tabela 2.4.5.

## Severidade e exit code

- `erro` (`FAIL`) faz o `check` retornar exit code `1`.
- `aviso` (`FAIL`) também é contabilizado no relatório e retorna exit code `1`.
- `PASS` e `SKIP` não alteram o exit code.

Cada resultado do relatório inclui a evidência da checagem (ou da violação), permitindo
localizar o trecho do PDF ou o valor do XML que motivou o `FAIL`.

A lista vigente também pode ser consultada pela CLI:

```bash
danfse-conformidade rules
danfse-conformidade rules --json
```

## NT 008 v1.03

O validador aceita o perfil `--nt 1.02|1.03` (default `1.03`) e declara a versão aplicada no
campo `nt` do relatório. O marco M11 cobre o bloco **Dados do Simples Nacional**:

- **2.1.11 Dados do Simples Nacional** (título impresso "SIMPLES NACIONAL"): campos
  Receita Bruta no Simples Nacional, Alíquota Total do IBS no Simples Nacional, Valor
  Apurado do IBS no Simples Nacional, Alíquota da CBS no Simples Nacional e Valor Apurado
  da CBS no Simples Nacional. A renumeração da NT 1.03 posiciona Valor Total em 2.1.12,
  Informações Complementares em 2.1.13 e Canhoto em 2.1.14 (R-015).
- **2.3.3 Supressão do bloco Simples Nacional**: o bloco pode ser suprimido quando
  `<opSimpNac> = 1` (Não Optante); nos demais casos é obrigatório (R-016).
- **R-005/R-012/R-013** reconhecem o título e os labels do bloco Simples Nacional.
- **R-017** confere também os valores e alíquotas do Simples Nacional quando presentes no XML
  (`vReceitaBrutaSN`, `pIBSSN`, `vIBSSN`, `pCBSSN`, `vCBSSN`).

Os demais itens da NT 1.03 (DANFSe Especial, fixtures e documentação por versão) permanecem
nos marcos M12–M13 em `NEXT.md`.

## Referências

- `docs/nt-008-se-cgnfse-danfse-v1-02.pdf` — NT 008 v1.02 (14/07/2026), base da v0.1.0.
- `docs/nt-008-se-cgnfse-danfse-v1-03.pdf` — NT 008 v1.03 (02/12/2026), alvo dos marcos M10–M13.
