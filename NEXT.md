# Marcos (o loop de 30 min pega o primeiro `[ ]`)

- [x] M1 — bootstrap: go.mod, CLI `check`/`rules`, schema do relatório JSON, CI (build/vet/test)
- [x] M2 — cliente do gerador (`POST /api/danfse`) + runner local; fixture `homologacao.xml` de NFS-e
- [x] M3 — leitura de PDF: páginas, MediaBox, runs de texto (fonte/tamanho/cor/posição), linhas (largura), retângulos preenchidos, imagens
- [x] M4 — regras estruturais R-001..R-005 com testes
- [x] M5 — regras de cabeçalho/QR R-006..R-011
- [x] M6 — regras de fonte/cor R-012..R-014
- [x] M7 — regras de campos e valores R-015..R-017
- [x] M8 — regra de posição/tamanho R-018 (tabela 2.4.5) e fixture mutado provando detecção
- [x] M9 — README/docs finais e release v0.1.0
- [x] DONE-1.02 — todos os marcos da NT 1.02 marcados, `go test ./...` verde e relatório completo

## NT 1.03 (02/12/2026) — começar somente após DONE-1.02

- [x] M10 — perfil de versão: `--nt 1.02|1.03` (default 1.03), cabeçalho "DANFSe v2.1" na 1.03 vs "DANFSe v2.0" na 1.02 [NT 2.4.3]
- [x] M11 — bloco "Dados do Simples Nacional" (2.1.11 na 1.03, com renumeração 2.1.12 Valor Total, 2.1.13 Infos Complementares, 2.1.14 Canhoto) e supressão 2.3.3 quando opSimpNac=1
- [x] M12 — DANFSe Especial (seção 3: 3.1 campos, 3.2 formulário, 3.3 supressões, 3.4 fontes) e Anexo II
- [x] M13 — fixtures e testes das duas versões (1.02 e 1.03); `docs/regras.md` por versão; relatório declara a versão da NT aplicada
- [x] DONE-1.03 — os dois perfis verdes e documentados

## Revisão de cobertura da NT 1.03 (gap analysis de 15/12/2026)

- [x] M14 — regras de rótulo/valor da 1.03: "Total de Ajustes (Deduções/Reduções)" no bloco ISSQN (2.1.8), "Ajustes da Base de Cálculo" impresso sem sinal algébrico (2.1.10), PIS/Cofins de apuração própria só até competência 2026 e retidas somadas em "Contribuições Sociais – Retidas" (2.1.9), "OPERAÇÃO NÃO SUJEITA AO ISSQN" quando não sujeito (2.1.8), ordem fixa das informações complementares com "Inf. Imóvel - CIB/CEP" e "Insc. Imob." e "Alíquota no Simples Nacional" nos tributos aproximados (2.1.13), valor líquido quando não há grupo IBS/CBS (2.1.12)
- [x] M15 — regras de dados do prestador/serviço da 1.03: regime de apuração IBS/CBS no Simples no bloco Prestador (2.1.3, tag regApIBSCBSSN) e descrição do código da atividade do Simples no bloco Serviço (2.1.7, tag cAtvSN), ambos suprimíveis se ausentes
- [x] DONE-1.03-REV — revisão de cobertura verde nas duas versões
