# Marcos (o loop de 30 min pega o primeiro `[ ]`)

- [x] M1 — bootstrap: go.mod, CLI `check`/`rules`, schema do relatório JSON, CI (build/vet/test)
- [x] M2 — cliente do gerador (`POST /api/danfse`) + runner local; fixture `homologacao.xml` de NFS-e
- [x] M3 — leitura de PDF: páginas, MediaBox, runs de texto (fonte/tamanho/cor/posição), linhas (largura), retângulos preenchidos, imagens
- [x] M4 — regras estruturais R-001..R-005 com testes
- [x] M5 — regras de cabeçalho/QR R-006..R-011
- [ ] M6 — regras de fonte/cor R-012..R-014
- [ ] M7 — regras de campos e valores R-015..R-017
- [ ] M8 — regra de posição/tamanho R-018 (tabela 2.4.5) e fixture mutado provando detecção
- [ ] M9 — README/docs finais e release v0.1.0
- [ ] DONE — todos os anteriores marcados e `go test ./...` verde
