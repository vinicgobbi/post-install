package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o Fedora Workstation (GNOME) e o Fedora KDE Plasma.
func Distro() core.Distro {
	return core.Distro{
		Nome:      "Fedora",
		Reconhece: func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.Fedora },
		Desktops:  []sysinfo.Desktop{sysinfo.GNOME, sysinfo.KDE},
		Modulos:   func(d sysinfo.Desktop) []core.Module { return Modulos(d == sysinfo.KDE) },
		Pacotes:   pacotes.Dnf{},
	}
}
