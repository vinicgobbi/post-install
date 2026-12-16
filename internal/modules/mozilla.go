package modules

import (
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
)

var firefoxThunderbird = comVariantes(ubuntu.FirefoxThunderbird(), Module{
	Arch:       comoVariante(cachyos.FirefoxThunderbird()),
	Fedora:     comoVariante(fedora.FirefoxThunderbird()),
	Silverblue: comoVariante(silverblue.FirefoxThunderbird()),
})
