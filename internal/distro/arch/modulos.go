package arch

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/pins"
)

// Modulos são os módulos do CachyOS com GNOME, com o que é exclusivo dele
// trocado. O Chaotic-AUR vem logo depois da atualização, antes dos módulos
// que instalam dele.
func Modulos() []core.Module {
	lista := core.Trocar(cachyos.Modulos(false),
		Mirrors(),
		Chrome(),
		VSCode(),
		Node(),
		BotoesJanela(),
		// Nos repositórios do Arch, o python-nautilus virou nautilus-python.
		gnome.Nautilus(gnome.OpcoesNautilus{
			Pacotes:       []string{"nautilus-python", "python-gobject", "wl-clipboard", "xclip", "git"},
			VSCode:        pins.VSCodeNautilus,
			CopiarCaminho: pins.CopiarCaminho,
		}),
	)
	lista = core.Antes(lista, "cedilha", ChaoticAUR())
	return core.Antes(lista, "shell", Paru())
}
