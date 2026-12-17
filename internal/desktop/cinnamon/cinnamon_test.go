package cinnamon

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/runner"
)

func TestBarraCinnamon(t *testing.T) {
	home := t.TempDir()
	spices := filepath.Join(home, ".config/cinnamon/spices", appletBarra)
	os.MkdirAll(filepath.Join(spices, "sub"), 0o755)
	for _, n := range []string{"5.json", "2.json", "leia.txt", "sub/9.json"} {
		os.WriteFile(filepath.Join(spices, n), []byte("{}"), 0o644)
	}
	got := configsBarra(&runner.Runner{}, home)
	want := []string{filepath.Join(spices, "2.json"), filepath.Join(spices, "5.json")}
	if !slices.Equal(got, want) {
		t.Errorf("configs: %v, esperado %v", got, want)
	}
	if got := configsBarra(&runner.Runner{}, t.TempDir()); len(got) != 0 {
		t.Errorf("sem barra configurada: %v", got)
	}

	local := filepath.Join(home, ".local/share/applications")
	flatpak := filepath.Join(home, "flatpak/exports/share/applications")
	os.MkdirAll(local, 0o755)
	os.MkdirAll(flatpak, 0o755)
	os.WriteFile(filepath.Join(flatpak, "app.desktop"), nil, 0o644)
	os.WriteFile(filepath.Join(flatpak, "sobrescrito.desktop"), nil, 0o644)
	os.WriteFile(filepath.Join(local, "sobrescrito.desktop"), nil, 0o644)
	dirs := []string{local, flatpak}
	for id, esperado := range map[string]string{
		"app.desktop":         "app.desktop:flatpak",
		"sobrescrito.desktop": "sobrescrito.desktop",
		"nemo.desktop":        "nemo.desktop",
	} {
		if got := idCinnamon(&runner.Runner{}, dirs, id); got != esperado {
			t.Errorf("idCinnamon(%s) = %s, esperado %s", id, got, esperado)
		}
	}
}

func TestIncluirApplets(t *testing.T) {
	painel := []string{
		"panel1:left:0:menu@cinnamon.org:0",
		"panel1:right:0:systray@cinnamon.org:3",
		"panel1:right:2:keyboard@cinnamon.org:7",
		"panel1:right:1:notifications@cinnamon.org:5",
		"panel2:right:0:keyboard@cinnamon.org:9",
	}
	got := incluirApplets(painel, []string{"betterlock", "kde@x"}, "keyboard@cinnamon.org")
	want := []string{
		"panel1:left:0:menu@cinnamon.org:0",
		"panel1:right:0:systray@cinnamon.org:3",
		"panel1:right:4:keyboard@cinnamon.org:7",
		"panel1:right:1:notifications@cinnamon.org:5",
		"panel2:right:0:keyboard@cinnamon.org:9",
		"panel1:right:2:betterlock:10",
		"panel1:right:3:kde@x:11",
	}
	if !slices.Equal(got, want) {
		t.Errorf("com âncora:\n got %v\nwant %v", got, want)
	}

	// Já presentes (em qualquer painel): nada muda.
	if got2 := incluirApplets(got, []string{"betterlock", "kde@x"}, "keyboard@cinnamon.org"); !slices.Equal(got2, got) {
		t.Errorf("idempotência: %v", got2)
	}

	// Sem a âncora: no começo da zona direita do panel1.
	got = incluirApplets([]string{"panel1:right:0:sound@cinnamon.org:2", "panel1:left:0:menu@cinnamon.org:0"}, []string{"betterlock"}, "keyboard@cinnamon.org")
	want = []string{"panel1:right:1:sound@cinnamon.org:2", "panel1:left:0:menu@cinnamon.org:0", "panel1:right:0:betterlock:3"}
	if !slices.Equal(got, want) {
		t.Errorf("sem âncora:\n got %v\nwant %v", got, want)
	}

	// Lista vazia e entradas estranhas não quebram.
	if got := incluirApplets([]string{"lixo"}, []string{"betterlock"}, "keyboard@cinnamon.org"); !slices.Equal(got, []string{"lixo", "panel1:right:0:betterlock:1"}) {
		t.Errorf("entrada estranha: %v", got)
	}
}

func TestScriptAppletsCinnamon(t *testing.T) {
	s := scriptApplets(repo.Pin{Repo: "https://exemplo.test/spices.git", Commit: "0123456789abcdef0123456789abcdef01234567"}, []string{"betterlock", "kdecapplet@joejoetv"})
	for _, trecho := range []string{
		"sparse-checkout set --no-cone '/betterlock/files/' '/kdecapplet@joejoetv/files/'",
		"fetch --quiet --depth 1 --filter=blob:none origin '0123456789abcdef0123456789abcdef01234567'",
		"cp -r \"$tmp\"/'kdecapplet@joejoetv/files/kdecapplet@joejoetv' \"$dest\"/",
	} {
		if !strings.Contains(s, trecho) {
			t.Errorf("script sem %q:\n%s", trecho, s)
		}
	}
}
