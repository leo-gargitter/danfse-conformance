# Relatório — entrada por arquivo (`--pdf`)

Data: 2026-12-15. Branch: `feat/pdf-input`.

## Verificação automatizada

```
$ gofmt -l .
$ go vet ./...
$ go test -race -count=1 ./...
ok  	github.com/leo-gargitter/danfse-conformidade/cmd/danfse-conformidade	2.376s
ok  	github.com/leo-gargitter/danfse-conformidade/fixtures	1.034s
ok  	github.com/leo-gargitter/danfse-conformidade/internal/generator	1.052s
ok  	github.com/leo-gargitter/danfse-conformidade/internal/pdf	1.037s
ok  	github.com/leo-gargitter/danfse-conformidade/internal/report	1.023s
ok  	github.com/leo-gargitter/danfse-conformidade/internal/rules	4.378s
ok  	github.com/leo-gargitter/danfse-conformidade/internal/runner	1.041s
```

## Exemplo real contra o gerador em `http://127.0.0.1:8091`

```
$ curl -sS -X POST -H 'Content-Type: application/xml' \
    --data-binary @fixtures/homologacao.xml \
    http://127.0.0.1:8091/api/danfse -o /tmp/hom.pdf
HTTP 200 bytes=80188
$ sha256sum /tmp/hom.pdf
f30bee2f64426002371795b9927f05bc30db04af561a578d677780fdf752e20d  /tmp/hom.pdf

$ go build -o /tmp/danfse-conformidade ./cmd/danfse-conformidade
$ /tmp/danfse-conformidade check \
    --xml fixtures/homologacao.xml \
    --pdf /tmp/hom.pdf \
    --nt 1.02 \
    --report /tmp/hom-report.json
exit=1
```

Trecho da saída em texto:

```
NT aplicada: 1.02
PASS R-001 [2.2] (erro) PDF tem exatamente 1 página
  evidência: PDF tem exatamente 1 página
PASS R-002 [2.2.1] (erro) Retrato, papel no mínimo A4 (210×297 mm = 595×842 pt)
  evidência: retrato, 595.3×841.9 pt (≥ A4)
PASS R-003 [2.2.2] (erro) Margens entre o corpo impresso e a borda: 0,15–0,20 cm
  evidência: margens entre 0,15 e 0,20 cm
PASS R-004 [2.2.3] (erro) Borda da página 1 pt; linhas divisórias 0,5 pt
  evidência: borda de 1 pt e linhas divisórias de 0,5 pt
FAIL R-005 [2.2.3] (erro) Cabeçalho, títulos de bloco, "Emitente da NFS-e" e "Valor Líquido da NFS-e + IBS/CBS" com fundo cinza 5%
...
FAIL R-018 [2.4.5] (erro) Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5)
  evidência: Chave de Acesso da NFS-e: caixa do campo não encontrada; ...; QR Code com 4.00×0.85 cm, mínimo 1.52×1.52 cm; QR Code em X=0.49 cm / Y=0.44 cm, esperado X=17.48 cm / Y=1.67 cm
resumo: 6 PASS, 12 FAIL, 0 SKIP
```

Cabeçalho do relatório JSON (`/tmp/hom-report.json`):

```json
{
  "schema_version": "1",
  "generated_at": "2026-12-15T18:02:53.098797555Z",
  "xml": "fixtures/homologacao.xml",
  "generator": "arquivo: /tmp/hom.pdf",
  "nt": "1.02",
  "summary": {
    "pass": 6,
    "fail": 12,
    "skip": 0
  },
  "results": [
```

## Erros de uso/entrada (exit 2)

```
$ /tmp/danfse-conformidade check --xml fixtures/homologacao.xml --pdf /tmp/nao-existe.pdf
exit=2
erro: PDF inacessível: open /tmp/nao-existe.pdf: no such file or directory

$ /tmp/danfse-conformidade check --xml fixtures/homologacao.xml
exit=2
erro: informe a origem do PDF: --generator URL (gera o DANFSe) ou --pdf arquivo (valida um PDF já gerado)

$ /tmp/danfse-conformidade check --xml fixtures/homologacao.xml --pdf /tmp/hom.pdf --generator http://127.0.0.1:8091
exit=2
erro: --generator e --pdf são mutuamente exclusivos (origem do PDF ambígua)
```
