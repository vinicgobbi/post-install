package ubuntu

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o Ubuntu, com GNOME, e o Kubuntu (o mesmo ID, com KDE Plasma).
func Distro() core.Distro {
	return core.Distro{
		Nome:      "Ubuntu",
		Reconhece: func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.Ubuntu && sys.ID == "ubuntu" },
		Desktops:  []sysinfo.Desktop{sysinfo.GNOME, sysinfo.KDE},
		Modulos:   func(d sysinfo.Desktop) []core.Module { return Modulos(d == sysinfo.KDE) },
		Pacotes:   pacotes.Apt{},
	}
}
