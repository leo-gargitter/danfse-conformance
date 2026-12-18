# danfse-conformidade

Validação **independente** do DANFSe gerado pelo serviço oficial
([calculadora-rtc-gerador-danfse](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse))
contra a Nota Técnica Nº 008 – v1.02 (14/07/2026) e v1.03 (02/12/2026) da SE/CGNFS-e.

Recebe o XML de uma NFS-e, gera o PDF com o serviço oficial da Receita e julga o documento
gerado — layout, campos, fontes, cores, QR Code e valores — sem reutilizar código do gerador.
O PDF final é interpretado de forma independente (`internal/pdf`) e comparado com o XML de
entrada e com as regras extraídas da NT (`internal/rules`).

Versão atual: **v0.1.0**, com suporte dual às NTs 008 v1.02 e v1.03 (perfil selecionado por
`--nt`, default `1.03`).

## Requisitos

- Go 1.26+ para compilar a partir do código-fonte.
- Nenhuma dependência externa em tempo de execução; o binário é estático (`CGO_ENABLED=0`).
- Acesso de rede apenas para o gerador configurado (ou nenhum, no modo subprocesso ou com
  `--pdf`).

## Instalação

A partir da release `v0.1.0`, baixe o arquivo correspondente ao seu sistema e arquitetura
(`linux`, `darwin` ou `windows`; `amd64` ou `arm64`), confira o SHA-256 em `checksums.txt` e
extraia o binário `danfse-conformidade` (`.exe` no Windows):

```bash
sha256sum -c checksums.txt --ignore-missing
tar -xzf danfse-conformidade_0.1.0_linux_amd64.tar.gz
./danfse-conformidade version
```

No Windows, os artefatos são distribuídos em `.zip`:

```powershell
Expand-Archive danfse-conformidade_0.1.0_windows_amd64.zip -DestinationPath .
.\danfse-conformidade.exe version
```

Também é possível compilar localmente com Go 1.26:

```bash
CGO_ENABLED=0 go build -o danfse-conformidade ./cmd/danfse-conformidade
```

## Uso

```bash
# valida um XML contra o gerador oficial
./danfse-conformidade check \
  --xml fixtures/homologacao.xml \
  --generator http://127.0.0.1:8080 \
  --report report.json

# valida um PDF já gerado contra o XML (sem chamar o gerador)
./danfse-conformidade check \
  --xml fixtures/homologacao.xml \
  --pdf /tmp/hom.pdf \
  --nt 1.02 \
  --report report.json \
  --html relatorio.html

# imprime o relatório em JSON na saída padrão
./danfse-conformidade check --xml nota.xml --generator URL --json
./danfse-conformidade check --xml nota.xml --pdf danfse.pdf --json

# lista o catálogo de regras (texto ou JSON)
./danfse-conformidade rules
./danfse-conformidade rules --json

# versão do binário (também aceita --version ou -version)
./danfse-conformidade version
```

### Flags de `check`

| Flag | Descrição |
|---|---|
| `--xml F` | caminho do XML da NFS-e (obrigatório) |
| `--generator URL\|BIN` | URL `http(s)` do gerador ou executável local (obrigatório se `--pdf` não for dado) |
| `--pdf F` | valida um PDF DANFSe já gerado, sem chamar o gerador (mutuamente exclusivo com `--generator`) |
| `--report F` | grava o relatório JSON em `F` |
| `--html F` | grava o relatório HTML autocontido em `F` (pode ser usado junto de `--report` e/ou da saída em texto) |
| `--json` | imprime o relatório JSON na saída padrão |
| `--stc 0\|1\|2` | situação da NFS-e enviada ao gerador (0 válida, 1 substituída, 2 cancelada) |
| `--canhoto true\|false` | solicita a inclusão ou não do canhoto |
| `--nt 1.02\|1.03` | versão da NT 008 aplicada (default `1.03`) |

É obrigatório informar exatamente uma origem do PDF: `--generator` (gera o DANFSe) ou
`--pdf` (valida um arquivo já gerado). Se nenhum for dado ou os dois forem informados, o
comando termina com exit code `2` e mensagem explicando as duas formas.

### Modo arquivo (recomendado)

Com `--pdf`, o validador lê um PDF existente e o compara ao XML, **sem chamar o gerador** e
sem exigir `--generator`. Como o contrato da API do gerador muda entre versões, este é o
modo recomendado para validar contra qualquer versão do serviço: gere o PDF com a versão
desejada e passe o arquivo ao validador. No relatório JSON, o campo `generator` registra a
origem como `arquivo: /caminho/danfse.pdf`.

```bash
# gera o PDF com o serviço e valida o arquivo resultante
curl -X POST -H 'Content-Type: application/xml' \
  --data-binary @fixtures/homologacao.xml \
  http://127.0.0.1:8091/api/danfse -o /tmp/hom.pdf
./danfse-conformidade check \
  --xml fixtures/homologacao.xml \
  --pdf /tmp/hom.pdf \
  --nt 1.02 \
  --report /tmp/hom.json \
  --html /tmp/hom.html
```

O relatório HTML (`--html`) é um único arquivo autocontido, sem JavaScript, fontes ou
imagens externas, que pode ser aberto diretamente no navegador. Ele traz data, NT aplicada,
origem do PDF, XML, resumo PASS/FAIL/SKIP, tabela de regras com status colorido e evidência
escapada, além da versão do binário e dos hashes SHA-256 do PDF e do XML. Se o arquivo não
puder ser escrito, o comando termina com exit code `2` e uma mensagem de erro clara. Há um
exemplo real gerado em [`docs/exemplo-relatorio.html`](docs/exemplo-relatorio.html).

### Modos do gerador

- **HTTP/HTTPS**: faz `POST {base}/api/danfse` com `Content-Type:
  application/xml` e o XML no corpo; parâmetros opcionais `stc` e `canhoto` na
  query string. A resposta deve ser o PDF (`application/pdf`).
- **Subprocesso**: qualquer alvo que não seja URL é executado como programa
  local; o XML é enviado pela entrada padrão e o PDF é lido da saída padrão. As opções são
  expostas nas variáveis de ambiente `DANFSE_STC` e `DANFSE_CANHOTO`.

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

Fixtures em `fixtures/`: `homologacao.xml` (NFS-e de homologação),
`homologacao_nt102.xml` e `homologacao_nt103.xml` (NFS-e por versão da NT),
`cabecalho_nt102.pdf` ("DANFSe v2.0") e `cabecalho_nt103.pdf` ("DANFSe v2.1")
(cabeçalhos das duas versões) e `mutado_r018.pdf` (PDF mutado que viola a regra
`R-018`). Para reproduzir um relatório de falha com o PDF mutado, aponte
`--generator` para um executável local que devolva o arquivo:

```bash
printf '#!/bin/sh\ncat fixtures/mutado_r018.pdf\n' > /tmp/gerador-mutado.sh
chmod +x /tmp/gerador-mutado.sh
./danfse-conformidade check \
  --xml fixtures/homologacao.xml \
  --generator /tmp/gerador-mutado.sh \
  --report mutado.json
echo $?  # 1 — R-018 FAIL com a evidência da violação
```

## Arquitetura

- `cmd/danfse-conformidade` — CLI (`check`, `rules`, `version`).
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
staticcheck ./...
go test -count=1 -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -1
```

Ou via Taskfile (`task build`, `task vet`, `task test`, `task lint`, `task verify`). A task
`task verify` executa build, vet, testes, lint e confere a marcação dos marcos M9,
DONE-1.02, DONE-1.03 e DONE-1.03-REV em `NEXT.md`. O CI em `.github/workflows/ci.yml` executa build, vet, staticcheck (versão pinada `v0.8.2`), testes e gate de cobertura mínima de 75% em cada push/PR.
A revisão de cobertura das duas versões está em [`docs/done-1.03-rev.md`](docs/done-1.03-rev.md).

## Release

A versão `v0.1.0` corresponde aos marcos da NT 1.02 concluídos; o conteúdo e a verificação
da release estão em [`docs/release-v0.1.0.md`](docs/release-v0.1.0.md). O workflow
`.github/workflows/release.yml` usa o GoReleaser com a configuração `.goreleaser.yaml`, que
injeta a versão da tag em `main.Version` e compila binários estáticos (`CGO_ENABLED=0`) para
`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64` e
`windows/arm64`, gera `checksums.txt` (SHA-256) e publica os artefatos na GitHub Release
quando uma tag `v*` é publicada:

```bash
# valida build/vet/test/lint e cria a tag anotada v0.1.0
task release
git push origin v0.1.0
```

Sem Taskfile, crie a tag manualmente com
`git tag -a v0.1.0 -m "release v0.1.0"`.

Depois de publicada, a release pode ser baixada e verificada com o GitHub CLI:

```bash
gh release download v0.1.0
sha256sum -c checksums.txt --ignore-missing
```

## Versões

- **v0.1.0** — catálogo v1 completo (`R-001`..`R-018`), relatório JSON/texto, CLI
  `check`/`rules`/`version`, CI de build/vet/test e documentação, cobrindo a NT 008 v1.02.
- **NT 008 v1.03 (DONE-1.03)** — suporte dual NT 1.02 + 1.03 (`--nt 1.02|1.03`, default
  `1.03`) com perfis de regras parametrizados, bloco Simples Nacional, DANFSe Especial/Anexo
  II, fixtures das duas versões e relatório que declara a NT aplicada (`docs/regras.md` e
  `docs/done-1.03.md`).

## Documentação

- [`SPEC.md`](SPEC.md) — arquitetura, catálogo de regras e critérios de aceite do projeto.
- [`NEXT.md`](NEXT.md) — status dos marcos de implementação.
- [`CHANGELOG.md`](CHANGELOG.md) — histórico de versões.
- [`docs/regras.md`](docs/regras.md) — catálogo completo de regras e seções da NT.
- [`docs/release-v0.1.0.md`](docs/release-v0.1.0.md) — conteúdo e limitações da release.
- [`docs/verificacao.md`](docs/verificacao.md) — roteiro de verificação da release.
- [`docs/m9-entrega.md`](docs/m9-entrega.md) — entrega do marco M9.
- [`docs/m9-verificacao-final.md`](docs/m9-verificacao-final.md) — verificação final do marco M9.
- [`docs/m13-entrega.md`](docs/m13-entrega.md) — entrega do marco M13 (fixtures, testes e documentação por versão da NT).
- [`docs/done-1.03.md`](docs/done-1.03.md) — relatório de encerramento do marco DONE-1.03 (perfis NT 1.02 e 1.03).
- [`docs/done-1.02.md`](docs/done-1.02.md) — relatório completo do marco DONE-1.02.
- [`docs/done-1.02-relatorio.md`](docs/done-1.02-relatorio.md) — relatório completo do fechamento da NT 008 v1.02 (DONE-1.02).
- [`docs/done-1-02.md`](docs/done-1-02.md) — relatório de encerramento do marco DONE-1.02.
- [`docs/nt-008-se-cgnfse-danfse-v1-02.pdf`](docs/nt-008-se-cgnfse-danfse-v1-02.pdf) — Nota Técnica Nº 008 v1.02, base da v0.1.0.
- [`docs/nt-008-se-cgnfse-danfse-v1-03.pdf`](docs/nt-008-se-cgnfse-danfse-v1-03.pdf) — Nota Técnica Nº 008 v1.03, base do perfil 1.03 (M10–M13/DONE-1.03).
