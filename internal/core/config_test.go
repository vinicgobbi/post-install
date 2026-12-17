package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Na Config/, cada arquivo fica na pasta do desktop; na GNOME/ antiga, com o
// nome que tinha lá.
func TestCaminhoConfig(t *testing.T) {
	for _, cc := range []struct {
		arq    string
		legada bool
		want   string
	}{
		{ArqAtalhosCinnamon, false, "/p/Config/cinnamon/atalhos.dconf"},
		{ArqAtalhosCinnamon, true, "/p/Config/atalhos-cinnamon.dconf"},
		{ArqPainelKDE, true, "/p/Config/painel-kde.appletsrc"},
		{ArqFavoritos, false, "/p/Config/comum/favoritos.txt"},
		{"gnome/novo.txt", true, "/p/Config/gnome/novo.txt"}, // sem nome antigo
	} {
		if got := CaminhoConfig("/p/Config", cc.legada, cc.arq); got != cc.want {
			t.Errorf("CaminhoConfig(%q, %v) = %q, esperado %q", cc.arq, cc.legada, got, cc.want)
		}
	}
	c := &Ctx{ConfigDir: "/p/GNOME", ConfigLegada: true}
	if got := c.Config(ArqAtalhosGNOME); got != "/p/GNOME/atalhos.dconf" {
		t.Errorf("Config = %q", got)
	}
}

// Cada arquivo de configuração existe na Config/ do repositório, que vai
// para o pacote da release, e tem um nome antigo diferente dos outros.
func TestArquivosConfig(t *testing.T) {
	arqs := []string{ArqFavoritos, ArqPastas, ArqAtalhosGNOME, ArqExtensoes, ArqExtensoesDconf, ArqAtalhosCinnamon, ArqPainelKDE, ArqPainelKDEViews}
	if len(NomesAntigos) != len(arqs) {
		t.Errorf("%d nomes antigos para %d arquivos", len(NomesAntigos), len(arqs))
	}
	vistos := map[string]bool{}
	for _, arq := range arqs {
		if _, err := os.Stat(filepath.Join("..", "..", "Config", arq)); err != nil {
			t.Errorf("Config/%s: %v", arq, err)
		}
		antigo, ok := NomesAntigos[arq]
		if !ok || vistos[antigo] || strings.Contains(antigo, "/") {
			t.Errorf("nome antigo de %s: %q", arq, antigo)
		}
		vistos[antigo] = true
	}
}
