package plataforma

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
// configuração do dnf), a remoção do LibreOffice (que não vem na imagem), o
// GF75 (que não tem Flatpak) e o Docker (no lugar dele, há o podman).
// Os de desenvolvimento (menos o Podman, que já vem no host) e as
// ferramentas rodam na box e dependem do box_dev; os com camadas dependem do
// camadas.
func TestModulosNoSilverblue(t *testing.T) {
	disp := mapaDe(modulosDe(t, *infoSilverblue))
	for _, m := range ubuntuGNOME(t) {
		got, ok := disp[m.ID]
		if want := !slices.Contains([]string{"mirrors", "remover_libreoffice", "gf75", "docker"}, m.ID); ok != want {
			t.Errorf("%s disponível no Silverblue = %v, esperado %v", m.ID, ok, want)
			continue
		}
		if !ok {
			continue
		}
		box := m.Grupo == GrupoDesenvolvimento || m.ID == "ferramentas"
		if box != slices.Contains(got.Deps, "box_dev") {
			t.Errorf("%s: roda na box = %v, mas as dependências são %v", m.ID, box, got.Deps)
		}
		if len(got.Camadas) > 0 && !slices.Contains(got.Deps, "camadas") {
			t.Errorf("%s precisa de camadas, mas não depende do módulo camadas: %v", m.ID, got.Deps)
		}
	}
	for _, id := range []string{"camadas", "box_dev", "podman"} {
		if _, ok := disp[id]; !ok {
			t.Errorf("falta o %s no Silverblue", id)
		}
	}
	// As outras distribuições não têm os módulos do Silverblue.
	for _, l := range listas() {
		if l.nome == "Fedora Silverblue (GNOME)" {
			continue
		}
		for _, m := range l.modulos {
			if m.ID == "camadas" || m.ID == "box_dev" {
				t.Errorf("%s não deveria existir em %s", m.ID, l.nome)
			}
		}
	}
}

// Um módulo da box recebe o Ctx dela (família Fedora, runner na box), e o
// do host não muda.
func TestModuloNaBox(t *testing.T) {
	c, linhas := ctxDryRun(t, sysinfo.FedoraAtomico, nil)
	golang := mapaDe(modulosDe(t, *infoSilverblue))["go"]
	if err := golang.Run(c); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(*linhas, "[dry-run] [box "+silverblue.NomeBox+"] dnf install -y golang") {
		t.Errorf("o go não rodou na box: %q", *linhas)
	}
	if c.Runner.Box != "" || c.Sys.Familia != sysinfo.FedoraAtomico {
		t.Error("o Ctx do host não deveria mudar")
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
	if err := c.Pacotes.Instalar(c, nil, "git"); err != nil {
		t.Errorf("git já está no host: %v", err)
	}
	err := c.Pacotes.Instalar(c, nil, "git", "zsh")
	if err == nil || !strings.Contains(err.Error(), "zsh") || strings.Contains(err.Error(), "git,") {
		t.Errorf("deveria apontar só o zsh como faltando: %v", err)
	}
	if err := c.Pacotes.Instalar(c, nil, "/tmp/x.rpm"); err == nil {
		t.Error("um .rpm solto não deveria passar no host do Silverblue")
	}
	if len(*linhas) != 0 {
		t.Errorf("não deveria rodar nada: %q", *linhas)
	}
	// Na box, o install é o dnf de sempre.
	c.DryRun = true
	box := silverblue.NaBox(c)
	if err := box.Pacotes.Instalar(box, nil, "git"); err != nil {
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

// O "code" de /usr/local/bin (no secure_path do sudo) é um script do root.
// O link para o ~/.local/bin do usuário, que versões anteriores criavam, é
// apagado antes da gravação: o WriteFile seguiria o link e gravaria, como
// root, no arquivo do usuário.
func TestExportarVSCode(t *testing.T) {
	for _, link := range []bool{false, true} {
		h := &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{}, http: map[string]string{}, semResposta: map[string]bool{},
			comandos: map[string]string{"getent passwd ana": "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n"}}
		if link {
			h.comandos["test -L /usr/local/bin/code"] = ""
		}
		c, linhas := ctxDryRun(t, sysinfo.FedoraAtomico, h)
		if err := silverblue.ExportarVSCode(c); err != nil {
			t.Fatal(err)
		}
		log := strings.Join(*linhas, "\n")
		apagou := strings.Index(log, "rm -f /usr/local/bin/code")
		gravou := strings.Index(log, "escrever /usr/local/bin/code")
		if (apagou >= 0) != link || gravou < 0 || apagou > gravou || strings.Contains(log, "ln -s") {
			t.Errorf("com o link antigo = %v:\n%s", link, log)
		}
	}
}
