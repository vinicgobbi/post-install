package modules

import (
	"github.com/vinicgobbi/post-install/internal/desktop/cinnamon"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

var appsGnome = comVariantes(naHora(gnome.Menu(nil), func(c *Ctx) Module { return gnome.Menu(desktopsAtuais(c)) }), Module{
	Arch: &Variante{},
	// No Plasma, os painéis inteiros (com os apps fixados) vêm de um modelo
	// exportado da máquina de referência (veja kde.Paineis).
	KDE:        comoVariante(kde.Paineis()),
	Fedora:     &Variante{},
	Silverblue: &Variante{},
	Mint:       comoVariante(cinnamon.Favoritos()),
})

// desktopsAtuais são os nomes que o GNOME usa em OnlyShowIn/NotShowIn (o
// Ubuntu acrescenta "ubuntu", como em XDG_CURRENT_DESKTOP=ubuntu:GNOME, e o
// Zorin, "zorin"). O Cinnamon tem os dele (veja cinnamon.Favoritos).
func desktopsAtuais(c *Ctx) []string {
	if c.Sys.ID == "ubuntu" || c.Sys.ID == sysinfo.IDZorin {
		return []string{c.Sys.ID, "GNOME"}
	}
	return []string{"GNOME"}
}
