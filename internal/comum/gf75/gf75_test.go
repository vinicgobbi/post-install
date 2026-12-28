package gf75

import (
	"testing"

	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

func TestAsset(t *testing.T) {
	for _, c := range []struct {
		nome, sufixo string
		want         bool
	}{
		{"gf75_0.8.1_amd64.deb", ".deb", true},
		{"gf75_0.8.1_amd64.deb", ".rpm", false},
		{"gf75_0.8.1_arm64.deb", ".deb", false},
		{"gf75-0.8.1-1.x86_64.rpm", ".rpm", true},
		{"gf75-0.8.1-1.x86_64.rpm", ".deb", false},
		{"gf75-0.8.1-1.aarch64.rpm", ".rpm", false},
		{"SHA256SUMS", ".deb", false},
	} {
		if got := asset(c.nome, c.sufixo); got != c.want {
			t.Errorf("asset(%q, %q) = %v, esperado %v", c.nome, c.sufixo, got, c.want)
		}
	}
}

func TestDisponivel(t *testing.T) {
	for _, c := range []struct {
		nome string
		sys  sysinfo.Info
		want bool
	}{
		{"Ubuntu 22.04", sysinfo.Info{Familia: sysinfo.Ubuntu, UbuntuVersion: "22.04", Arch: "amd64"}, false},
		{"Ubuntu 24.04", sysinfo.Info{Familia: sysinfo.Ubuntu, UbuntuVersion: "24.04", Arch: "amd64"}, true},
		{"Ubuntu 26.10", sysinfo.Info{Familia: sysinfo.Ubuntu, UbuntuVersion: "26.10", Arch: "amd64"}, true},
		{"Ubuntu arm64", sysinfo.Info{Familia: sysinfo.Ubuntu, UbuntuVersion: "24.04", Arch: "arm64"}, false},
		{"Mint 21 (base 22.04)", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, VersionID: "21.3", UbuntuVersion: "22.04", Arch: "amd64"}, false},
		{"Zorin 18 (base 24.04)", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin, VersionID: "18", UbuntuVersion: "24.04", Arch: "amd64"}, true},
		{"Fedora 44", sysinfo.Info{Familia: sysinfo.Fedora, VersionID: "44", Arch: "amd64"}, true},
		{"Fedora arm64", sysinfo.Info{Familia: sysinfo.Fedora, VersionID: "44", Arch: "arm64"}, false},
	} {
		if got := disponivel(&c.sys); got != c.want {
			t.Errorf("%s: disponivel = %v, esperado %v", c.nome, got, c.want)
		}
	}
}
