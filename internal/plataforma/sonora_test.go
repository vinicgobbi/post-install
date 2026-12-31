package plataforma

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/menu"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

const idSonora = "io.github.nolight132.sonora"

// O Sonora é instalado como o usuário, na instalação dele, sem interação; já
// instalado, nada roda.
func TestInstalarRefs(t *testing.T) {
	for _, instalado := range []bool{false, true} {
		h := &hostFalso{arquivos: fstest.MapFS{}, binarios: map[string]bool{}, comandos: map[string]string{}, http: map[string]string{}, semResposta: map[string]bool{}}
		if instalado {
			h.comandos["[ana] flatpak info "+idSonora] = "Sonora\n"
		}
		c, linhas := ctxDryRun(t, sysinfo.Arch, h)
		if err := flatpak.InstalarRefs(c, config.FlatpaksRef...); err != nil {
			t.Fatal(err)
		}
		var cmds []string
		for _, l := range *linhas {
			if cmd, ok := strings.CutPrefix(l, "[dry-run] "); ok {
				cmds = append(cmds, cmd)
			}
		}
		if instalado {
			if len(cmds) != 0 {
				t.Errorf("já instalado, mas rodou: %q", cmds)
			}
			continue
		}
		if len(cmds) != 1 || !strings.HasPrefix(cmds[0], "su -s /bin/bash - ana -c ") ||
			!strings.Contains(cmds[0], "flatpak install --user -y --noninteractive https://sonorahq.github.io/sonora/sonora.flatpakref") {
			t.Errorf("comandos: %q", cmds)
		}
	}
}

// O módulo flatpaks de toda distribuição instala o Sonora e não instala mais
// o Spotify.
func TestSonoraEmTodas(t *testing.T) {
	for _, c := range cenarios(t) {
		log := rodarCenario(t, c)
		if !strings.Contains(log, "sonora.flatpakref") {
			t.Errorf("%s: não instala o Sonora", c.nome)
		}
		if strings.Contains(strings.ToLower(log), "spotify") {
			t.Errorf("%s: ainda cita o Spotify", c.nome)
		}
	}
}

// Instalado só para o usuário, o Sonora entra nos favoritos (GNOME e barra
// do Cinnamon), e o painel do KDE aponta para o mesmo .desktop.
func TestSonoraNosFavoritos(t *testing.T) {
	h := &hostFalso{arquivos: fstest.MapFS{
		"home/ana/.local/share/flatpak/exports/share/applications/" + idSonora + ".desktop": arq("[Desktop Entry]\nType=Application\nCategories=AudioVideo;Audio;Player;\n"),
	}, semResposta: map[string]bool{}}
	favs, err := menu.LerFavoritos(&runner.Runner{}, "../../Config/comum/favoritos.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, desktop := range []string{"GNOME", "X-Cinnamon"} {
		apps := menu.Instalados(&runner.Runner{Host: h}, menu.Dirs(homeAna), []string{desktop})
		if got := menu.EscolherFavoritos(favs, apps); !slices.Equal(got, []string{idSonora + ".desktop"}) {
			t.Errorf("%s: favoritos = %v", desktop, got)
		}
	}
	painel, err := (&runner.Runner{}).ReadFile("../../Config/kde/painel.appletsrc")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(painel), "\n") {
		if strings.HasPrefix(l, "launchers=") && !strings.Contains(l, "applications:"+idSonora+".desktop") {
			t.Errorf("painel do KDE sem o Sonora: %s", l)
		}
	}
}
