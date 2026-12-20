package cinnamon

import (
	"github.com/vinicgobbi/post-install/internal/comum/papelparede"
	"github.com/vinicgobbi/post-install/internal/core"
)

// PapelParede copia o papel de parede escolhido e o aplica no Cinnamon.
func PapelParede() core.Module {
	return core.Module{
		ID:    core.IDPapelDeParede,
		Grupo: core.GrupoDesktop,
		Title: "Papel de parede",
		Desc:  "Copia o papel de parede escolhido para ~/.local/share/backgrounds e aplica no Cinnamon",
		Run: func(c *core.Ctx) error {
			return papelparede.Aplicar(c, func(destino string) string {
				return `gsettings set org.cinnamon.desktop.background picture-uri ` + shQuote(papelparede.URI(destino)) + `
gsettings set org.cinnamon.desktop.background picture-options 'zoom'`
			})
		},
	}
}
