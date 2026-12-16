package modules

import (
	"github.com/vinicgobbi/post-install/internal/desktop/cinnamon"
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
	Mint:       comoVariante(cinnamon.Atalhos()),
})
