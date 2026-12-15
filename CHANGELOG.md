# Changelog

## v0.1.0 — 2026-12-15

Primeira versão do validador independente do DANFSe, cobrindo a NT 008 v1.02.

### Adicionado

- CLI `danfse-conformidade` com os comandos `check`, `rules` e `version`, incluindo as
  flags `--stc` e `--canhoto`.
- Cliente HTTP do gerador oficial (`POST /api/danfse`) e modo subprocesso.
- Leitura independente de PDF: páginas, MediaBox, textos (fonte, tamanho, cor, posição),
  linhas, retângulos preenchidos e imagens.
- Catálogo de regras `R-001` a `R-018` com severidade, seção da NT, descrição e evidência.
- Relatório JSON (`schema_version` 1) e texto, com exit code `0`/`1`/`2`.
- Fixture `fixtures/homologacao.xml` e PDF mutado `fixtures/mutado_r018.pdf`.
- CI (build, vet, test) e workflow de release com binários estáticos, checksums SHA-256
  e artefatos para Linux, macOS e Windows (amd64 e arm64).
- Documentação em `README.md`, `docs/regras.md` e guia de release em `docs/release-v0.1.0.md`.

### Limitações conhecidas

- Suporte dual às versões 1.02 e 1.03 da NT (`--nt 1.02|1.03`) previsto para os marcos
  M10–M13 em `NEXT.md`.
