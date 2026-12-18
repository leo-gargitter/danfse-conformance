# Catálogo de regras

Catálogo `R-001`..`R-018` implementado em `internal/rules/catalog.go`, com perfis
parametrizados para a NT 008 **v1.02** (14/07/2026) e **v1.03** (02/12/2026). A CLI
seleciona o perfil com `--nt 1.02|1.03` (default `1.03`) e declara a versão aplicada no
campo `nt` do relatório JSON e na linha `NT aplicada: ...` do relatório em texto.

## Regras por versão

### NT 008 v1.02 (14/07/2026)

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
| R-018 | 2.4.5 | erro | Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5; no DANFSe Especial: formulário/Anexo II, seção 3.2) |

### NT 008 v1.03 (02/12/2026)

| ID | Seção da NT | Severidade | Regra |
|---|---|---|---|
| R-001 | 2.2 | erro | PDF tem exatamente 1 página |
| R-002 | 2.2.1 | erro | Retrato, papel no mínimo A4 (210×297 mm = 595×842 pt) |
| R-003 | 2.2.2 | erro | Margens entre o corpo impresso e a borda: 0,15–0,20 cm |
| R-004 | 2.2.3 | erro | Borda da página 1 pt; linhas divisórias 0,5 pt |
| R-005 | 2.2.3 | erro | Cabeçalho, títulos de bloco, "Emitente da NFS-e", "Valor Líquido da NFS-e + IBS/CBS" e "Dados do Simples Nacional" com fundo cinza 5% |
| R-006 | 2.4.3 | erro | Cabeçalho contém "DANFSe v2.1" e "Documento Auxiliar da NFS-e" em negrito, 9 pt, Arial; no DANFSe Especial: "DANFSe Especial v1.0", "Operação Não Sujeita ao ISSQN" 8 pt e ambiente 6 pt |
| R-007 | 2.4.3 | erro | QR Code com ≥ 1,52×1,52 cm em X=17,48 cm / Y=1,67 cm |
| R-008 | 2.4.3 | erro | Texto complementar do QR em 3 linhas, 6 pt, Microsoft Sans Serif |
| R-009 | 2.4.3 | erro | Texto do QR aponta para `https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=` + chave |
| R-010 | 2.4.3 | erro | Com `<tpAmb>=2`, cabeçalho contém "NFS-e SEM VALIDADE JURÍDICA" em negrito 9 pt, vermelho |
| R-011 | 2.1.1/2.4.5 | erro | Chave de acesso impressa em bloco único com 50 dígitos |
| R-012 | 2.4 | erro | Títulos de bloco: 7 pt, negrito, Arial, caixa alta |
| R-013 | 2.4.2 | erro | Labels de campo: 6 pt, negrito (7 pt caixa alta nos campos do bloco 2.1.2) |
| R-014 | 2.4.3/2.4.4 | erro | Conteúdo: 7 pt, normal, Microsoft Sans Serif |
| R-015 | 2.1.x | erro | Campos mínimos por bloco presentes (Identificação, Prestador, Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS, Simples Nacional 2.1.11, Totais 2.1.12, Complementares 2.1.13, Canhoto 2.1.14; 2.1.3 regApIBSCBSSN e 2.1.7 cAtvSN suprimíveis se ausentes no XML; na 1.03: Total de Ajustes (Deduções/Reduções) 2.1.8, OPERAÇÃO NÃO SUJEITA AO ISSQN, Contribuições Sociais – Retidas, PIS/COFINS de apuração própria até competência 2026, ordem fixa das Informações Complementares com Inf. Imóvel - CIB/CEP, Insc. Imob. e Alíquota no Simples Nacional nos tributos aproximados; no DANFSe Especial: seção 3.1.1–3.1.6) |
| R-016 | 2.3 | aviso | Supressões permitidas respeitadas (2.3.3: bloco Simples Nacional suprimível quando opSimpNac=1; blocos suprimidos trazem os textos de substituição; canhoto opcional; no DANFSe Especial: seção 3.3 e notas do item 3.4.1) |
| R-017 | 2.1 | erro | Valores impressos conferem com o XML (CNPJ/CPF, número, datas, valores, inclusive valores e alíquotas do Simples Nacional, descrições de regApIBSCBSSN e cAtvSN e DANFSe Especial; na 1.03: Total de Ajustes, Ajustes da Base de Cálculo sem sinal algébrico, Contribuições Sociais – Retidas somadas, PIS/COFINS por competência e Valor Líquido da NFS-e + IBS/CBS quando não há grupo IBS/CBS na DPS) e nada é inventado |
| R-018 | 2.4.5 | erro | Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5; no DANFSe Especial: formulário/Anexo II, seção 3.2) |

### Diferenças entre 1.02 e 1.03

| Item | NT 1.02 | NT 1.03 |
|---|---|---|
| Cabeçalho (R-006, NT 2.4.3) | "DANFSe v2.0" | "DANFSe v2.1" |
| Bloco 2.1.11 | não existe | "Dados do Simples Nacional" (Receita Bruta, alíquotas e valores apurados de IBS e CBS) |
| Renumeração | Valor Total, Informações Complementares e Canhoto sem deslocamento | Valor Total 2.1.12, Informações Complementares 2.1.13, Canhoto 2.1.14 |
| Supressão (R-016, NT 2.3) | 2.3.1/2.3.2 | 2.3.2 cita `<indDest> = 0` e 2.3.3 permite suprimir o bloco Simples Nacional quando `<opSimpNac> = 1` |
| Valores conferidos (R-017) | valores gerais | inclui `vReceitaBrutaSN`, `pIBSSN`, `vIBSSN`, `pCBSSN`, `vCBSSN` e as descrições de `regApIBSCBSSN` e `cAtvSN` (2.1.3/2.1.7) |
| Seção 3 — DANFSe Especial | não existe | campos 3.1, formulário 3.2, supressões 3.3 e fontes 3.4, com Anexo II |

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
IBS/CBS" devem ser impressos sobre fundo cinza 5%. Na NT 1.03, o título
"SIMPLES NACIONAL" (bloco 2.1.11) também exige o fundo cinza 5%.

### R-006 — Texto do cabeçalho (NT 2.4.3)

O cabeçalho deve conter "DANFSe v2.0" no perfil NT 1.02 (`--nt 1.02`) ou
"DANFSe v2.1" no perfil NT 1.03 (`--nt 1.03`, default), além de "Documento
Auxiliar da NFS-e", em negrito, 9 pt, fonte Arial.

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

A chave de acesso deve ser impressa em bloco único com 50 dígitos. Texto branco
(RGB ≥ 0,99 em todos os canais) e texto fora da MediaBox não contam como
conteúdo impresso; quando presentes, são ignorados e reportados na evidência.

### R-012 — Títulos de bloco (NT 2.4)

Os títulos de bloco devem usar 7 pt, negrito, Arial e caixa alta. Na NT 1.03,
inclui o título "SIMPLES NACIONAL".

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
Complementares em 2.1.13 e Canhoto em 2.1.14. Na NT 1.03, o bloco Prestador
(2.1.3) exige o regime de apuração IBS/CBS no Simples (tag `regApIBSCBSSN`,
label "REG. APUR. TRIBUTÁRIA PELO SN PARA IBS/CBS") e o bloco Serviço (2.1.7)
exige a descrição do código da atividade do Simples (tag `cAtvSN`, label
"CÓDIGO DA ATIVIDADE DO SIMPLES NACIONAL"), ambos suprimíveis quando ausentes
no XML. Na NT 1.02 não há bloco do Simples Nacional, nem renumeração, nem
esses campos.

Na NT 1.03, R-015 também verifica os rótulos e condições do bloco ISSQN
("Total de Ajustes (Deduções/Reduções)" e "OPERAÇÃO NÃO SUJEITA AO ISSQN" quando
não sujeito), do bloco Federal ("Contribuições Sociais – Retidas", PIS/COFINS
de apuração própria somente até competência 2026) e das Informações
Complementares (ordem fixa, "Inf. Imóvel - CIB/CEP", "Insc. Imob." e
"Alíquota no Simples Nacional" nos tributos aproximados).

### R-016 — Supressões permitidas (NT 2.3)

Blocos formalmente suprimidos devem trazer os textos de substituição previstos;
o canhoto é opcional. Na NT 1.03, o item 2.3.3 permite suprimir o bloco
Simples Nacional quando `<opSimpNac> = 1`; nos demais casos o bloco é
obrigatório, e o item 2.3.2 passa a citar explicitamente `<indDest> = 0`.
Violações são reportadas como aviso.

### R-017 — Conferência com o XML (NT 2.1)

Os valores impressos (CNPJ/CPF, número, datas e valores) devem conferir com o
XML da NFS-e, sem dados inventados. Texto branco (RGB ≥ 0,99 em todos os
canais) e texto fora da MediaBox não contam como conteúdo impresso; quando
presentes, são ignorados e reportados na evidência. Na NT 1.03, também são conferidos os
valores e alíquotas do Simples Nacional (`vReceitaBrutaSN`, `pIBSSN`,
`vIBSSN`, `pCBSSN`, `vCBSSN`) e as descrições correspondentes às tags
`regApIBSCBSSN` (2.1.3) e `cAtvSN` (2.1.7) quando presentes no XML; o perfil
1.02 ignora esses campos.

Na NT 1.03, R-017 também confere o Total de Ajustes (soma dos ajustes ISSQN e
IBS/CBS), os Ajustes da Base de Cálculo impressos sem sinal algébrico, a soma
das Contribuições Sociais – Retidas (incluindo PIS/COFINS retidos quando
`tpRetPisCofins = 1`), a competência máxima de 2026 para PIS/COFINS de apuração
própria e o Valor Líquido da NFS-e + IBS/CBS refletindo `vLiq` quando a DPS não
traz o grupo `IBSCBS`.

### R-018 — Posição e tamanho do bloco de identificação (NT 2.4.5)

Os campos do bloco de identificação devem respeitar posição e tamanho mínimo
da tabela 2.4.5. No DANFSe Especial, a regra verifica o formulário/Anexo II
(seção 3.2): presença e ordem dos blocos, ausência do bloco de Tributação
Municipal (ISSQN) e do Indicador Municipal (Inscrição) dos participantes.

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
danfse-conformidade rules --nt 1.02 --json
```

## Fixtures por versão

- `fixtures/homologacao_nt102.xml` — NFS-e de homologação para o perfil NT 1.02
  (`opSimpNac = 1`, sem dados do Simples Nacional).
- `fixtures/homologacao_nt103.xml` — NFS-e de homologação para o perfil NT 1.03
  (`opSimpNac = 2`, com `vReceitaBrutaSN`, `pIBSSN`, `vIBSSN`, `pCBSSN` e `vCBSSN`).
- `fixtures/cabecalho_nt102.pdf` — PDF de cabeçalho "DANFSe v2.0" (conforme na 1.02,
  viola R-006 na 1.03).
- `fixtures/cabecalho_nt103.pdf` — PDF de cabeçalho "DANFSe v2.1" (conforme na 1.03,
  viola R-006 na 1.02).
- `fixtures/homologacao.xml` e `fixtures/mutado_r018.pdf` — fixture geral e PDF mutado
  que viola R-018.

## NT 008 v1.03 — DANFSe Especial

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
  (`vReceitaBrutaSN`, `pIBSSN`, `vIBSSN`, `pCBSSN`, `vCBSSN`), além das descrições de
  `regApIBSCBSSN` (2.1.3) e `cAtvSN` (2.1.7).
- **M15 — dados do prestador/serviço (2.1.3/2.1.7)**: o bloco Prestador deve exibir o
  regime de apuração IBS/CBS no Simples (label "REG. APUR. TRIBUTÁRIA PELO SN PARA
  IBS/CBS", tag `regApIBSCBSSN`) e o bloco Serviço a descrição do código da atividade do
  Simples (label "CÓDIGO DA ATIVIDADE DO SIMPLES NACIONAL", tag `cAtvSN`), ambos
  suprimíveis quando ausentes no XML (R-015) e conferidos contra o XML (R-017).

### DANFSe Especial (NT 1.03, seção 3 e Anexo II)

O DANFSe Especial é reconhecido pelo cabeçalho "DANFSe Especial v1.0" ou pela presença
de grupos do DANFSe Especial no XML (`imovel`/`gLocacao`/`gUnidImob`, `bensMoveis`,
`condominios`/`gCobranca`/`gDesconto`). As regras do catálogo passam a cobrir:

- **3.1 Campos (R-015/R-017)** — blocos do DANFSe Padrão aplicáveis (Identificação,
  Fornecedor/Prestador, Adquirente/Tomador, Destinatário, Intermediário, Tributação
  Federal exceto CBS, IBS/CBS, Simples Nacional 2.1.11 e Canhoto opcional) e os blocos
  novos: 3.1.1 Dados da Operação / Fornecimento; 3.1.2 Imóveis Objeto da Operação;
  3.1.3 Bens Móveis Objeto da Operação; 3.1.4 Operações de Condomínios; 3.1.5 Valor
  Total da NFS-e; 3.1.6 Informações Complementares com Totais Aproximados dos Tributos
  obrigatórios e `NFS-e Subst.:` quando houver `chSubstda`. Os valores monetários,
  alíquotas e datas específicos são conferidos com o XML (R-017).
- **3.2 Formulário / Anexo II (R-018)** — ordem dos blocos conforme a tabela 3.4.1 e o
  Anexo II; não exibição do bloco ISSQN, do texto "TRIBUTAÇÃO MUNICIPAL (ISSQN) -
  OPERAÇÃO NÃO SUJEITA AO ISSQN" no corpo nem de Inscrição Municipal dos participantes.
- **3.3 Supressões e Modificações (R-016)** — textos de não identificação
  (`TOMADOR/ADQUIRENTE DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e`,
  `DESTINATÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e`,
  `INTERMEDIÁRIO DA OPERAÇÃO NÃO IDENTIFICADO NA NFS-e`), destinatário igual ao
  tomador (`indDest=0`), supressão do Simples Nacional quando `opSimpNac=1`, linha de
  e-mail suprimível (nota 1), canhoto opcional (nota 11) e limites de 5/10 registros
  com "(...)" (notas 5 e 6).
- **3.4 Padrões de caracteres (R-006/R-005/R-012/R-013/R-014)** — cabeçalho com
  "DANFSe Especial v1.0" e "Documento Auxiliar da NFS-e" em Arial negrito 9 pt,
  "Operação Não Sujeita ao ISSQN" em Microsoft Sans Serif normal 8 pt, tipo de ambiente
  em Microsoft Sans Serif normal 6 pt e marca "NFS-e SEM VALIDADE JURÍDICA" (tpAmb=2)
  em Arial negrito 9 pt vermelho; títulos de bloco, labels e conteúdos seguem os padrões
  do item 2.4 no que couber.

Os itens de fixtures, testes e documentação por versão foram entregues no marco M13 em
`NEXT.md`.

## Referências

- `docs/nt-008-se-cgnfse-danfse-v1-02.pdf` — NT 008 v1.02 (14/07/2026).
- `docs/nt-008-se-cgnfse-danfse-v1-03.pdf` — NT 008 v1.03 (02/12/2026).
