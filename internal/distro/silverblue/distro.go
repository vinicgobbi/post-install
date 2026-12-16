package silverblue

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o Fedora Silverblue (GNOME): os pacotes do host vão para as
// camadas do rpm-ostree, e os grupos do sistema são copiados para o
// /etc/group antes do usermod.
func Distro() core.Distro {
	return core.Distro{
		Nome:          "Fedora Silverblue",
		Reconhece:     func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.FedoraAtomico },
		Desktops:      []sysinfo.Desktop{sysinfo.GNOME},
		Modulos:       func(sysinfo.Desktop) []core.Module { return Modulos() },
		Pacotes:       pacotes.Camadas{},
		PrepararGrupo: CopiarGrupoDoSistema,
	}
}
