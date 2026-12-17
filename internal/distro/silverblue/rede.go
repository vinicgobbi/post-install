package silverblue

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/rede"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Tailscale instala o Tailscale e o Trayscale.
//
// O daemon fica no host: o pacote entra pelas camadas, com o mesmo
// repositório RPM (o rpm-ostree lê o /etc/yum.repos.d).
func Tailscale() core.Module {
	return core.Module{
		ID:    "tailscale",
		Grupo: core.GrupoRede,
		Title: "Tailscale + Trayscale",
		Desc:  "Tailscale (VPN mesh, pelo repositório oficial) e o cliente gráfico Trayscale via Flatpak",
		Run: func(c *core.Ctx) error {
			return rede.InstalarTailscale(c, func(c *core.Ctx) error { return c.Pacotes.Instalar(c, nil, "tailscale") }, flatpak.FlathubCompleto)
		},
		Camadas:         []string{"tailscale"},
		PrepararCamadas: rede.ConfigurarRepoTailscaleRPM,
	}
}

// VirtManager instala o QEMU/KVM, o libvirt e o virt-manager.
func VirtManager() core.Module {
	return core.Module{
		ID:      "virt_manager",
		Grupo:   core.GrupoRede,
		Title:   "virt-manager (QEMU/KVM)",
		Desc:    "QEMU/KVM e libvirt no host e a interface gráfica virt-manager pelo Flatpak, para máquinas virtuais",
		Run:     InstalarVirtManager,
		Camadas: rede.PacotesLibvirt,
	}
}
