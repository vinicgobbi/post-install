// Package rede tem as peças dos módulos de rede e virtualização que mais de
// uma distribuição usa: Tailscale, ufw, perfis OpenVPN e libvirt.
package rede

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// SocketsLibvirt são os sockets do systemd dos daemons modulares do libvirt.
func SocketsLibvirt() []string {
	var out []string
	for _, d := range driversLibvirt {
		out = append(out, "virt"+d+"d.socket", "virt"+d+"d-ro.socket", "virt"+d+"d-admin.socket")
	}
	return out
}

// AvisarSemVirtualizacao avisa quando a CPU não anuncia VT-x/AMD-V.
func AvisarSemVirtualizacao(c *core.Ctx) {
	if cpu, err := c.ReadFile("/proc/cpuinfo"); err == nil &&
		!strings.Contains(string(cpu), "vmx") && !strings.Contains(string(cpu), "svm") {
		c.Log.Warnf("CPU sem suporte a virtualização por hardware (VT-x/AMD-V) ou não habilitado na BIOS/UEFI — o KVM pode não funcionar.")
	}
}

// driversLibvirt são os daemons modulares que o virt-manager usa com o QEMU
// (https://libvirt.org/daemons.html): no Fedora o libvirt roda assim, cada
// driver no seu virt<driver>d, iniciado pelos sockets do systemd, em vez do
// libvirtd monolítico do Ubuntu.
var driversLibvirt = []string{"qemu", "network", "nodedev", "nwfilter", "secret", "storage"}

// PacotesLibvirt são os daemons do libvirt com o QEMU/KVM no Fedora.
var PacotesLibvirt = []string{"qemu-kvm", "libvirt-daemon-kvm", "libvirt-daemon-config-network"}

// InstalarVirtManagerLibvirtd instala os pacotes e ativa o libvirtd
// monolítico (Ubuntu e Arch).
func InstalarVirtManagerLibvirtd(c *core.Ctx, pkgs ...string) error {
	c.Log.Infof("Instalando virt-manager (QEMU/KVM + libvirt)...")
	AvisarSemVirtualizacao(c)
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, pkgs...) },
		func() error { return c.Run("systemctl", "enable", "--now", "libvirtd") },
		func() error { return usuario.AdicionarAoGrupo(c, "libvirt") },
		func() error { return usuario.AdicionarAoGrupo(c, "kvm") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("virt-manager instalado. '%s' foi adicionado aos grupos libvirt/kvm (é preciso reabrir a sessão para valer).", c.User)
	return nil
}
