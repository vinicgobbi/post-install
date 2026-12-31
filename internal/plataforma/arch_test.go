package plataforma

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/distro/arch"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

const secaoChaotic = "\n[chaotic-aur]\nInclude = /etc/pacman.d/chaotic-mirrorlist\n"

// rodarChaotic roda o módulo em dry-run e devolve os comandos e o
// pacman.conf gravado (vazio: não gravou).
func rodarChaotic(t *testing.T, conf string, pacotes, arquivos []string) ([]string, string) {
	t.Helper()
	var gravado string
	h := &hostFalso{arquivos: fstest.MapFS{"etc/pacman.conf": arq(conf)}, binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{},
		gravado: func(path, content string) {
			if path != "/etc/pacman.conf" {
				t.Errorf("gravou %s", path)
			}
			gravado = content
		}}
	for _, p := range pacotes {
		h.comandos["pacman -Q "+p] = p + " 1-1\n"
	}
	for _, a := range arquivos {
		h.arquivos[a] = arq("")
	}
	c, linhas := ctxDryRun(t, sysinfo.Arch, h)
	if err := arch.ChaoticAUR().Run(c); err != nil {
		t.Fatal(err)
	}
	var cmds []string
	for _, l := range *linhas {
		if cmd, ok := strings.CutPrefix(l, "[dry-run] "); ok {
			cmds = append(cmds, cmd)
		}
	}
	return cmds, gravado
}

// Na primeira execução, a chave entra no chaveiro antes dos pacotes, a seção
// vai para o fim do pacman.conf (o resto fica igual) e a sincronização é a
// atualização completa.
func TestChaoticPrimeiraExecucao(t *testing.T) {
	cmds, conf := rodarChaotic(t, pacmanConfArch, nil, nil)
	if conf != pacmanConfArch+secaoChaotic {
		t.Errorf("pacman.conf:\n%s", conf)
	}
	esperado := []string{
		"baixar https://keyserver.ubuntu.com/",
		"pacman-key --add /tmp/teste/chaotic-aur.asc",
		"pacman-key --lsign-key " + repo.FprChaoticAUR,
		"pacman -U --needed --noconfirm https://cdn-mirror.chaotic.cx/chaotic-aur/chaotic-keyring.pkg.tar.zst",
		"pacman -U --needed --noconfirm https://cdn-mirror.chaotic.cx/chaotic-aur/chaotic-mirrorlist.pkg.tar.zst",
		"escrever /etc/pacman.conf",
		"pacman -Syu --noconfirm",
	}
	if !slices.EqualFunc(cmds, esperado, strings.HasPrefix) {
		t.Errorf("comandos:\n%s", strings.Join(cmds, "\n"))
	}
}

// Já configurado, não faz nada; numa execução interrompida, só o que falta,
// sem duplicar a seção. Uma seção comentada não conta.
func TestChaoticReexecucao(t *testing.T) {
	const banco = "var/lib/pacman/sync/chaotic-aur.db"
	pkgs := []string{"chaotic-keyring", "chaotic-mirrorlist"}
	if cmds, conf := rodarChaotic(t, pacmanConfArch+secaoChaotic, pkgs, []string{banco}); len(cmds) != 0 || conf != "" {
		t.Errorf("já configurado: comandos %q, pacman.conf %q", cmds, conf)
	}
	if cmds, conf := rodarChaotic(t, pacmanConfArch+secaoChaotic, pkgs, nil); !slices.Equal(cmds, []string{"pacman -Syu --noconfirm"}) || conf != "" {
		t.Errorf("sem sincronizar: comandos %q, pacman.conf %q", cmds, conf)
	}
	comentada := "[core]\n#[chaotic-aur]"
	if _, conf := rodarChaotic(t, comentada, pkgs, []string{banco}); conf != comentada+"\n"+secaoChaotic {
		t.Errorf("seção comentada: %q", conf)
	}
}

// O Chaotic-AUR vem antes de quem instala dele, e nenhum módulo do Arch
// executa o paru, mexe no sudoers ou sincroniza só com o -Sy.
func TestArchChaoticEParu(t *testing.T) {
	ms := modulosDe(t, sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDArch, Arch: "amd64", Desktop: sysinfo.GNOME})
	pos := func(id string) int { return slices.IndexFunc(ms, func(m Module) bool { return m.ID == id }) }
	for _, id := range []string{"paru", "chrome", "vscode"} {
		i := pos(id)
		if i < 0 || !slices.Contains(ms[i].Deps, "chaotic_aur") || pos("chaotic_aur") > i {
			t.Errorf("%s precisa depender do chaotic_aur e vir depois dele", id)
		}
	}
	for _, l := range strings.Split(rodarCenario(t, archLimpo(t)), "\n") {
		cmd, ok := strings.CutPrefix(l, "[INFO] [dry-run] ")
		if !ok {
			continue
		}
		campos := strings.Fields(cmd)
		if campos[0] == "paru" || strings.Contains(cmd, "sudoers") || slices.Contains(campos, "-Sy") ||
			strings.HasPrefix(cmd, "su ") && strings.Contains(cmd, "paru") {
			t.Errorf("comando indevido: %s", cmd)
		}
	}
	// O CachyOS não ganha o Chaotic-AUR nem o módulo do paru.
	cachy := mapaDe(modulosDe(t, sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Arch: "amd64", Desktop: sysinfo.GNOME}))
	for _, id := range []string{"chaotic_aur", "paru"} {
		if _, ok := cachy[id]; ok {
			t.Errorf("%s não deveria existir no CachyOS", id)
		}
	}
}
