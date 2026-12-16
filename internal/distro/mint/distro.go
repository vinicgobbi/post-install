package mint

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o Linux Mint com Cinnamon.
func Distro() core.Distro {
	return core.Distro{
		Nome:      "Linux Mint",
		Reconhece: func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.Ubuntu && sys.Mint() },
		Desktops:  []sysinfo.Desktop{sysinfo.Cinnamon},
		Modulos:   func(sysinfo.Desktop) []core.Module { return Modulos() },
		Pacotes:   pacotes.Apt{},
	}
}
