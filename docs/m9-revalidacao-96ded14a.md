# Revalidação final do M9 — branch `devloop/t20261215T084253-96ded14a`

Registro da revalidação do marco M9 (README/docs finais e release `v0.1.0`) sobre a `main` atual.

## Critérios de aceite

- `go build ./...` — código de saída `0`.
- `go vet ./...` — código de saída `0`.
- `go test -count=1 ./...` — todos os pacotes verdes.
- `grep -q '^- \[x\] M9' NEXT.md` — código de saída `0`.

## Conferência

- `gofmt -l .` sem arquivos pendentes.
- `README.md` e `docs/regras.md` documentam uso, flags, relatório e o catálogo completo.
- `CHANGELOG.md` e `docs/release-v0.1.0.md` descrevem a versão `v0.1.0`.
- `NEXT.md` marca o marco M9 como concluído.
