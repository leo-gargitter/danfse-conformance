package rules

import "testing"

func TestIsBlockTitleNaoConfundeEnderecoComTitulo(t *testing.T) {
	if isBlockTitle("RUA DO INTERMEDIARIO, 300, BELA VISTA") {
		t.Fatal("endereço em caixa alta com palavra-chave não pode ser título de bloco")
	}
	if isBlockTitle("RUA DO INTERMEDIARIO, 300") {
		t.Fatal("endereço com número não pode ser título de bloco")
	}
	if !isBlockTitle("DADOS DA NFS-E") || !isBlockTitle("PRESTADOR DE SERVICOS") {
		t.Fatal("títulos reais devem continuar sendo títulos")
	}
}
