# Changelog

## Não publicado — suporte dual NT 008 v1.02 + v1.03 (DONE-1.03)

### Adicionado

- Perfis de regras parametrizados por versão da NT: `--nt 1.02|1.03` (default `1.03`),
  com relatório declarando a NT aplicada (`nt` no JSON e `NT aplicada:` no texto).
- Cabeçalho "DANFSe v2.1" no perfil 1.03 (versus "DANFSe v2.0" no 1.02).
- Bloco 2.1.11 — Dados do Simples Nacional, renumeração 2.1.12–2.1.14 e supressão 2.3.3.
- DANFSe Especial (seção 3 e Anexo II).
- Fixtures e documentação por versão (`homologacao_nt102.xml`, `homologacao_nt103.xml`,
  `cabecalho_nt102.pdf`, `cabecalho_nt103.pdf`, `docs/regras.md`, `docs/done-1.03.md`).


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
