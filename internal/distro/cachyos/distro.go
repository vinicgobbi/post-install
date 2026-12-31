package cachyos

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o CachyOS, com KDE Plasma ou GNOME.
func Distro() core.Distro {
	return core.Distro{
		Nome:      "CachyOS",
		Reconhece: func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.Arch && sys.ID == sysinfo.IDCachyOS },
		Desktops:  []sysinfo.Desktop{sysinfo.KDE, sysinfo.GNOME},
		Modulos:   func(d sysinfo.Desktop) []core.Module { return Modulos(d == sysinfo.KDE) },
		Pacotes:   pacotes.Pacman{},
	}
}
