package menu

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vinicgobbi/post-install/internal/runner"
)

func TestLerDesktop(t *testing.T) {
	dir := t.TempDir()
	escrever := func(nome, conteudo string) string {
		p := filepath.Join(dir, nome)
		if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	gnome := []string{"ubuntu", "GNOME"}
	tests := []struct {
		nome, conteudo string
		visivel        bool
		cats           []string
	}{
		{"ok.desktop", "[Desktop Entry]\nType=Application\nCategories=Game;Network;\n[Desktop Action x]\nCategories=Office;\n", true, []string{"Game", "Network"}},
		{"nodisplay.desktop", "[Desktop Entry]\nType=Application\nNoDisplay=true\n", false, nil},
		{"kde.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=KDE;\n", false, nil},
		{"notgnome.desktop", "[Desktop Entry]\nType=Application\nNotShowIn=GNOME;\n", false, nil},
		{"ubuntu.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=ubuntu;\nCategories=System;\n", true, []string{"System"}},
		{"tryexec.desktop", "[Desktop Entry]\nType=Application\nTryExec=/nao/existe\n", false, nil},
		{"link.desktop", "[Desktop Entry]\nType=Link\n", false, nil},
	}
	for _, tt := range tests {
		cats, vis := lerDesktop(&runner.Runner{}, escrever(tt.nome, tt.conteudo), gnome)
		if vis != tt.visivel || !slices.Equal(cats, tt.cats) {
			t.Errorf("%s: visível %v cats %v, esperado %v %v", tt.nome, vis, cats, tt.visivel, tt.cats)
		}
	}

	// O menu do Cinnamon mostra os apps só do GNOME e ignora o NotShowIn=GNOME.
	cinnamon := []string{"X-Cinnamon"}
	for _, tt := range []struct {
		nome, conteudo string
		visivel        bool
	}{
		{"cin-terminal.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=GNOME;Unity;\n", true},
		{"cin-notgnome.desktop", "[Desktop Entry]\nType=Application\nNotShowIn=GNOME;\n", true},
		{"cin-kde.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=KDE;\n", false},
		{"cin-notcinnamon.desktop", "[Desktop Entry]\nType=Application\nNotShowIn=X-Cinnamon;\n", false},
	} {
		if _, vis := lerDesktop(&runner.Runner{}, escrever(tt.nome, tt.conteudo), cinnamon); vis != tt.visivel {
			t.Errorf("Cinnamon, %s: visível %v, esperado %v", tt.nome, vis, tt.visivel)
		}
	}

	// ID de subpasta e prioridade: o primeiro diretório vence, mesmo oculto.
	alta, baixa := filepath.Join(dir, "alta"), filepath.Join(dir, "baixa")
	os.MkdirAll(filepath.Join(baixa, "kde"), 0o755)
	os.MkdirAll(alta, 0o755)
	os.WriteFile(filepath.Join(alta, "x.desktop"), []byte("[Desktop Entry]\nType=Application\nHidden=true\n"), 0o644)
	os.WriteFile(filepath.Join(baixa, "x.desktop"), []byte("[Desktop Entry]\nType=Application\n"), 0o644)
	os.WriteFile(filepath.Join(baixa, "kde", "y.desktop"), []byte("[Desktop Entry]\nType=Application\n"), 0o644)
	apps := Instalados(&runner.Runner{}, []string{alta, baixa}, gnome)
	if _, ok := apps["x.desktop"]; ok {
		t.Error("x.desktop oculto no diretório de maior prioridade não deveria aparecer")
	}
	if _, ok := apps["kde-y.desktop"]; !ok {
		t.Errorf("ID de subpasta não montado: %v", apps)
	}
}

func TestEscolherFavoritos(t *testing.T) {
	favs, err := LerFavoritos(&runner.Runner{}, "../../../Config/comum/favoritos.txt")
	if err != nil {
		t.Fatal(err)
	}
	// GNOME Terminal no lugar do Ptyxis, sem loja nem Spotify.
	apps := map[string][]string{
		"org.gnome.Settings.desktop": nil, "org.gnome.Nautilus.desktop": nil,
		"org.gnome.Terminal.desktop": nil, "google-chrome.desktop": nil,
	}
	got := EscolherFavoritos(favs, apps)
	want := []string{"org.gnome.Settings.desktop", "org.gnome.Nautilus.desktop", "org.gnome.Terminal.desktop", "google-chrome.desktop"}
	if !slices.Equal(got, want) {
		t.Errorf("escolherFavoritos = %v, esperado %v", got, want)
	}
}
