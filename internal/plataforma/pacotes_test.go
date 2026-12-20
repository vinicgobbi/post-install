package plataforma

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/pins"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// ctxDryRun monta, pela Sessão, um Ctx em dry-run numa máquina falsa da
// família dada e devolve também as linhas de log.
func ctxDryRun(t *testing.T, f sysinfo.Familia, h *hostFalso) (*Ctx, *[]string) {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	var linhas []string
	log.SetSink(func(e runlog.Entry) { linhas = append(linhas, e.Text) })
	if h == nil {
		h = &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{}}
	}
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{Familia: f},
		Distro:  distroDaFamilia(t, f),
		Log:     log,
		DryRun:  true,
		WorkDir: "/tmp/teste",
		Host:    h,
		Travas:  travasLivres{},
	})
	return s.Contexto(context.Background(), core.Escolhas{User: "ana"}, nil), &linhas
}

func TestPacotesPorFamilia(t *testing.T) {
	for f, want := range map[sysinfo.Familia]string{
		sysinfo.Ubuntu: "[dry-run] apt-get -o DPkg::Lock::Timeout=600 -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold install -y git curl",
		sysinfo.Fedora: "[dry-run] dnf install -y git curl",
		sysinfo.Arch:   "[dry-run] pacman -S --needed --noconfirm git curl",
	} {
		c, linhas := ctxDryRun(t, f, nil)
		if err := c.Pacotes.Instalar(c, nil, "git", "curl"); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(*linhas, []string{want}) {
			t.Errorf("%s: %q, esperado %q", f, *linhas, want)
		}
	}

	h := &hostFalso{comandos: map[string]string{"rpm -q nautilus-python": "nautilus-python-4.0\n", "dpkg -s python3-nautilus": "ok\n"}, semResposta: map[string]bool{}}
	fed, _ := ctxDryRun(t, sysinfo.Fedora, h)
	ubu, _ := ctxDryRun(t, sysinfo.Ubuntu, h)
	if !fed.Pacotes.Instalado(fed, "nautilus-python") || fed.Pacotes.Instalado(fed, "python3-nautilus") {
		t.Error("Fedora deveria consultar o rpm")
	}
	if !ubu.Pacotes.Instalado(ubu, "python3-nautilus") || ubu.Pacotes.Instalado(ubu, "nautilus-python") {
		t.Error("Ubuntu deveria consultar o dpkg")
	}
}

// O AUR não dá poder de root ao usuário: o PKGBUILD é clonado no commit
// fixado e compilado como ele, e só o pacman (dependências e o pacote
// gerado) roda como root. Nenhum sudoers é criado.
func TestInstalarAUR(t *testing.T) {
	c, linhas := ctxDryRun(t, sysinfo.Arch, nil)
	if err := repo.InstalarAUR(c, pins.AUR, "google-chrome", "visual-studio-code-bin"); err != nil {
		t.Fatal(err)
	}
	esperado := []string{
		"pacman -S --needed --noconfirm base-devel git",
		"install -d -m 0700 -o ana /tmp/teste/aur-google-chrome",
		"git clone --quiet 'https://aur.archlinux.org/google-chrome.git' '/tmp/teste/aur-google-chrome/src'; git -C '/tmp/teste/aur-google-chrome/src' -c advice.detachedHead=false checkout --quiet '" + pins.AUR["google-chrome"].Commit + "'",
		"dependências de /tmp/teste/aur-google-chrome/src/.SRCINFO",
		"makepkg --noconfirm --nocheck",
		"pacman -U --noconfirm",
		"git clone --quiet 'https://aur.archlinux.org/visual-studio-code-bin.git'",
		"pacman -U --noconfirm",
	}
	i := 0
	for _, l := range *linhas {
		if i < len(esperado) && strings.Contains(l, esperado[i]) {
			i++
		}
		if strings.Contains(l, "sudoers") || strings.Contains(l, "paru") || strings.Contains(l, "sudo ") {
			t.Errorf("o AUR não deveria mexer no sudoers nem usar o paru/sudo: %s", l)
		}
	}
	if i != len(esperado) {
		t.Errorf("faltou %q (na ordem) em:\n%s", esperado[i], strings.Join(*linhas, "\n"))
	}

	// Pacote sem commit fixado em pins.go: recusa em vez de pegar a branch.
	if err := repo.InstalarAUR(c, pins.AUR, "pacote-sem-pin"); err == nil {
		t.Error("instalou um pacote do AUR sem commit fixado")
	}
}

// Todo pacote do AUR que os módulos instalam tem commit fixado.
func TestPinsAUR(t *testing.T) {
	for _, pkg := range []string{"google-chrome", "visual-studio-code-bin", "msodbcsql", "mssql-tools", "php-sqlsrv"} {
		pin, ok := pins.AUR[pkg]
		if !ok || len(pin.Commit) != 40 || pin.Repo != "https://aur.archlinux.org/"+pkg+".git" {
			t.Errorf("%s: pin %+v", pkg, pin)
		}
	}
}

// Um sudoers do AUR que sobrou de uma execução interrompida é removido no
// início da execução seguinte, em qualquer distribuição.
func TestLimparSobras(t *testing.T) {
	h := &hostFalso{arquivos: fstest.MapFS{"etc/sudoers.d/90-post-install-aur": arq("ana ALL=(root) NOPASSWD: /usr/bin/pacman\n")},
		binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{}}
	c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
	if err := sistema.LimparSobras(c); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(*linhas, func(l string) bool { return strings.Contains(l, "rm -rf "+sistema.SudoersAUR) }) {
		t.Errorf("o sudoers que sobrou não foi removido:\n%s", strings.Join(*linhas, "\n"))
	}

	// Sem nada para remover, não faz nada.
	c, linhas = ctxDryRun(t, sysinfo.Arch, nil)
	if err := sistema.LimparSobras(c); err != nil || len(*linhas) != 0 {
		t.Errorf("sem sobras: err %v, log %v", err, *linhas)
	}
}

func TestRepositorioRPM(t *testing.T) {
	c, linhas := ctxDryRun(t, sysinfo.Fedora, nil)
	chave, err := repo.InstalarChaveRPM(c, "https://exemplo.test/chave.asc", "exemplo.asc", "FINGERPRINT")
	if err != nil {
		t.Fatal(err)
	}
	if chave != "/etc/pki/rpm-gpg/exemplo.asc" {
		t.Errorf("chave em %s", chave)
	}
	if err := repo.RepoRPM(c, "exemplo", "Exemplo", "https://exemplo.test/rpm", chave); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"[dry-run] baixar https://exemplo.test/chave.asc -> /tmp/teste/exemplo.asc",
		"[dry-run] install -D -m 0644 /tmp/teste/exemplo.asc /etc/pki/rpm-gpg/exemplo.asc",
		"[dry-run] escrever /etc/yum.repos.d/exemplo.repo (120 bytes)",
	}
	if !slices.Equal(*linhas, want) {
		t.Errorf("passos:\n%s\nesperado:\n%s", strings.Join(*linhas, "\n"), strings.Join(want, "\n"))
	}
}

// Sem LibreOffice instalado, o Fedora não roda o "dnf remove" (que, com um
// padrão sem nada instalado, não tem sucesso garantido).
func TestRemoverLibreofficeFedoraSemNada(t *testing.T) {
	c, linhas := ctxDryRun(t, sysinfo.Fedora, nil)
	if err := fedora.RemoverLibreoffice().Run(c); err != nil {
		t.Fatal(err)
	}
	for _, l := range *linhas {
		if strings.Contains(l, "dnf remove") {
			t.Errorf("não deveria remover nada: %q", *linhas)
		}
	}
}

// distroDaFamilia é a distribuição suportada da família (no Ubuntu, o próprio
// Ubuntu).
func distroDaFamilia(t *testing.T, f sysinfo.Familia) core.Distro {
	t.Helper()
	id := map[sysinfo.Familia]string{sysinfo.Ubuntu: "ubuntu", sysinfo.Fedora: "fedora", sysinfo.FedoraAtomico: "fedora", sysinfo.Arch: sysinfo.IDCachyOS}[f]
	d, err := Para(&sysinfo.Info{Familia: f, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// O gpg confere a chave: numa instalação sem ele, InstalarChaveAPT o instala
// antes; com ele, não mexe nos pacotes.
func TestInstalarChaveAPTSemGPG(t *testing.T) {
	for _, temGPG := range []bool{false, true} {
		h := &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{"gpg": temGPG}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{}}
		c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
		if err := repo.InstalarChaveAPT(c, "https://exemplo.test/chave.asc", "/etc/apt/keyrings/exemplo.asc", "ABCD"); err != nil {
			t.Fatal(err)
		}
		log := strings.Join(*linhas, "\n")
		if instalou := strings.Contains(log, "install -y gpg"); instalou == temGPG {
			t.Errorf("com o gpg = %v, instalou o gpg = %v:\n%s", temGPG, instalou, log)
		}
		if !strings.HasSuffix(log, "install -D -m 0644 /tmp/teste/exemplo.asc /etc/apt/keyrings/exemplo.asc") {
			t.Errorf("a chave não foi instalada por último:\n%s", log)
		}
	}
}

// Numa reexecução no Ubuntu 22.04/24.04, o repositório do mise já está no
// extrepo: o módulo não roda o "extrepo enable" de novo (que mudaria o
// arquivo), a menos que ele esteja desabilitado.
func TestMiseExtrepoReexecucao(t *testing.T) {
	const arquivo = "etc/apt/sources.list.d/extrepo_mise.sources"
	for _, cc := range []struct {
		nome     string
		conteudo string // vazio: o arquivo não existe
		habilita bool
	}{
		{"primeira execução", "", true},
		{"já habilitado", "Types: deb\nUris: https://mise.jdx.dev/deb\n", false},
		{"desabilitado", "Types: deb\nUris: https://mise.jdx.dev/deb\nEnabled: no\n", true},
	} {
		h := &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{}}
		if cc.conteudo != "" {
			h.arquivos[arquivo] = arq(cc.conteudo)
		}
		c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
		c.Sys = &sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "24.04", VersionID: "24.04", Arch: "amd64"}
		if err := ubuntu.Mise().Run(c); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(strings.Join(*linhas, "\n"), "extrepo enable mise"); got != cc.habilita {
			t.Errorf("%s: extrepo enable = %v, esperado %v", cc.nome, got, cc.habilita)
		}
	}
}

// TestMisePPAReexecucao: o add-apt-repository reescreve o arquivo da PPA a
// cada chamada, então numa reexecução ele não roda de novo.
func TestMisePPAReexecucao(t *testing.T) {
	const fonte = "Types: deb\nURIs: https://ppa.launchpadcontent.net/jdxcode/mise/ubuntu/\nSuites: resolute\n"
	for _, cc := range []struct {
		nome     string
		arquivos map[string]string
		adiciona bool
	}{
		{"primeira execução", nil, true},
		{"já configurada", map[string]string{"etc/apt/sources.list.d/jdxcode-ubuntu-mise-resolute.sources": fonte}, false},
		{"no formato .list", map[string]string{"etc/apt/sources.list.d/jdxcode-mise-resolute.list": "deb https://ppa.launchpadcontent.net/jdxcode/mise/ubuntu resolute main\n"}, false},
		{"desabilitada", map[string]string{"etc/apt/sources.list.d/jdxcode-ubuntu-mise-resolute.sources": fonte + "Enabled: no\n"}, true},
		{"outra PPA", map[string]string{"etc/apt/sources.list.d/outra.sources": "URIs: https://ppa.launchpadcontent.net/jdxcode/outra/ubuntu/\n"}, true},
	} {
		h := &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{}}
		for nome, conteudo := range cc.arquivos {
			h.arquivos[nome] = arq(conteudo)
		}
		c, linhas := ctxDryRun(t, sysinfo.Ubuntu, h)
		c.Sys = &sysinfo.Info{Familia: sysinfo.Ubuntu, ID: "ubuntu", UbuntuVersion: "26.04", VersionID: "26.04", Codename: "resolute", Arch: "amd64"}
		if err := ubuntu.Mise().Run(c); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(strings.Join(*linhas, "\n"), "add-apt-repository -y ppa:jdxcode/mise"); got != cc.adiciona {
			t.Errorf("%s: add-apt-repository = %v, esperado %v", cc.nome, got, cc.adiciona)
		}
	}
}
