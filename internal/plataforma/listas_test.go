package plataforma

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// lista é a lista de módulos de uma combinação suportada.
type lista struct {
	nome    string
	modulos []Module
}

// listas são as listas de módulos de todas as distribuições e desktops.
func listas() []lista {
	var out []lista
	for _, d := range Todas() {
		for _, desk := range d.Desktops {
			out = append(out, lista{d.Nome + " (" + string(desk) + ")", d.Modulos(desk)})
		}
	}
	return out
}

// modulosDe é a lista da combinação dada.
func modulosDe(t *testing.T, sys sysinfo.Info) []Module {
	t.Helper()
	ms, err := Modulos(&sys)
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

// mapaDe indexa os módulos pelo ID.
func mapaDe(ms []Module) map[string]Module {
	out := map[string]Module{}
	for _, m := range ms {
		out[m.ID] = m
	}
	return out
}

// mesmoRun diz se os dois módulos rodam o mesmo código (o mesmo construtor):
// os closures de uma mesma função têm o mesmo endereço.
func mesmoRun(a, b Module) bool {
	return reflect.ValueOf(a.Run).Pointer() == reflect.ValueOf(b.Run).Pointer()
}

// ubuntuGNOME são os módulos do Ubuntu com GNOME, a base das outras listas.
func ubuntuGNOME(t *testing.T) []Module {
	return modulosDe(t, sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "24.04", Arch: "amd64", Desktop: sysinfo.GNOME})
}

// Em cada lista, os IDs são únicos e todo módulo tem Run.
func TestIDsUnicos(t *testing.T) {
	for _, l := range listas() {
		vistos := map[string]bool{}
		for _, m := range l.modulos {
			if vistos[m.ID] {
				t.Errorf("%s: ID duplicado: %s", l.nome, m.ID)
			}
			vistos[m.ID] = true
			if m.Run == nil {
				t.Errorf("%s: %s sem função Run", l.nome, m.ID)
			}
		}
	}
}

func TestGruposContiguos(t *testing.T) {
	ordem := []string{GrupoSistema, GrupoTerminal, GrupoAplicativos, GrupoDesenvolvimento, GrupoRede, GrupoDesktop, GrupoFinalizacao}
	for _, l := range listas() {
		pos := -1
		for _, m := range l.modulos {
			g := slices.Index(ordem, m.Grupo)
			if g < 0 {
				t.Errorf("%s: %s: grupo desconhecido %q", l.nome, m.ID, m.Grupo)
				continue
			}
			if g < pos {
				t.Errorf("%s: %s: grupo %q fora de ordem (os módulos de cada grupo precisam ficar juntos)", l.nome, m.ID, m.Grupo)
			}
			pos = g
		}
	}
}

// As dependências de cada módulo estão na mesma lista.
func TestDependenciasNaLista(t *testing.T) {
	for _, l := range listas() {
		ids := mapaDe(l.modulos)
		for _, m := range l.modulos {
			for _, d := range m.Deps {
				if _, ok := ids[d]; !ok {
					t.Errorf("%s: %s depende de %s, que não está na lista", l.nome, m.ID, d)
				}
			}
		}
	}
}

// No Mint (Cinnamon) só os temas ficam de fora; os outros módulos do grupo
// do desktop são os do Cinnamon, não os do GNOME (as extensões viram os
// applets do Cinnamon).
func TestModulosNoMint(t *testing.T) {
	disp := mapaDe(modulosDe(t, sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, UbuntuVersion: "24.04", Arch: "amd64", Desktop: sysinfo.Cinnamon}))
	for _, m := range ubuntuGNOME(t) {
		got, ok := disp[m.ID]
		if m.ID == "temas_yaru" {
			if ok {
				t.Errorf("%s não deveria estar disponível no Mint", m.ID)
			}
			continue
		}
		if !ok {
			t.Errorf("%s indisponível no Mint", m.ID)
			continue
		}
		if m.Grupo == GrupoDesktop && mesmoRun(got, m) {
			t.Errorf("%s (grupo %s) é o do GNOME: rodaria os comandos do GNOME no Cinnamon", m.ID, GrupoDesktop)
		}
	}
}

// No Zorin, só os temas ficam de fora (ele mantém a identidade visual dele).
func TestModulosNoZorin(t *testing.T) {
	disp := mapaDe(modulosDe(t, sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin, UbuntuVersion: "24.04", Arch: "amd64", Desktop: sysinfo.GNOME}))
	for _, m := range ubuntuGNOME(t) {
		if _, ok := disp[m.ID]; ok != (m.ID != "temas_yaru") {
			t.Errorf("%s disponível no Zorin = %v", m.ID, ok)
		}
	}
}

// Todos os módulos do Ubuntu existem no CachyOS, no Arch e no Fedora (com GNOME): um
// módulo novo que faltasse na lista de um deles sumiria de lá sem aviso. O
// GF75 é a exceção: não tem pacote para o Arch.
func TestTodosNoArchENoFedora(t *testing.T) {
	for _, sys := range []sysinfo.Info{
		{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Arch: "amd64", Desktop: sysinfo.GNOME},
		{Familia: sysinfo.Arch, ID: sysinfo.IDArch, Arch: "amd64", Desktop: sysinfo.GNOME},
		{Familia: sysinfo.Fedora, ID: "fedora", Arch: "amd64", Desktop: sysinfo.GNOME},
	} {
		disp := mapaDe(modulosDe(t, sys))
		for _, m := range ubuntuGNOME(t) {
			_, ok := disp[m.ID]
			if want := m.ID != "gf75" || sys.Familia != sysinfo.Arch; ok != want {
				t.Errorf("%s: %s disponível = %v, esperado %v", sys.ID, m.ID, ok, want)
			}
		}
	}
}

// No KDE (CachyOS, Fedora KDE e Kubuntu), só as extensões do GNOME e o tema
// ficam de fora (os favoritos viram o painel do Plasma); os outros módulos do
// grupo do desktop são os do KDE.
func TestModulosNoKDE(t *testing.T) {
	gnome := mapaDe(ubuntuGNOME(t))
	for _, sys := range []sysinfo.Info{
		{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Arch: "amd64", Desktop: sysinfo.KDE},
		{Familia: sysinfo.Fedora, ID: "fedora", Arch: "amd64", Desktop: sysinfo.KDE},
		{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "24.04", Arch: "amd64", Desktop: sysinfo.KDE},
	} {
		disp := mapaDe(modulosDe(t, sys))
		fora := []string{"extensoes", "temas_yaru"}
		if sys.Familia == sysinfo.Arch {
			fora = append(fora, "gf75") // sem pacote para o Arch
		}
		for _, m := range ubuntuGNOME(t) {
			got, ok := disp[m.ID]
			if want := !slices.Contains(fora, m.ID); ok != want {
				t.Errorf("%s: %s disponível no KDE = %v, esperado %v", sys.Familia, m.ID, ok, want)
			}
			if ok && m.Grupo == GrupoDesktop && mesmoRun(got, gnome[m.ID]) {
				t.Errorf("%s: %s (grupo %s) é o do GNOME: rodaria os comandos do GNOME no Plasma", sys.Familia, m.ID, GrupoDesktop)
			}
		}
	}
}

// O GF75 só aparece onde os pacotes dele funcionam.
func TestGF75SoOndeFunciona(t *testing.T) {
	for _, c := range []struct {
		nome string
		sys  sysinfo.Info
		want bool
	}{
		{"Ubuntu 24.04", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "24.04", Arch: "amd64", Desktop: sysinfo.GNOME}, true},
		{"Ubuntu 22.04", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "22.04", Arch: "amd64", Desktop: sysinfo.GNOME}, false},
		{"Ubuntu 24.04 arm64", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "24.04", Arch: "arm64", Desktop: sysinfo.GNOME}, false},
		{"Mint 21", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, UbuntuVersion: "22.04", Arch: "amd64", Desktop: sysinfo.Cinnamon}, false},
		{"Zorin 17", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin, UbuntuVersion: "22.04", Arch: "amd64", Desktop: sysinfo.GNOME}, false},
		{"Fedora KDE", sysinfo.Info{Familia: sysinfo.Fedora, ID: "fedora", Arch: "amd64", Desktop: sysinfo.KDE}, true},
		{"Silverblue", sysinfo.Info{Familia: sysinfo.FedoraAtomico, ID: "fedora", Arch: "amd64", Desktop: sysinfo.GNOME}, false},
		{"CachyOS", sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Arch: "amd64", Desktop: sysinfo.KDE}, false},
	} {
		if _, ok := mapaDe(modulosDe(t, c.sys))["gf75"]; ok != c.want {
			t.Errorf("%s: gf75 disponível = %v, esperado %v", c.nome, ok, c.want)
		}
	}
}

// O Ptyxis só aparece no Mint com base 26.04, e antes do menu_apps, que fixa
// na barra o terminal instalado.
func TestPtyxisSoNoMint27(t *testing.T) {
	for _, c := range []struct {
		nome string
		sys  sysinfo.Info
		want bool
	}{
		{"Mint 21", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, UbuntuVersion: "22.04", Desktop: sysinfo.Cinnamon}, false},
		{"Mint 22", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, UbuntuVersion: "24.04", Desktop: sysinfo.Cinnamon}, false},
		{"Mint 27", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, UbuntuVersion: "26.04", Desktop: sysinfo.Cinnamon}, true},
		{"Ubuntu 26.04", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "26.04", Desktop: sysinfo.GNOME}, false},
	} {
		ms := modulosDe(t, c.sys)
		pos := func(id string) int { return slices.IndexFunc(ms, func(m Module) bool { return m.ID == id }) }
		i := pos("ptyxis")
		if (i >= 0) != c.want {
			t.Errorf("%s: ptyxis disponível = %v, esperado %v", c.nome, i >= 0, c.want)
		}
		if i >= 0 && i > pos("menu_apps") {
			t.Errorf("%s: o ptyxis precisa rodar antes do menu_apps", c.nome)
		}
	}
}

// Os módulos com cuidado (core.Cuidados) existem: um ID errado ali deixaria
// o módulo marcado no perfil essencial, sem o ⚠.
func TestCuidadosExistem(t *testing.T) {
	ids := map[string]bool{}
	for _, m := range Todos() {
		ids[m.ID] = true
	}
	for id := range core.Cuidados {
		if !ids[id] {
			t.Errorf("core.Cuidados tem %q, que não é ID de nenhum módulo", id)
		}
	}
}
