# danfse-conformidade

Validação **independente** do DANFSe gerado pelo serviço oficial
([calculadora-rtc-gerador-danfse](https://github.com/ReceitaFederal/calculadora-rtc-gerador-danfse))
contra a **Nota Técnica Nº 008 – v1.02 (14/07/2026)** da SE/CGNFS-e.

Recebe o XML de uma NFS-e, gera o PDF com o serviço oficial da Receita e julga o documento
gerado — layout, campos, fontes, cores, QR Code e valores — sem reutilizar código do gerador.

```bash
danfse-conformidade check --xml nota.xml --generator http://127.0.0.1:8080 --report report.json
```

Saída: relatório por regra (`PASS` / `FAIL` / `SKIP`) com a seção da NT, evidência e exit code 1
quando algo falha.

Status: em desenvolvimento — ver `NEXT.md` (marcos) e `SPEC.md` (arquitetura e catálogo de regras).
