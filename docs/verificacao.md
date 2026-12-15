# Verificação da release v0.1.0

Passos para reproduzir localmente a verificação da release `v0.1.0` (NT 008 v1.02):

```bash
task verify

# ou manualmente:
go build ./...
go vet ./...
go test -count=1 ./...
test -z "$(gofmt -l .)"

go run ./cmd/danfse-conformidade version
go run ./cmd/danfse-conformidade rules --json

# confirma que os marcos M9 e DONE-1.02 estão concluídos
grep -q '^- \[x\] M9' NEXT.md
grep -q '^- \[x\] DONE-1.02' NEXT.md
```

Saídas esperadas:

- `go run ./cmd/danfse-conformidade version` imprime `danfse-conformidade 0.1.0`.
- `go run ./cmd/danfse-conformidade rules --json` lista as 18 regras (`R-001` a `R-018`)
  com `schema_version` `1`.

O catálogo completo de regras está em [`regras.md`](regras.md) e as notas da
publicação em [`release-v0.1.0.md`](release-v0.1.0.md). A entrega e a verificação
final do marco M9 estão em [`m9-entrega.md`](m9-entrega.md) e
[`m9-verificacao-final.md`](m9-verificacao-final.md). O fechamento da NT 008 v1.02
está consolidado em [`done-1.02-relatorio.md`](done-1.02-relatorio.md).

## Publicação da tag

Para validar build, vet, testes e lint e criar a tag anotada `v0.1.0` localmente:

```bash
task release
git push origin v0.1.0
```

O push da tag dispara o workflow `.github/workflows/release.yml` e publica os artefatos.

## Artefatos publicados

Depois de publicada a tag `v0.1.0`, baixe e confira os binários com o GitHub CLI:

```bash
gh release download v0.1.0
sha256sum -c checksums.txt --ignore-missing
tar -xzf danfse-conformidade_0.1.0_linux_amd64.tar.gz
./danfse-conformidade version
```

O comando deve imprimir `danfse-conformidade 0.1.0`. Para as demais plataformas, use
`danfse-conformidade_0.1.0_darwin_amd64.tar.gz`, `danfse-conformidade_0.1.0_darwin_arm64.tar.gz`,
`danfse-conformidade_0.1.0_linux_arm64.tar.gz`, `danfse-conformidade_0.1.0_windows_amd64.zip`
ou `danfse-conformidade_0.1.0_windows_arm64.zip`.

## Verificação ponta a ponta com fixture mutado

Para confirmar que uma violação é detectada, use o PDF mutado como saída de um gerador
local (deve retornar exit code 1 e apontar `R-018 FAIL`):

```bash
printf '#!/bin/sh\ncat fixtures/mutado_r018.pdf\n' > /tmp/gerador-mutado.sh
chmod +x /tmp/gerador-mutado.sh
go run ./cmd/danfse-conformidade check \
  --xml fixtures/homologacao.xml \
  --generator /tmp/gerador-mutado.sh \
  --report /tmp/mutado.json
echo $?  # 1
```

O relatório `/tmp/mutado.json` deve conter todas as regras avaliadas (sem `SKIP`), com
`R-018` em `FAIL` e a evidência da violação.

## Verificação final

Verificado em 15/12/2026: os quatro critérios de aceite (`go build ./...`,
`go vet ./...`, `go test -count=1 ./...` e `grep -q '^- \[x\] M9' NEXT.md`) e a
conferência adicional (`gofmt -l .`, `version` e `rules --json`) passaram com código de
saída `0`, com o marco M9 marcado como concluído em `NEXT.md`. O fechamento do
DONE-1.02 também passou em `go build ./...`, `go vet ./...`,
`go test -count=1 ./...` e `grep -q '^- \[x\] DONE-1.02' NEXT.md`.

A revalidação em worktree isolado (15/12/2026) repetiu os quatro critérios de aceite e a
conferência adicional, novamente com todos os resultados verdes e o marco M9 concluído.

O fechamento do DONE-1.02 foi revalidado no worktree isolado (15/12/2026) com `go build ./...`,
`go vet ./...`, `go test -count=1 ./...`, `gofmt -l .` e `grep -q '^- \[x\] DONE-1.02' NEXT.md`
verdes, sem conflitos com a `main`.

A task `release` cria apenas a tag anotada localmente; o envio para o remoto é manual
(`git push origin v0.1.0`).
