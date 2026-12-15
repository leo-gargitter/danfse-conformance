# Verificação da release v0.1.0

Passos para reproduzir localmente a verificação da release `v0.1.0` (NT 008 v1.02):

```bash
go build ./...
go vet ./...
go test -count=1 ./...

go run ./cmd/danfse-conformidade version
go run ./cmd/danfse-conformidade rules --json

# confirma que o marco M9 está concluído
grep -q '^- \[x\] M9' NEXT.md
```

O catálogo completo de regras está em [`regras.md`](regras.md) e as notas da
publicação em [`release-v0.1.0.md`](release-v0.1.0.md).
