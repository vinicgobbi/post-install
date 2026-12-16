package modules

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

var infoSilverblue = &sysinfo.Info{Familia: sysinfo.FedoraAtomico, ID: "fedora", VersionID: "45", Desktop: sysinfo.GNOME}

// No Silverblue só ficam de fora os mirrors (o rpm-ostree não lê a
// configuração do dnf) e a remoção do LibreOffice (que não vem na imagem). Os
// módulos com Box dependem do box_dev, e os com Camadas, do camadas.
func TestModulosNoSilverblue(t *testing.T) {
	disp := map[string]Module{}
	for _, m := range Disponiveis(infoSilverblue) {
		disp[m.ID] = m
	}
	fora := []string{"mirrors", "remover_libreoffice"}
	for _, m := range All() {
		got, ok := disp[m.ID]
		if want := !slices.Contains(fora, m.ID); ok != want {
			t.Errorf("%s disponível no Silverblue = %v, esperado %v", m.ID, ok, want)
			continue
		}
		if !ok {
			continue
		}
		if m.Silverblue.Box && !slices.Contains(got.Deps, "box_dev") {
			t.Errorf("%s roda na box, mas não depende do box_dev: %v", m.ID, got.Deps)
		}
		if len(got.Camadas) > 0 && !slices.Contains(got.Deps, "camadas") {
			t.Errorf("%s precisa de camadas, mas não depende do módulo camadas: %v", m.ID, got.Deps)
		}
	}
	// Os módulos de desenvolvimento (menos o Podman, que já vem no host) e as
	// ferramentas de terminal rodam na box.
	for _, m := range All() {
		if (m.Grupo == GrupoDesenvolvimento && m.ID != "podman") || m.ID == "ferramentas" {
			if !m.Silverblue.Box {
				t.Errorf("%s deveria rodar na box", m.ID)
			}
		}
	}
	// Os outros sistemas não têm os módulos do Silverblue.
	for _, sys := range []*sysinfo.Info{{Familia: sysinfo.Ubuntu}, {Familia: sysinfo.Fedora}, {Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.KDE}} {
		for _, m := range Disponiveis(sys) {
			if m.ID == "camadas" || m.ID == "box_dev" {
				t.Errorf("%s não deveria existir em %s", m.ID, sys.Familia)
			}
		}
	}
}

// As variantes do Silverblue ficam por cima das do Fedora; com Box, o Run
// recebe o Ctx da box (família Fedora, runner na box).
func TestParaSilverblue(t *testing.T) {
	var visto *Ctx
	m := Module{ID: "x", Title: "X", Deps: []string{"mise"},
		Fedora:     &Variante{Desc: "no Fedora", Run: func(c *Ctx) error { visto = c; return nil }},
		Silverblue: &Variante{Box: true, Camadas: []string{"pkg"}},
	}
	s, ok := paraSistema(m, infoSilverblue)
	if !ok || s.Desc != "no Fedora" || !slices.Equal(s.Deps, []string{"mise", "camadas", "box_dev"}) || !slices.Equal(s.Camadas, []string{"pkg"}) {
		t.Fatalf("módulo inesperado: %+v", s)
	}
	if !slices.Equal(m.Deps, []string{"mise"}) {
		t.Errorf("as dependências do módulo original mudaram: %v", m.Deps)
	}
	c, _ := ctxDryRun(t, sysinfo.FedoraAtomico, nil)
	if err := s.Run(c); err != nil {
		t.Fatal(err)
	}
	if visto == nil || visto.Runner.Box != silverblue.NomeBox || visto.Sys.Familia != sysinfo.Fedora || visto.NoHost() != c {
		t.Errorf("o Run não recebeu o Ctx da box: %+v", visto)
	}
	if c.Runner.Box != "" || c.Sys.Familia != sysinfo.FedoraAtomico {
		t.Error("o Ctx do host não deveria mudar")
	}

	m.Silverblue = nil
	if _, ok := paraSistema(m, infoSilverblue); ok {
		t.Error("sem variante do Silverblue, o módulo não deveria estar disponível")
	}
}

// O camadas junta os pacotes dos módulos marcados, sem repetir e sem os que
// já estão no host, numa transação só, depois de preparar os repositórios.
func TestAplicarCamadas(t *testing.T) {
	h := &hostFalso{comandos: map[string]string{"rpm -q git": "git-2.50\n"}, semResposta: map[string]bool{}}
	c, linhas := ctxDryRun(t, sysinfo.FedoraAtomico, h)
	preparado := false
	c.Selecionados = []Module{
		{ID: "a", Camadas: []string{"zsh", "git"}},
		{ID: "b"},
		{ID: "c", Camadas: []string{"zsh", "tailscale"}, PrepararCamadas: func(*Ctx) error { preparado = true; return nil }},
	}
	if err := silverblue.Camadas().Run(c); err != nil {
		t.Fatal(err)
	}
	if !preparado {
		t.Error("PrepararCamadas não rodou")
	}
	if !slices.Contains(*linhas, "[dry-run] rpm-ostree install --idempotent --apply-live zsh tailscale") {
		t.Errorf("transação inesperada: %q", *linhas)
	}

	*linhas = nil
	c.Selecionados = []Module{{ID: "a", Camadas: []string{"git"}}}
	if err := silverblue.Camadas().Run(c); err != nil {
		t.Fatal(err)
	}
	for _, l := range *linhas {
		if strings.Contains(l, "rpm-ostree") {
			t.Errorf("sem pacotes faltando, não deveria chamar o rpm-ostree: %q", l)
		}
	}
}

// Fora do dry-run, o install do host do Silverblue só confere os pacotes:
// os que faltam são erro (deveriam ter vindo das camadas).
func TestInstallNoSilverblue(t *testing.T) {
	h := &hostFalso{comandos: map[string]string{"rpm -q git": "git-2.50\n"}, semResposta: map[string]bool{}}
	c, linhas := ctxDryRun(t, sysinfo.FedoraAtomico, h)
	c.DryRun = false
	if err := install(c, "git"); err != nil {
		t.Errorf("git já está no host: %v", err)
	}
	err := install(c, "git", "zsh")
	if err == nil || !strings.Contains(err.Error(), "zsh") || strings.Contains(err.Error(), "git,") {
		t.Errorf("deveria apontar só o zsh como faltando: %v", err)
	}
	if err := install(c, "/tmp/x.rpm"); err == nil {
		t.Error("um .rpm solto não deveria passar no host do Silverblue")
	}
	if len(*linhas) != 0 {
		t.Errorf("não deveria rodar nada: %q", *linhas)
	}
	// Na box, o install é o dnf de sempre.
	c.DryRun = true
	box := silverblue.NaBox(c)
	if err := install(box, "git"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*linhas, []string{"[dry-run] [box dev] dnf install -y git"}) {
		t.Errorf("install na box: %q", *linhas)
	}
}

// Os grupos do sistema do Silverblue ficam em /usr/lib/group: o usermod só
// funciona depois de copiar a linha para o /etc/group.
func TestCopiarGrupoDoSistema(t *testing.T) {
	h := &hostFalso{
		arquivos: fstest.MapFS{
			"etc/group":     arq("root:x:0:\nwheel:x:10:ana\n"),
			"usr/lib/group": arq("root:x:0:\nlibvirt:x:968:\n"),
		},
		comandos:    map[string]string{"getent group libvirt": "libvirt:x:968:\n", "getent group wheel": "wheel:x:10:ana\n"},
		semResposta: map[string]bool{},
	}
	c, linhas := ctxDryRun(t, sysinfo.FedoraAtomico, h)
	for _, g := range []string{"libvirt", "wheel", "inexistente"} {
		if err := usuario.AdicionarAoGrupo(c, g); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"Copiando o grupo libvirt de /usr/lib/group para /etc/group.",
		`[dry-run] acrescentar a /etc/group: "libvirt:x:968:\n"`,
		"[dry-run] usermod -aG libvirt ana",
		"[dry-run] usermod -aG wheel ana",
	}
	if !slices.Equal(*linhas, want) {
		t.Errorf("log =\n%s\nesperado\n%s", strings.Join(*linhas, "\n"), strings.Join(want, "\n"))
	}
}
