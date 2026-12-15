# Verificação final do marco M9

Este documento consolida a verificação da entrega do marco M9 (README/docs finais e
release `v0.1.0`) antes da criação da tag.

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
pendências, `version` imprimindo `danfse-conformidade 0.1.0`, `rules --json` listando as
18 regras (`R-001` a `R-018`) e a tag anotada `v0.1.0` presente no repositório.

A conferência da documentação e da release também passou: os links locais dos
documentos do M9 resolvem e os critérios de aceite foram reproduzidos a partir da raiz
do repositório.

### Evidências coletadas

```text
$ go build ./...
$ go vet ./...
$ go test -count=1 ./...
ok  github.com/leo-gargitter/danfse-conformidade/cmd/danfse-conformidade
ok  github.com/leo-gargitter/danfse-conformidade/fixtures
ok  github.com/leo-gargitter/danfse-conformidade/internal/generator
ok  github.com/leo-gargitter/danfse-conformidade/internal/pdf
ok  github.com/leo-gargitter/danfse-conformidade/internal/report
ok  github.com/leo-gargitter/danfse-conformidade/internal/rules
ok  github.com/leo-gargitter/danfse-conformidade/internal/runner

$ test -z "$(gofmt -l .)" && echo OK
OK

$ go run ./cmd/danfse-conformidade version
danfse-conformidade 0.1.0

$ grep -q '^- \[x\] M9' NEXT.md && echo OK
OK
```

O relatório `rules --json` lista `R-001` a `R-018` com `schema_version` `1`, e a tag
anotada `v0.1.0` está presente no repositório local.

## Re-verificação na branch do devloop

Os quatro critérios de aceite foram executados novamente a partir da raiz do repositório
sobre o estado atual de `main` (já com a entrega do M9 integrada), todos com código de
saída `0`: `go build ./...`, `go vet ./...`, `go test -count=1 ./...` e
`grep -q '^- \[x\] M9' NEXT.md`. A conferência adicional confirmou `gofmt -l .` sem
pendências, `version` imprimindo `danfse-conformidade 0.1.0` e a tag anotada `v0.1.0`
presente no repositório.

## Confirmação final da entrega M9

A branch de trabalho foi alinhada à `main` vigente (com a entrega do M9 já integrada) e os
critérios de aceite foram reexecutados: `go build ./...`, `go vet ./...`,
`go test -count=1 ./...` e `grep -q '^- \[x\] M9' NEXT.md`, todos com código de saída `0`.
A documentação final (`README.md`, `docs/regras.md`, `docs/release-v0.1.0.md`,
`docs/verificacao.md` e `docs/m9-entrega.md`) permanece consistente com a release `v0.1.0`.

A branch de trabalho foi reconciliada com a `main` vigente sem alterar a branch base, e os
critérios de aceite foram reexecutados com sucesso sobre o estado final.
