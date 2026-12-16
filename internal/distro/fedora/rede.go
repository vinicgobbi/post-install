package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// instalarTailscaleRPM segue https://pkgs.tailscale.com/stable/#fedora.
func instalarTailscaleRPM(c *core.Ctx) error {
	return step(
		func() error { return rede.ConfigurarRepoTailscaleRPM(c) },
		func() error { return c.Pacotes.Instalar(c, nil, "tailscale") },
	)
}

func instalarVirtManagerFedora(c *core.Ctx) error {
	c.Log.Infof("Instalando virt-manager (QEMU/KVM + libvirt)...")
	rede.AvisarSemVirtualizacao(c)
	pkgs := append([]string{"virt-manager"}, rede.PacotesLibvirt...)
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, pkgs...) },
		func() error {
			return c.Run("systemctl", append([]string{"enable", "--now"}, rede.SocketsLibvirt()...)...)
		},
		func() error { return usuario.AdicionarAoGrupo(c, "libvirt") },
		func() error { return usuario.AdicionarAoGrupo(c, "kvm") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("virt-manager instalado. '%s' foi adicionado aos grupos libvirt/kvm (é preciso reabrir a sessão para valer).", c.User)
	return nil
}

// Tailscale instala o Tailscale e o Trayscale.
func Tailscale() core.Module {
	return core.Module{
		ID:    "tailscale",
		Grupo: core.GrupoRede,
		Title: "Tailscale + Trayscale",
		Desc:  "Tailscale (VPN mesh, pelo repositório oficial) e o cliente gráfico Trayscale via Flatpak",
		Run: func(c *core.Ctx) error {
			return rede.InstalarTailscale(c, instalarTailscaleRPM, flatpak.FlathubCompleto)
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
		Run:   instalarVirtManagerFedora,
	}
}

// OVPN importa os perfis OpenVPN. O pacote "-gnome" traz o diálogo de
// autenticação GTK; no KDE (kde), o plasma-nm-openvpn traz o do Plasma.
func OVPN(kde bool) core.Module {
	return rede.OVPN(func(c *core.Ctx) error {
		pkgs := []string{"NetworkManager-openvpn-gnome"}
		if kde {
			pkgs = []string{"NetworkManager-openvpn", "plasma-nm-openvpn"}
		}
		if c.Pacotes.Instalado(c, pkgs[len(pkgs)-1]) {
			return nil
		}
		return c.Pacotes.Instalar(c, nil, pkgs...)
	})
}

// Firewall instala a interface gráfica do firewalld. O Fedora usa o
// firewalld, que já vem ativo (o ufw conflitaria com ele); o equivalente ao
// gufw é o firewall-config no GNOME e o plasma-firewall (o módulo de firewall
// das Configurações do Plasma) no KDE (kde). A zona padrão fica como está:
// como no Ubuntu, o módulo não cria regras.
func Firewall(kde bool) core.Module {
	return core.Module{
		ID:    "firewall",
		Grupo: core.GrupoRede,
		Title: "Firewall (firewalld)",
		Desc:  "Instala a interface gráfica do firewalld que já vem ativo no Fedora: o firewall-config no GNOME e o plasma-firewall no KDE (não muda a zona nem cria regras)",
		Run: func(c *core.Ctx) error {
			gui := "firewall-config"
			if kde {
				gui = "plasma-firewall"
			}
			c.Log.Infof("Instalando o %s...", gui)
			if err := c.Pacotes.Instalar(c, nil, gui); err != nil {
				return err
			}
			c.Log.Successf("%s instalado; o firewalld segue com a configuração padrão do Fedora.", gui)
			return nil
		},
	}
}
