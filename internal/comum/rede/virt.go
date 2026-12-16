package rede

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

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
