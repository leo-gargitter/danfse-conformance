# DONE-1.03-REV — revisão de cobertura nas duas versões

Fechamento da revisão de cobertura da NT 008 v1.03 (02/12/2026). Os marcos
M14 e M15 já estão implementados na NT 1.03, e os dois perfis (`--nt 1.02` e
`--nt 1.03`) permanecem verdes.

## Cobertura revisada

| Item | NT 1.02 | NT 1.03 |
|---|---|---|
| Cabeçalho (R-006) | "DANFSe v2.0" | "DANFSe v2.1" |
| Simples Nacional 2.1.11 e supressão 2.3.3 (R-015/R-016) | ausente | implementado |
| Rótulos/valores M14 (2.1.8–2.1.13): "Total de Ajustes (Deduções/Reduções)", "OPERAÇÃO NÃO SUJEITA AO ISSQN", "Contribuições Sociais – Retidas", PIS/COFINS de apuração própria até 2026, "Ajustes da Base de Cálculo" sem sinal algébrico, ordem fixa de "Inf. Imóvel - CIB/CEP" e "Insc. Imob.", "Alíquota no Simples Nacional", valor líquido via `vLiq` sem grupo IBS/CBS | ignorado | implementado em R-015/R-017 |
| Dados do prestador/serviço M15 (`regApIBSCBSSN` 2.1.3 e `cAtvSN` 2.1.7) | ignorado | implementado em R-015/R-017, suprimível quando ausente no XML |
| DANFSe Especial (seção 3) | ausente | implementado em R-005/R-006/R-012–R-018 |

O perfil 1.02 continua avaliando apenas o catálogo da NT 1.02, sem introduzir
exigências de rótulos ou dados exclusivos da NT 1.03.

## Verificação

```bash
go build ./...
go vet ./...
go test -count=1 ./...
grep -q '^- \[x\] M14' NEXT.md
grep -q '^- \[x\] M15' NEXT.md
grep -q '^- \[x\] DONE-1.03-REV' NEXT.md
```

Os testes `TestDONE103REV*` validam os marcadores de `NEXT.md`, a documentação
por versão em `docs/regras.md` e a separação de comportamento entre os perfis
1.02 e 1.03.
