# Revalidação do marco M9 — worktree t20261215T105244-5d240ce9

Registro da revalidação independente do marco M9 sobre a base atual (`main`), sem
alterações de código.

## Critérios de aceite

- `go build ./...` — passa.
- `go vet ./...` — passa.
- `go test -count=1 ./...` — todos os pacotes passam.
- `grep -q '^- \[x\] M9' NEXT.md` — marco M9 marcado como concluído.

A conferência adicional confirmou `gofmt -l .` sem pendências, `version` imprimindo
`danfse-conformidade 0.1.0` e `rules --json` listando o catálogo. A documentação final da
release `v0.1.0` (`README.md`, `docs/regras.md`, `docs/release-v0.1.0.md`,
`CHANGELOG.md` e `docs/m9-entrega.md`) permanece alinhada ao binário
`danfse-conformidade 0.1.0` e ao catálogo `R-001` a `R-018`.
