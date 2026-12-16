package modules

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/papelparede"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
)

var papelParede = comVariantes(gnome.PapelParede(), Module{
	Arch: &Variante{},
	// No KDE, também nas telas de bloqueio e de login (veja kde.PapelParede).
	KDE:        comoVariante(kde.PapelParede()),
	Fedora:     &Variante{},
	Silverblue: &Variante{},
	Mint: &Variante{
		Desc: "Copia o papel de parede escolhido para ~/.local/share/backgrounds e aplica no Cinnamon",
		Run: func(c *Ctx) error {
			return papelparede.Aplicar(c, func(destino string) string {
				return `gsettings set org.cinnamon.desktop.background picture-uri ` + shQuote(papelparede.URI(destino)) + `
gsettings set org.cinnamon.desktop.background picture-options 'zoom'`
			})
		},
	},
})

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
