# danfse-conformance

Validação **independente** do DANFSe gerado pelo serviço oficial
([calculadora-rtc-gerador-danfse](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse))
contra a **Nota Técnica Nº 008 – v1.02 (14/07/2026)** da SE/CGNFS-e.

Recebe o XML de uma NFS-e, gera o PDF com o serviço oficial da Receita e julga o documento
gerado — layout, campos, fontes, cores, QR Code e valores — sem reutilizar código do gerador.

```bash
danfse-conformance check --xml nota.xml --generator http://127.0.0.1:8080 --report report.json
```

Saída: relatório por regra (`PASS` / `FAIL` / `SKIP`) com a seção da NT, evidência e exit code 1
quando algo falha.

Flags opcionais do `check`: `--pdf F` salva o PDF gerado, `--stc 0|1|2` seleciona a situação da
nota, `--canhoto=false` oculta o canhoto e `--generator-cmd CMD` usa um gerador local em
subprocesso (XML na stdin, PDF na stdout) em vez de `--generator URL`.

Status: em desenvolvimento — ver `NEXT.md` (marcos) e `SPEC.md` (arquitetura e catálogo de regras).
