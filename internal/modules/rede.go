package modules

import (
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
)

var tailscale = comVariantes(ubuntu.Tailscale(), Module{
	Arch:       comoVariante(cachyos.Tailscale()),
	Fedora:     comoVariante(fedora.Tailscale()),
	Silverblue: comoVarianteSilverblue(silverblue.Tailscale()),
})

// No Kubuntu, a interface é a do Plasma; no CachyOS com KDE, segue o gufw.
var firewall = comVariantes(naHora(rede.Ufw(false), func(c *Ctx) Module { return rede.Ufw(ehKDE(c)) }), Module{
	Arch:       comoVariante(rede.Ufw(false)),
	Fedora:     comoVariante(naHora(fedora.Firewall(false), func(c *Ctx) Module { return fedora.Firewall(ehKDE(c)) })),
	Silverblue: &Variante{Camadas: []string{"firewall-config"}},
})

var ovpn = comVariantes(naHora(ubuntu.OVPN(false), func(c *Ctx) Module { return ubuntu.OVPN(ehKDE(c)) }), Module{
	Arch:       comoVariante(cachyos.OVPN()),
	Fedora:     comoVariante(naHora(fedora.OVPN(false), func(c *Ctx) Module { return fedora.OVPN(ehKDE(c)) })),
	Silverblue: &Variante{Camadas: []string{"NetworkManager-openvpn-gnome"}},
})

var virtManager = comVariantes(ubuntu.VirtManager(), Module{
	Arch:       comoVariante(cachyos.VirtManager()),
	Fedora:     comoVariante(fedora.VirtManager()),
	Silverblue: comoVarianteSilverblue(silverblue.VirtManager()),
})
