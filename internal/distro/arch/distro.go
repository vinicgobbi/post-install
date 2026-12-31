// Package arch é o Arch Linux com GNOME, sobre os módulos do CachyOS, com o
// que só existe no AUR vindo do Chaotic-AUR quando há binário lá.
package arch

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Distro é o Arch Linux, só com GNOME.
func Distro() core.Distro {
	return core.Distro{
		Nome:      "Arch Linux",
		Reconhece: func(sys *sysinfo.Info) bool { return sys.Familia == sysinfo.Arch && sys.ID == sysinfo.IDArch },
		Desktops:  []sysinfo.Desktop{sysinfo.GNOME},
		Modulos:   func(sysinfo.Desktop) []core.Module { return Modulos() },
		Pacotes:   pacotes.Pacman{},
	}
}
