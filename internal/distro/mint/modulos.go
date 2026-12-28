package mint

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/cinnamon"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/pins"
)

// Modulos são os módulos do Ubuntu, com os do Cinnamon no lugar dos do
// GNOME. O Mint tem a identidade visual dele (Mint-Y): o post-install não
// mexe no tema nem nos ícones.
func Modulos() []core.Module {
	lista := core.Sem(core.Trocar(ubuntu.Modulos(false),
		Flatpaks(),
		cinnamon.PapelParede(),
		// As extensões do GNOME Shell não rodam no Cinnamon: os equivalentes
		// das de lock keys e do GSConnect são applets da Cinnamon Spices.
		cinnamon.Applets(pins.SpicesApplets),
		cinnamon.Atalhos(),
		cinnamon.Nemo(),
		cinnamon.Favoritos(),
	), "temas_yaru")
	// Antes dos favoritos, que fixam na barra o terminal instalado.
	return core.Antes(lista, "menu_apps", Ptyxis())
}
