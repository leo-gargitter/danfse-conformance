# danfse-conformidade

Validação **independente** do DANFSe gerado pelo serviço oficial
([calculadora-rtc-gerador-danfse](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse))
contra a Nota Técnica Nº 008 – v1.02 (14/07/2026) da SE/CGNFS-e.

Recebe o XML de uma NFS-e, gera o PDF com o serviço oficial da Receita e julga o documento
gerado — layout, campos, fontes, cores, QR Code e valores — sem reutilizar código do gerador.
O PDF final é interpretado de forma independente (`internal/pdf`) e comparado com o XML de
entrada e com as regras extraídas da NT (`internal/rules`).

## Uso

```bash
go build -o danfse-conformidade ./cmd/danfse-conformidade

# valida um XML contra o gerador oficial
./danfse-conformidade check \
  --xml fixtures/homologacao.xml \
  --generator http://127.0.0.1:8080 \
  --report report.json

# imprime o relatório em JSON na saída padrão
./danfse-conformidade check --xml nota.xml --generator URL --json

# lista o catálogo de regras (texto ou JSON)
./danfse-conformidade rules
./danfse-conformidade rules --json
```

### Flags de `check`

| Flag | Descrição |
|---|---|
| `--xml F` | caminho do XML da NFS-e (obrigatório) |
| `--generator URL` | URL do gerador do DANFSe (obrigatório) |
| `--report F` | grava o relatório JSON em `F` |
| `--json` | imprime o relatório JSON na saída padrão |

### Relatório e exit code

O relatório (texto ou JSON, `schema_version` 1) traz uma linha por regra com status
`PASS` / `FAIL` / `SKIP`, seção da NT, severidade (`erro` / `aviso`), descrição e evidência,
além do resumo `pass` / `fail` / `skip`. Exit code `0` quando não há `FAIL`; `1` quando ao
menos uma regra falha; `2` para erros de uso ou de entrada.

Exemplo de saída JSON:

```json
{
  "schema_version": "1",
  "generated_at": "2026-12-15T00:00:00Z",
  "xml": "fixtures/homologacao.xml",
  "generator": "http://127.0.0.1:8080",
  "summary": { "pass": 18, "fail": 0, "skip": 0 },
  "results": [
    {
      "id": "R-001",
      "section": "2.2",
      "severity": "erro",
      "description": "PDF tem exatamente 1 página",
      "status": "PASS",
      "evidence": "PDF tem exatamente 1 página"
    }
  ]
}
```

## Regras

O catálogo completo (`R-001` a `R-018`), com seção da NT, severidade e descrição, está em
[`docs/regras.md`](docs/regras.md). As fontes da NT estão em `docs/`.

Fixtures em `fixtures/`: `homologacao.xml` (NFS-e de homologação) e `mutado_r018.pdf`
(PDF mutado que viola a regra `R-018`).

## Arquitetura

- `cmd/danfse-conformidade` — CLI (`check`, `rules`).
- `internal/generator` — cliente HTTP `POST /api/danfse` (content-type `application/xml`,
  query `stc` e `canhoto`) e modo subprocesso.
- `internal/pdf` — leitura do PDF: páginas, MediaBox, runs de texto (texto, fonte, tamanho,
  cor, posição), linhas (largura), retângulos preenchidos, imagens.
- `internal/rules` — catálogo `R-*` e funções de checagem sobre `(pdfDoc, xmlNfse)`.
- `internal/report` — relatório JSON/texto e exit code.
- `internal/runner` — orquestração local do fluxo gerar → interpretar → validar.

## Desenvolvimento

Requisitos: Go 1.26 (ver `go.mod`), sem CGO (`CGO_ENABLED=0`).

```bash
go build ./...
go vet ./...
go test -count=1 ./...
```

Ou via Taskfile (`task build`, `task vet`, `task test`, `task lint`). O CI em
`.github/workflows/ci.yml` executa build, vet e test em cada push/PR.

## Release

A versão `v0.1.0` corresponde a todos os marcos da NT 1.02 concluídos. O workflow
`.github/workflows/release.yml` gera binários `linux/amd64`, `linux/arm64`, `darwin/amd64`,
`darwin/arm64` e `windows/amd64` quando uma tag `v*` é publicada:

```bash
git tag -a v0.1.0 -m "release v0.1.0"
git push origin v0.1.0
```

## Versões

- **v0.1.0** — catálogo v1 completo (`R-001`..`R-018`), relatório JSON/texto, CLI `check`/`rules`,
  CI de build/vet/test e documentação, cobrindo a NT 008 v1.02.
- Suporte dual NT 1.02 + 1.03 (`--nt 1.02|1.03`) previsto nos marcos M10–M13 em `NEXT.md`.

Histórico de versões em [`CHANGELOG.md`](CHANGELOG.md).
Status dos marcos em `NEXT.md`; arquitetura e especificação em `SPEC.md`.
