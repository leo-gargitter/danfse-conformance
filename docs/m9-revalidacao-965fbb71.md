# Revalidação final do marco M9

Registro da revalidação independente da entrega do marco M9 (README/docs finais
e release `v0.1.0`), executada em 15/12/2026 sobre a branch de entrega
`devloop/t20261215T065312-965fbb71`.

Critérios conferidos:

- `go build ./...` — verde.
- `go vet ./...` — verde.
- `go test -count=1 ./...` — verde em todos os pacotes.
- `grep -q '^- \[x\] M9' NEXT.md` — marco M9 marcado como concluído.

A documentação final está alinhada com `SPEC.md`: `README.md` com uso, flags e
release, `docs/regras.md` com o catálogo `R-001`..`R-018`, e
`docs/release-v0.1.0.md` e `docs/verificacao.md` com o conteúdo e o roteiro de
verificação da release.
