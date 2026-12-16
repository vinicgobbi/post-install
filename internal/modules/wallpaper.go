package modules

import (
	"github.com/vinicgobbi/post-install/internal/desktop/cinnamon"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
)

var papelParede = comVariantes(gnome.PapelParede(), Module{
	Arch: &Variante{},
	// No KDE, também nas telas de bloqueio e de login (veja kde.PapelParede).
	KDE:        comoVariante(kde.PapelParede()),
	Fedora:     &Variante{},
	Silverblue: &Variante{},
	Mint:       comoVariante(cinnamon.PapelParede()),
})
