package modules

import (
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
)

var atualizacao = comVariantes(ubuntu.Atualizacao(), Module{
	Arch:       comoVariante(cachyos.Atualizacao()),
	Fedora:     comoVariante(fedora.Atualizacao()),
	Silverblue: comoVarianteSilverblue(silverblue.Atualizacao()),
})

var limpeza = comVariantes(ubuntu.Limpeza(), Module{
	Arch:       comoVariante(cachyos.Limpeza()),
	Fedora:     comoVariante(fedora.Limpeza()),
	Silverblue: comoVarianteSilverblue(silverblue.Limpeza()),
})
