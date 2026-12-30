package core

import "path/filepath"

// Os arquivos de configuração dos desktops, relativos à pasta Config/ do
// pacote: os usados por mais de um desktop ficam em comum/, e os outros na
// pasta do desktop, como no código (desktop/gnome, desktop/kde...).
const (
	ArqFavoritos       = "comum/favoritos.txt"
	ArqPastas          = "comum/pastas.txt"
	ArqOpenLogi        = "comum/openlogi/config.toml"
	ArqXCompose        = "comum/XCompose"
	ArqAtalhosGNOME    = "gnome/atalhos.dconf"
	ArqExtensoes       = "gnome/extensoes.txt"
	ArqExtensoesDconf  = "gnome/extensoes.dconf"
	ArqAtalhosCinnamon = "cinnamon/atalhos.dconf"
	ArqPainelKDE       = "kde/painel.appletsrc"
	ArqPainelKDEViews  = "kde/painel.plasmashellrc"
	// DirZsh é uma pasta: tudo nela vai para o custom do Oh My Zsh (aliases,
	// temas...), com as mesmas subpastas.
	DirZsh = "comum/zsh"
)

// NomesAntigos é o nome de cada arquivo na pasta GNOME/ das versões até a
// 4.0.0, que guardava tudo junto. Quem atualiza a partir delas recebe o
// binário novo, mas não a pasta Config/ (as versões antigas só atualizam a
// GNOME/ e a Wallpapers/): até a próxima atualização, feita pelo binário
// novo, os arquivos são lidos da GNOME/.
var NomesAntigos = map[string]string{
	ArqFavoritos:       "favoritos.txt",
	ArqPastas:          "pastas.txt",
	ArqAtalhosGNOME:    "atalhos.dconf",
	ArqExtensoes:       "extensoes.txt",
	ArqExtensoesDconf:  "extensoes.dconf",
	ArqAtalhosCinnamon: "atalhos-cinnamon.dconf",
	ArqPainelKDE:       "painel-kde.appletsrc",
	ArqPainelKDEViews:  "painel-kde.plasmashellrc",
}

// CaminhoConfig é o caminho do arquivo arq (uma das constantes Arq*) na
// pasta dir; na GNOME/ antiga (legada), com o nome antigo.
func CaminhoConfig(dir string, legada bool, arq string) string {
	if legada {
		if antigo, ok := NomesAntigos[arq]; ok {
			return filepath.Join(dir, antigo)
		}
	}
	return filepath.Join(dir, filepath.FromSlash(arq))
}

// Config é o caminho do arquivo arq na pasta de configuração desta execução.
func (c *Ctx) Config(arq string) string {
	return CaminhoConfig(c.ConfigDir, c.ConfigLegada, arq)
}
