package plataforma

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/distro/arch"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/mint"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/distro/zorin"
)

// Todas são as distribuições suportadas. Para adicionar uma, crie o pacote
// dela em internal/distro e inclua o Distro() dele aqui. O Ubuntu vem
// primeiro: a lista de todos os módulos (Todos) parte da dele.
func Todas() []core.Distro {
	return []core.Distro{
		ubuntu.Distro(),
		mint.Distro(),
		zorin.Distro(),
		fedora.Distro(),
		silverblue.Distro(),
		cachyos.Distro(),
		arch.Distro(),
	}
}
