# Verificação final do marco M9

Este documento consolida a verificação da entrega do marco M9 (README/docs finais e
release `v0.1.0`).

## Critérios de aceite

Execute a partir da raiz do repositório:

```bash
go build ./...
go vet ./...
go test -count=1 ./...
grep -q '^- \[x\] M9' NEXT.md
```

Todos os comandos devem terminar com código de saída `0`.

## Conferência da documentação e da release

```bash
test -z "$(gofmt -l .)"
go run ./cmd/danfse-conformidade version
go run ./cmd/danfse-conformidade rules --json
```

- `gofmt -l .` não deve listar nenhum arquivo.
- `version` deve imprimir `danfse-conformidade 0.1.0`.
- `rules --json` deve listar as regras `R-001` a `R-018`.
- `README.md` documenta uso, flags, modos do gerador, relatório e download da release.
- `docs/regras.md` cobre o catálogo completo com a seção da NT 008 v1.02.
- `CHANGELOG.md` registra a versão `v0.1.0`.
- `.github/workflows/release.yml` e `.goreleaser.yaml` geram os seis artefatos
  (Linux/macOS/Windows em `amd64` e `arm64`) e `checksums.txt` a partir da tag `v*`.
- [`docs/m9-entrega.md`](m9-entrega.md) referencia esta verificação final.

## Publicação manual da tag

O workflow de release é disparado pelo push da tag anotada:

```bash
task release
git push origin v0.1.0
```

A task `release` recusa criar a tag se `v0.1.0` já existir localmente.

Para reproduzir a verificação de um PDF mutado e confirmar o exit code `1` com a regra
`R-018` apontada, siga o exemplo de `fixtures/mutado_r018.pdf` descrito no `README.md`.

## Checklist de entrega do M9

- [x] `README.md` com instalação, uso da CLI, modos do gerador, relatório, exit codes e
  referências da release.
- [x] `docs/regras.md` com o catálogo completo `R-001` a `R-018` e a seção da NT 008 v1.02.
- [x] `CHANGELOG.md` e `docs/release-v0.1.0.md` descrevem a versão `v0.1.0`.
- [x] `.github/workflows/release.yml`, `.goreleaser.yaml` e `Taskfile.yml` configuram a
  publicação dos binários estáticos e dos checksums da release.
- [x] `NEXT.md` marca o marco M9 como concluído.
- [x] Critérios de aceite (`build`, `vet`, `test` e `grep`) verdes.

## Resultado da verificação (2026-12-15)

Os quatro critérios de aceite foram executados e passaram com código de saída `0`:
`go build ./...`, `go vet ./...`, `go test -count=1 ./...` (todos os pacotes verdes) e
`grep -q '^- \[x\] M9' NEXT.md`. A conferência adicional confirmou `gofmt -l .` sem
pendências, `version` imprimindo `danfse-conformidade 0.1.0` e `rules --json` listando as
18 regras (`R-001` a `R-018`).

O teste `TestReleaseBuildMatchesGoReleaserConfig` compila o binário com as mesmas
`ldflags` do `.goreleaser.yaml`, confere a versão injetada e valida o catálogo completo
exposto pela CLI. Os links locais dos documentos do M9 resolvem.

A revalidação final no worktree de entrega repetiu os quatro critérios de aceite e a
conferência de `gofmt`, `version` e `rules --json`, mantendo todos os resultados verdes.

A entrega consolidada do M9 sobre a base atual repete os mesmos critérios de aceite, com
`NEXT.md` marcando o marco como concluído e a documentação da release v0.1.0 alinhada ao
binário `danfse-conformidade`.

A revalidação no worktree isolado `t20261215T103056-2805f45b` sobre `main` também passou
nos quatro critérios de aceite e na conferência adicional, sem conflitos de merge.

A revalidação no worktree isolado `t20261215T103337-19617dbc` sobre `main` também passou
nos quatro critérios de aceite e na conferência adicional, sem conflitos de merge.

A revalidação no worktree isolado `t20261215T110008-aafeb9b7` sobre `main` também passou
nos quatro critérios de aceite e na conferência adicional, sem conflitos de merge.

A revalidação no worktree isolado `t20261215T110149-980928e8` sobre `main` também passou
nos quatro critérios de aceite e na conferência adicional, sem conflitos de merge.
