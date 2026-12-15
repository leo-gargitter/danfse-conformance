# Release v0.1.0

Primeira release do `danfse-conformidade`, cobrindo a NT 008 v1.02 com o catálogo
completo de regras (`R-001` a `R-018`).

## Conteúdo

- Binários estáticos (`CGO_ENABLED=0`) para `linux`, `darwin` e `windows`, em `amd64` e
  `arm64`, publicados pelo workflow `.github/workflows/release.yml`.
- `checksums.txt` com SHA-256 de cada arquivo `.tar.gz`/`.zip`.
- CLI com os comandos `check`, `rules` e `version`, além das flags `--stc`, `--canhoto`,
  `--report` e `--json`.
- Documentação de uso no `README.md` e catálogo detalhado em `docs/regras.md`.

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

- [ ] `go build ./...`, `go vet ./...`, `go test -count=1 ./...` e `task lint` verdes.
- [ ] `NEXT.md` com M9 marcado como concluído.
- [ ] Tag anotada `v0.1.0` criada com `task release` e enviada ao remoto.
- [ ] Workflow `release.yml` publicou os seis pacotes (`.tar.gz`/`.zip`) e `checksums.txt`.
- [ ] `sha256sum -c checksums.txt --ignore-missing` confere os artefatos baixados.
- [ ] `./danfse-conformidade version` imprime `0.1.0`.

## Limitações conhecidas

- Suporte dual às NTs 1.02 e 1.03 (`--nt 1.02|1.03`, default `1.03`) está previsto para
  os marcos M10–M13 em `NEXT.md`; a v0.1.0 cobre somente a NT 1.02.
