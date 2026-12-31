package plataforma

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// rodarDocker roda o módulo docker em dry-run numa máquina em que as consultas
// comandos respondem e devolve as linhas do log.
func rodarDocker(t *testing.T, f sysinfo.Familia, m Module, comandos map[string]string, arquivos fstest.MapFS) []string {
	t.Helper()
	h := &hostFalso{arquivos: arquivos, binarios: map[string]bool{"gpg": true}, comandos: comandos, http: map[string]string{}, semResposta: map[string]bool{}}
	c, linhas := ctxDryRun(t, f, h)
	c.Sys.Codename, c.Sys.Arch = "noble", "amd64"
	if err := m.Run(c); err != nil {
		t.Fatal(err)
	}
	return *linhas
}

// Só os conflitantes instalados são removidos, depois do repositório e antes
// da instalação. O Podman nunca entra na lista.
func TestDockerRemoveSoOsConflitantesInstalados(t *testing.T) {
	const dpkg = "dpkg-query -W -f ${db:Status-Status} "
	for _, cc := range []struct {
		f        sysinfo.Familia
		m        Module
		comandos map[string]string
		want     string
		manter   string // "" = o podman não ficaria órfão
	}{
		// O docker-doc foi removido, mas deixou a configuração.
		{sysinfo.Ubuntu, ubuntu.Docker(), map[string]string{dpkg + "docker.io": "installed", dpkg + "podman-docker": "installed", dpkg + "docker-doc": "config-files", dpkg + "podman": "installed"},
			"remove -y docker.io podman-docker", "[dry-run] apt-mark manual podman"},
		{sysinfo.Fedora, fedora.Docker(), map[string]string{"rpm -q moby-engine": "x", "rpm -q docker-cli": "x", "rpm -q podman": "x"},
			"dnf remove -y moby-engine docker-cli", ""},
		{sysinfo.Arch, cachyos.Docker(), map[string]string{"pacman -Q podman-docker": "x", "pacman -Q podman": "x"},
			"pacman -R --noconfirm podman-docker", "[dry-run] pacman -D --asexplicit podman"},
	} {
		linhas := rodarDocker(t, cc.f, cc.m, cc.comandos, fstest.MapFS{})
		rem := slices.IndexFunc(linhas, func(l string) bool { return strings.HasSuffix(l, cc.want) })
		inst := slices.IndexFunc(linhas, func(l string) bool {
			return strings.HasPrefix(l, "[dry-run]") && strings.Contains(l, " docker-ce docker-ce-cli") || strings.HasSuffix(l, "docker docker-buildx docker-compose")
		})
		if rem < 0 || inst < rem {
			t.Errorf("%s: remoção na linha %d e instalação na %d: %q", cc.f, rem, inst, linhas)
		}

		// O podman que ficaria órfão é marcado antes da remoção.
		if i := slices.Index(linhas, cc.manter); cc.manter != "" && (i < 0 || i > rem) {
			t.Errorf("%s: %q na linha %d, com a remoção na %d: %q", cc.f, cc.manter, i, rem, linhas)
		}

		for _, l := range rodarDocker(t, cc.f, cc.m, map[string]string{}, fstest.MapFS{}) {
			if strings.Contains(l, " remove ") || strings.Contains(l, "pacman -R") {
				t.Errorf("%s: sem conflitantes, não deveria remover nada: %q", cc.f, l)
			}
		}
	}
}

// Com o docker.list da documentação antiga ativo, o docker.sources não é
// gravado: os dois juntos, com chaves diferentes, quebram o apt-get update.
func TestDockerMantemODockerList(t *testing.T) {
	linha := "deb [arch=amd64 signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu noble stable\n"
	for _, cc := range []struct {
		conteudo string
		grava    bool
	}{{linha, false}, {"# " + linha, true}} {
		linhas := rodarDocker(t, sysinfo.Ubuntu, ubuntu.Docker(), map[string]string{}, fstest.MapFS{"etc/apt/sources.list.d/docker.list": arq(cc.conteudo)})
		grava := slices.ContainsFunc(linhas, func(l string) bool { return strings.Contains(l, "escrever /etc/apt/sources.list.d/docker.sources") })
		if grava != cc.grava {
			t.Errorf("docker.list %q: grava o docker.sources = %v, queria %v", cc.conteudo, grava, cc.grava)
		}
	}
}

// O podman só existe no Silverblue, e o docker, nas outras.
func TestDockerOuPodman(t *testing.T) {
	for _, l := range listas() {
		ids := mapaDe(l.modulos)
		_, docker := ids["docker"]
		_, podman := ids["podman"]
		if silverblue := strings.Contains(l.nome, "Silverblue"); docker == silverblue || podman != silverblue {
			t.Errorf("%s: docker = %v, podman = %v", l.nome, docker, podman)
		}
	}
}
