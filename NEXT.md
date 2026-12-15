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
- [ ] DONE-1.02 — todos os marcos da NT 1.02 marcados, `go test ./...` verde e relatório completo

## NT 1.03 (02/12/2026) — começar somente após DONE-1.02

- [ ] M10 — perfil de versão: `--nt 1.02|1.03` (default 1.03), cabeçalho "DANFSe v2.1" na 1.03 vs "DANFSe v2.0" na 1.02 [NT 2.4.3]
- [ ] M11 — bloco "Dados do Simples Nacional" (2.1.11 na 1.03, com renumeração 2.1.12 Valor Total, 2.1.13 Infos Complementares, 2.1.14 Canhoto) e supressão 2.3.3 quando opSimpNac=1
- [ ] M12 — DANFSe Especial (seção 3: 3.1 campos, 3.2 formulário, 3.3 supressões, 3.4 fontes) e Anexo II
- [ ] M13 — fixtures e testes das duas versões (1.02 e 1.03); `docs/regras.md` por versão; relatório declara a versão da NT aplicada
- [ ] DONE-1.03 — os dois perfis verdes e documentados
