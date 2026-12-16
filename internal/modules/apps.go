package modules

import (
	"github.com/vinicgobbi/post-install/internal/comum/appimage"
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/mint"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/pins"
)

var moduloSolaar = comVariantes(ubuntu.Solaar(), Module{
	Arch:       comoVariante(cachyos.Solaar()),
	Fedora:     comoVariante(fedora.Solaar()),
	Silverblue: comoVariante(silverblue.Solaar()),
})

var removerLibreoffice = comVariantes(ubuntu.RemoverLibreoffice(), Module{
	Arch:   comoVariante(cachyos.RemoverLibreoffice()),
	Fedora: comoVariante(fedora.RemoverLibreoffice()),
})

// No Kubuntu, a loja de apps é o Discover.
var flatpaks = comVariantes(naHora(ubuntu.Flatpaks(false), func(c *Ctx) Module { return ubuntu.Flatpaks(ehKDE(c)) }), Module{
	Arch:   comoVariante(cachyos.Flatpaks()),
	Fedora: comoVariante(fedora.Flatpaks()),
	// Como no Workstation: o Flatpak e o GNOME Software já vêm na imagem.
	Silverblue: &Variante{},
	Mint:       comoVariante(mint.Flatpaks()),
})

var flatpaksJogos = comVariantes(flatpak.Jogos(flatpak.Flathub), Module{
	Arch:       comoVariante(flatpak.Jogos(flatpak.Flathub)),
	Fedora:     comoVariante(flatpak.Jogos(flatpak.FlathubCompleto)),
	Silverblue: &Variante{},
})

var appimages = comVariantes(appimage.AppImages(), Module{
	Arch:   &Variante{},
	Fedora: &Variante{},
	// No Silverblue as ferramentas ficam na box: o FUSE 2 entra pelas
	// camadas, e os AppImages rodam no host.
	Silverblue: &Variante{Deps: []string{}, Camadas: []string{"fuse-libs"}},
})

var bitwarden = comVariantes(ubuntu.Bitwarden(), Module{
	Arch:       comoVariante(cachyos.Bitwarden()),
	Fedora:     comoVariante(fedora.Bitwarden()),
	Silverblue: comoVariante(silverblue.Bitwarden()),
})

var chrome = comVariantes(ubuntu.Chrome(), Module{
	Arch:       comoVariante(cachyos.Chrome(pins.AUR)),
	Fedora:     comoVariante(fedora.Chrome()),
	Silverblue: comoVariante(silverblue.Chrome()),
})
