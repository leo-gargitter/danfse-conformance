// Package rules mantém o catálogo de regras extraído da NT 008 v1.02.
package rules

import (
	"fmt"

	"github.com/leo-gargitter/danfse-conformidade/internal/report"
)

type Rule struct {
	ID          string
	Section     string
	Severity    report.Severity
	Description string
	Check       CheckFunc
}

func Catalog() []Rule {
	return CatalogFor(DefaultVersion)
}

func CatalogFor(v Version) []Rule {
	header := headerLabelFor(v)
	p06Desc := fmt.Sprintf("Cabeçalho contém %q e \"Documento Auxiliar da NFS-e\" em negrito, 9 pt, Arial", header)
	p15Desc := "Campos mínimos por bloco presentes (Identificação, Prestador, Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS, Totais, Complementares)"
	p16Desc := "Supressões permitidas respeitadas (blocos suprimidos trazem os textos de substituição; canhoto opcional)"
	p17Desc := "Valores impressos conferem com o XML (CNPJ/CPF, número, datas, valores) e nada é inventado"
	p18Desc := "Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5)"
	if v == Version103 {
		p06Desc = fmt.Sprintf("Cabeçalho contém %q e \"Documento Auxiliar da NFS-e\" em negrito, 9 pt, Arial (no DANFSe Especial: \"DANFSe Especial v1.0\", \"Operação Não Sujeita ao ISSQN\" 8 pt e ambiente 6 pt)", header)
		p15Desc = "Campos mínimos por bloco presentes (Identificação, Prestador, Tomador, Destinatário, Intermediário, Serviço, ISSQN, Federal, IBS/CBS, Simples Nacional 2.1.11, Totais 2.1.12, Complementares 2.1.13, Canhoto 2.1.14; 2.1.3 regApIBSCBSSN e 2.1.7 cAtvSN suprimíveis se ausentes no XML; na 1.03: Total de Ajustes (Deduções/Reduções) 2.1.8, OPERAÇÃO NÃO SUJEITA AO ISSQN, Contribuições Sociais – Retidas, PIS/COFINS de apuração própria até competência 2026, ordem fixa das Informações Complementares com Inf. Imóvel - CIB/CEP, Insc. Imob. e Alíquota no Simples Nacional nos tributos aproximados; no DANFSe Especial: seção 3.1.1–3.1.6)"
		p16Desc = "Supressões permitidas respeitadas (2.3.3: bloco Simples Nacional suprimível quando opSimpNac=1; blocos suprimidos trazem os textos de substituição; canhoto opcional; no DANFSe Especial: seção 3.3 e notas do item 3.4.1)"
		p17Desc = "Valores impressos conferem com o XML (CNPJ/CPF, número, datas, valores) e nada é inventado (inclui valores do Simples Nacional, descrições de regApIBSCBSSN e cAtvSN e DANFSe Especial; na 1.03: Total de Ajustes, Ajustes da Base de Cálculo sem sinal algébrico, Contribuições Sociais – Retidas somadas, PIS/COFINS por competência e Valor Líquido da NFS-e + IBS/CBS quando não há grupo IBS/CBS na DPS)"
		p18Desc = "Posição/tamanho mínimo dos campos do bloco de identificação (tabela 2.4.5; no DANFSe Especial: formulário/Anexo II, seção 3.2)"
	}
	return []Rule{
		{"R-001", "2.2", report.SeverityError, "PDF tem exatamente 1 página", checkP01},
		{"R-002", "2.2.1", report.SeverityError, "Retrato, papel no mínimo A4 (210×297 mm = 595×842 pt)", checkP02},
		{"R-003", "2.2.2", report.SeverityError, "Margens entre o corpo impresso e a borda: 0,15–0,20 cm", checkP03},
		{"R-004", "2.2.3", report.SeverityError, "Borda da página 1 pt; linhas divisórias 0,5 pt", checkP04},
		{"R-005", "2.2.3", report.SeverityError, "Cabeçalho, títulos de bloco, \"Emitente da NFS-e\" e \"Valor Líquido da NFS-e + IBS/CBS\" com fundo cinza 5%", checkP05},
		{"R-006", "2.4.3", report.SeverityError, p06Desc, checkP06For(v)},
		{"R-007", "2.4.3", report.SeverityError, "QR Code com ≥ 1,52×1,52 cm em X=17,48 cm / Y=1,67 cm", checkP07},
		{"R-008", "2.4.3", report.SeverityError, "Texto complementar do QR em 3 linhas, 6 pt, Microsoft Sans Serif", checkP08},
		{"R-009", "2.4.3", report.SeverityError, "Texto do QR aponta para https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave= + chave", checkP09},
		{"R-010", "2.4.3", report.SeverityError, "Com <tpAmb>=2, cabeçalho contém \"NFS-e SEM VALIDADE JURÍDICA\" em negrito 9 pt, vermelho", checkP10},
		{"R-011", "2.1.1/2.4.5", report.SeverityError, "Chave de acesso impressa em bloco único com 50 dígitos", checkP11},
		{"R-012", "2.4", report.SeverityError, "Títulos de bloco: 7 pt, negrito, Arial, caixa alta", checkP12},
		{"R-013", "2.4.2", report.SeverityError, "Labels de campo: 6 pt, negrito (7 pt caixa alta nos campos do bloco 2.1.2)", checkP13},
		{"R-014", "2.4.3/2.4.4", report.SeverityError, "Conteúdo: 7 pt, normal, Microsoft Sans Serif", checkP14},
		{"R-015", "2.1.x", report.SeverityError, p15Desc, checkP15For(v)},
		{"R-016", "2.3", report.SeverityWarn, p16Desc, checkP16For(v)},
		{"R-017", "2.1", report.SeverityError, p17Desc, checkP17For(v)},
		{"R-018", "2.4.5", report.SeverityError, p18Desc, checkP18For(v)},
	}
}
