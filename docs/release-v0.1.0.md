# Release v0.1.0

Primeira release do `danfse-conformidade` (2026-12-15), cobrindo a NT 008 v1.02 com o
catálogo completo de regras (`R-001` a `R-018`).

## Conteúdo

- Binários estáticos (`CGO_ENABLED=0`) para `linux`, `darwin` e `windows`, em `amd64` e
  `arm64`, publicados pelo workflow `.github/workflows/release.yml` com GoReleaser
  (`.goreleaser.yaml`), com a versão da tag injetada em `main.Version`.
- `checksums.txt` com SHA-256 de cada arquivo `.tar.gz` (Linux/macOS) ou `.zip` (Windows).
- CLI com os comandos `check`, `rules` e `version`, além das flags `--stc`, `--canhoto`,
  `--report` e `--json`.
- Documentação de uso no `README.md` e catálogo detalhado em `docs/regras.md`.

### Artefatos publicados

| Plataforma | Arquitetura | Arquivo |
|---|---|---|
| Linux | amd64 | `danfse-conformidade_0.1.0_linux_amd64.tar.gz` |
| Linux | arm64 | `danfse-conformidade_0.1.0_linux_arm64.tar.gz` |
| macOS | amd64 | `danfse-conformidade_0.1.0_darwin_amd64.tar.gz` |
| macOS | arm64 | `danfse-conformidade_0.1.0_darwin_arm64.tar.gz` |
| Windows | amd64 | `danfse-conformidade_0.1.0_windows_amd64.zip` |
| Windows | arm64 | `danfse-conformidade_0.1.0_windows_arm64.zip` |

Cada arquivo contém o binário `danfse-conformidade` (`.exe` no Windows) e tem o
SHA-256 registrado em `checksums.txt`.

### Build local equivalente

Para reproduzir o binário estático antes de publicar a tag:

```bash
CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X main.Version=0.1.0" \
  -o danfse-conformidade ./cmd/danfse-conformidade
./danfse-conformidade version
```

A saída deve ser `danfse-conformidade 0.1.0`.

## Publicação e verificação

A release é publicada ao enviar uma tag `v0.1.0` para o repositório:

```bash
task release
git push origin v0.1.0
```

Para baixar e conferir os artefatos publicados:

```bash
gh release download v0.1.0
sha256sum -c checksums.txt --ignore-missing
tar -xzf danfse-conformidade_0.1.0_linux_amd64.tar.gz
./danfse-conformidade version
```

## Checklist de verificação

Antes de publicar a tag `v0.1.0`, confirme que:

- [x] `NEXT.md` marca `M9` como concluído.
- [x] `go build ./...`, `go vet ./...` e `go test -count=1 ./...` passam.
- [x] `go run ./cmd/danfse-conformidade version` imprime `danfse-conformidade 0.1.0`.
- [x] `go run ./cmd/danfse-conformidade rules --json` lista as 18 regras (`R-001` a `R-018`).
- [x] `docs/regras.md` cobre todas as regras do catálogo e referencia a NT 008 v1.02.
- [x] `CHANGELOG.md` contém a seção `## v0.1.0`.
- [x] O workflow `.github/workflows/release.yml` gera os seis arquivos por plataforma e
  `checksums.txt` para a tag `v0.1.0`.

## Limitações conhecidas

- Suporte dual às NTs 1.02 e 1.03 (`--nt 1.02|1.03`, default `1.03`) está previsto para
  os marcos M10–M13 em `NEXT.md`; a v0.1.0 cobre somente a NT 1.02.
