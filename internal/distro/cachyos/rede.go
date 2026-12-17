package cachyos

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Tailscale instala o Tailscale e o Trayscale.
func Tailscale() core.Module {
	return core.Module{
		ID:    "tailscale",
		Grupo: core.GrupoRede,
		Title: "Tailscale + Trayscale",
		Desc:  "Tailscale (VPN mesh, pelo pacote dos repositórios oficiais) e o cliente gráfico Trayscale via Flatpak",
		Run: func(c *core.Ctx) error {
			return rede.InstalarTailscale(c, func(c *core.Ctx) error { return c.Pacotes.Instalar(c, nil, "tailscale") }, flatpak.Flathub)
		},
	}
}

// VirtManager instala o QEMU/KVM, o libvirt e o virt-manager.
//
// O libvirt do Arch usa o libvirtd monolítico (como o Ubuntu); o
// dnsmasq faz o DHCP da rede padrão.
func VirtManager() core.Module {
	return core.Module{
		ID:    "virt_manager",
		Grupo: core.GrupoRede,
		Title: "virt-manager (QEMU/KVM)",
		Desc:  "QEMU/KVM, libvirt e a interface gráfica virt-manager para máquinas virtuais",
		Run: func(c *core.Ctx) error {
			return rede.InstalarVirtManagerLibvirtd(c, "virt-manager", "qemu-desktop", "libvirt", "dnsmasq")
		},
	}
}

// OVPN importa os perfis OpenVPN. O plugin do NetworkManager basta: o
// plasma-nm já inclui o OpenVPN.
func OVPN() core.Module {
	return rede.OVPN(func(c *core.Ctx) error {
		if c.Pacotes.Instalado(c, "networkmanager-openvpn") {
			return nil
		}
		return c.Pacotes.Instalar(c, nil, "networkmanager-openvpn")
	})
}
