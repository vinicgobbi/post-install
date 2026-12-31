package plataforma

import (
	"testing"

	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Cada combinação suportada é reconhecida por uma distribuição só, com o
// desktop dela; uma desconhecida é erro.
func TestPara(t *testing.T) {
	for _, c := range []struct {
		sys  sysinfo.Info
		nome string
	}{
		{sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", Desktop: sysinfo.GNOME}, "Ubuntu"},
		{sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", Desktop: sysinfo.KDE}, "Ubuntu"},
		{sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, Desktop: sysinfo.Cinnamon}, "Linux Mint"},
		{sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin, Desktop: sysinfo.GNOME}, "Zorin OS"},
		{sysinfo.Info{Familia: sysinfo.Fedora, ID: "fedora", Desktop: sysinfo.KDE}, "Fedora"},
		{sysinfo.Info{Familia: sysinfo.FedoraAtomico, ID: "fedora", Desktop: sysinfo.GNOME}, "Fedora Silverblue"},
		{sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.GNOME}, "CachyOS"},
		{sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDArch, Desktop: sysinfo.GNOME}, "Arch Linux"},
	} {
		d, err := Para(&c.sys)
		if err != nil || d.Nome != c.nome {
			t.Errorf("%+v: %q, %v; esperado %q", c.sys, d.Nome, err, c.nome)
			continue
		}
		if len(d.Modulos(c.sys.Desktop)) == 0 {
			t.Errorf("%s com %s sem módulos", d.Nome, c.sys.Desktop)
		}
	}
	if _, err := Para(&sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "pop", PrettyName: "Pop!_OS"}); err == nil {
		t.Error("um sistema que nenhuma distribuição reconhece deveria ser erro")
	}
	if _, err := Para(&sysinfo.Info{Familia: sysinfo.Arch, ID: "manjaro", PrettyName: "Manjaro"}); err == nil {
		t.Error("um derivado do Arch não suportado deveria ser erro")
	}
}

// Cada ID aparece uma vez em Todos, e todos os de cada distribuição estão
// lá.
func TestTodos(t *testing.T) {
	vistos := map[string]bool{}
	for _, m := range Todos() {
		if vistos[m.ID] {
			t.Errorf("%s repetido", m.ID)
		}
		vistos[m.ID] = true
	}
	for _, d := range Todas() {
		for _, desk := range d.Desktops {
			for _, m := range d.Modulos(desk) {
				if !vistos[m.ID] {
					t.Errorf("%s (%s, %s) fora de Todos", m.ID, d.Nome, desk)
				}
			}
		}
	}
}
