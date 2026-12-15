# Entrega do marco M9 — release v0.1.0

O marco M9 consolida a documentação final e a release **v0.1.0** do
`danfse-conformidade`, cobrindo o catálogo completo da NT 008 v1.02
(`R-001` a `R-018`). A release é publicada a partir da tag anotada `v0.1.0`.

## Documentação publicada

- [`README.md`](../README.md) — instalação, uso da CLI, modos do gerador,
  relatório, código de saída e referências da release.
- [`docs/regras.md`](regras.md) — catálogo completo com seção da NT,
  severidade e detalhamento de cada regra.
- [`docs/release-v0.1.0.md`](release-v0.1.0.md) — conteúdo e limitações da
  release.
- [`docs/verificacao.md`](verificacao.md) — roteiro de verificação da release.
- [`docs/m9-verificacao-final.md`](m9-verificacao-final.md) — verificação final do
  marco M9.
- [`CHANGELOG.md`](../CHANGELOG.md) — histórico da versão v0.1.0.

## Release

- Workflow `.github/workflows/release.yml` publica os artefatos com GoReleaser
  ao empurrar uma tag `v*`.
- Configuração `.goreleaser.yaml` compila binários estáticos (`CGO_ENABLED=0`)
  para `linux`, `darwin` e `windows` em `amd64` e `arm64`, injetando a versão
  da tag em `main.Version`.
- `task release` valida build, vet, testes e lint antes de criar a tag anotada
  `v0.1.0`.

## Critérios de aceite

O roteiro completo de verificação está em [`verificacao.md`](verificacao.md).

- `go build ./...`
- `go vet ./...`
- `go test -count=1 ./...`
- `grep -q '^- \[x\] M9' NEXT.md`

O marco está registrado como concluído em [`NEXT.md`](../NEXT.md); o suporte
dual às NT 1.02 e 1.03 permanece nos marcos seguintes (M10–M13).

Verificação executada na entrega: `go build ./...`, `go vet ./...` e
`go test -count=1 ./...` verdes, com `NEXT.md` marcando `M9` como concluído.

Revalidado sobre a branch `main` atual: build, vet, testes e a marcação de `M9`
em `NEXT.md` permanecem conformes.

Revalidação final em 15/12/2026: `gofmt`, build, vet, testes e a marcação de `M9`
em `NEXT.md` conferidos no branch de entrega, sem alterações pendentes.
