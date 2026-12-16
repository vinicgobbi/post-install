// Package zorin é o Zorin OS Core (GNOME), sobre a base do Ubuntu.
package zorin

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
)

// Modulos são os módulos do Ubuntu. O Zorin tem os temas dele: o
// post-install não mexe no tema nem nos ícones.
func Modulos() []core.Module {
	return core.Sem(core.Trocar(ubuntu.Modulos(false),
		// O Zorin acrescenta "zorin" aos nomes do GNOME em OnlyShowIn/NotShowIn.
		gnome.Menu([]string{"zorin", "GNOME"}),
	), "temas_yaru")
}
