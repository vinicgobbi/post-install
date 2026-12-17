package dev

import (
	"strings"
	"testing"
)

func TestFaixaSubID(t *testing.T) {
	conteudo := "ana:100000:65536\nbia:165536:65536\n"
	if _, falta := faixaSubID(conteudo, "ana", "1000"); falta {
		t.Error("ana já tem faixa")
	}
	if _, falta := faixaSubID("1500:100000:65536\n", "joao.ad", "1500"); falta {
		t.Error("faixa pelo UID não reconhecida")
	}
	if linha, falta := faixaSubID(conteudo, "joao.ad", "15001"); !falta || linha != "joao.ad:231072:65536\n" {
		t.Errorf("linha = %q, falta = %v", linha, falta)
	}
	if linha, _ := faixaSubID("", "joao.ad", "15001"); linha != "joao.ad:100000:65536\n" {
		t.Errorf("arquivo vazio: linha = %q", linha)
	}
	// Sem a quebra de linha no fim, a faixa nova não gruda na da bia.
	if linha, _ := faixaSubID(strings.TrimSuffix(conteudo, "\n"), "joao.ad", "15001"); linha != "\njoao.ad:231072:65536\n" {
		t.Errorf("arquivo sem \\n no fim: linha = %q", linha)
	}
}

func TestGcmTarGz(t *testing.T) {
	for nome, want := range map[string]bool{
		"gcm-linux-x64-3.0.2.tar.gz":         true,
		"gcm-linux-x64-3.0.2-symbols.tar.gz": false,
		"gcm-linux-arm64-3.0.2.tar.gz":       false,
		"gcm-linux-x64-3.0.2.deb":            false,
	} {
		if got := gcmTarGz(nome); got != want {
			t.Errorf("gcmTarGz(%q) = %v, esperado %v", nome, got, want)
		}
	}
}
