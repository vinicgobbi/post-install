package ubuntu

import (
	"fmt"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// instalarTailscalePacote configura o repositório oficial do Tailscale
// (pkgs.tailscale.com, assinado) e instala o pacote — o mesmo que o
// install.sh deles faz, mas sem executar um script baixado como root.
func instalarTailscalePacote(c *core.Ctx) error {
	const (
		base    = "https://pkgs.tailscale.com/stable/ubuntu"
		keyring = "/usr/share/keyrings/tailscale-archive-keyring.gpg"
	)
	codename := c.Sys.Codename
	return step(
		func() error {
			err := repo.InstalarChaveAPT(c, base+"/"+codename+".noarmor.gpg", keyring, repo.FprTailscale)
			if err != nil {
				return fmt.Errorf("repositório do Tailscale indisponível para o Ubuntu %s: %w", codename, err)
			}
			return nil
		},
		func() error {
			return c.WriteFile("/etc/apt/sources.list.d/tailscale.list",
				"deb [signed-by="+keyring+"] "+base+" "+codename+" main\n", 0o644)
		},
		func() error { return pacotes.AtualizarListas(c) },
		func() error { return c.Pacotes.Instalar(c, nil, "tailscale") },
	)
}

// Tailscale instala o Tailscale e o Trayscale.
func Tailscale() core.Module {
	return core.Module{
		ID:    "tailscale",
		Grupo: core.GrupoRede,
		Title: "Tailscale + Trayscale",
		Desc:  "Tailscale (VPN mesh, pelo repositório oficial) e o cliente gráfico Trayscale via Flatpak",
		Run: func(c *core.Ctx) error {
			return rede.InstalarTailscale(c, instalarTailscalePacote, flatpak.Flathub)
		},
	}
}

// VirtManager instala o QEMU/KVM, o libvirt e o virt-manager.
func VirtManager() core.Module {
	return core.Module{
		ID:    "virt_manager",
		Grupo: core.GrupoRede,
		Title: "virt-manager (QEMU/KVM)",
		Desc:  "QEMU/KVM, libvirt e a interface gráfica virt-manager para máquinas virtuais",
		Run: func(c *core.Ctx) error {
			return rede.InstalarVirtManagerLibvirtd(c, "qemu-system-x86", "libvirt-daemon-system", "libvirt-clients", "bridge-utils", "virt-manager")
		},
	}
}

// OVPN importa os perfis OpenVPN. O pacote "-gnome" traz o diálogo de
// autenticação GTK; no Kubuntu (kde), o plugin do NetworkManager basta: o
// plasma-nm já inclui o OpenVPN.
func OVPN(kde bool) core.Module {
	return rede.OVPN(func(c *core.Ctx) error {
		if c.Pacotes.Instalado(c, "network-manager-openvpn") {
			return nil
		}
		if kde {
			return c.Pacotes.Instalar(c, nil, "network-manager-openvpn")
		}
		return c.Pacotes.Instalar(c, nil, "network-manager-openvpn", "network-manager-openvpn-gnome")
	})
}
