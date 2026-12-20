package gnome

import (
	"github.com/vinicgobbi/post-install/internal/comum/papelparede"
	"github.com/vinicgobbi/post-install/internal/core"
)

// PapelParede copia o papel de parede escolhido e o aplica no GNOME.
func PapelParede() core.Module {
	return core.Module{
		ID:    core.IDPapelDeParede,
		Grupo: core.GrupoDesktop,
		Title: "Papel de parede",
		Desc:  "Copia o papel de parede escolhido para ~/.local/share/backgrounds e aplica no GNOME",
		Run: func(c *core.Ctx) error {
			return papelparede.Aplicar(c, func(destino string) string {
				uri := papelparede.URI(destino)
				return `gsettings set org.gnome.desktop.background picture-uri ` + shQuote(uri) + `
gsettings set org.gnome.desktop.background picture-uri-dark ` + shQuote(uri) + `
gsettings set org.gnome.desktop.background picture-options 'zoom'`
			})
		},
	}
}
