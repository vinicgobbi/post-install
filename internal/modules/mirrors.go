package modules

import (
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
)

var mirrors = comVariantes(ubuntu.Mirrors(), Module{
	Arch:   comoVariante(cachyos.Mirrors()),
	Fedora: comoVariante(fedora.Mirrors()),
})
