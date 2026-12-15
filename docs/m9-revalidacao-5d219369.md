# Revalidação do marco M9 — worktree t20261215T105707-5d219369

Registro da revalidação independente do marco M9 sobre a base atual (`main`), sem
alterações de código.

## Critérios de aceite

- `go build ./...` — passa.
- `go vet ./...` — passa.
- `go test -count=1 ./...` — todos os pacotes passam.
- `grep -q '^- \[x\] M9' NEXT.md` — marco M9 marcado como concluído.

A documentação final da release `v0.1.0` (`README.md`, `docs/regras.md`,
`docs/release-v0.1.0.md`, `CHANGELOG.md` e `docs/m9-entrega.md`) permanece alinhada ao
binário `danfse-conformidade 0.1.0`, ao catálogo `R-001` a `R-018` e aos critérios do
marco M9.
