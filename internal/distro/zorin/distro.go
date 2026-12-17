package zorin

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o Zorin OS Core, com GNOME.
func Distro() core.Distro {
	return core.Distro{
		Nome:      "Zorin OS",
		Reconhece: func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.Ubuntu && sys.ID == sysinfo.IDZorin },
		Desktops:  []sysinfo.Desktop{sysinfo.GNOME},
		Modulos:   func(sysinfo.Desktop) []core.Module { return Modulos() },
		Pacotes:   pacotes.Apt{},
	}
}
