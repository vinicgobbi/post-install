package modules

import (
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
)

var atalhosGnome = comVariantes(gnome.Atalhos(garantirFlathub), Module{
	Arch: &Variante{},
	// No KDE, o Print continua com o Spectacle, que ganha os atalhos do
	// GNOME (veja kde.Atalhos). No Ubuntu (Kubuntu), o pacote do Spectacle é
	// o kde-spectacle.
	KDE: comoVariante(naHora(kde.Atalhos(""), func(c *Ctx) Module {
		if ehFedora(c) || ehArch(c) {
			return kde.Atalhos("spectacle")
		}
		return kde.Atalhos("kde-spectacle")
	})),
	Fedora:     &Variante{},
	Silverblue: &Variante{},
	// O Cinnamon guarda os atalhos em outro lugar e em outro formato (o
	// binding é uma lista), daí o arquivo próprio. A captura é do Flameshot
	// no X11: no Cinnamon, o portal ignora o modo interativo do Gradia e
	// devolve a tela inteira. No Wayland, os atalhos caem na captura padrão
	// do Cinnamon.
	Mint: &Variante{
		Title: "Atalhos do Cinnamon",
		Desc:  "Aplica GNOME/atalhos-cinnamon.dconf: Print e Shift+Super+S abrem o Flameshot no X11 (no Wayland, a captura padrão do Cinnamon) e Super+L bloqueia a tela",
		Run: func(c *Ctx) error {
			return gnome.AplicarAtalhos(c, "atalhos-cinnamon.dconf", "/org/cinnamon/", "Cinnamon",
				func(c *Ctx) error { return garantir(c, "flameshot", "flameshot") })
		},
	},
})
