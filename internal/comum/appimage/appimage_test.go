package appimage

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// falso é um "AppImage" que só responde ao --appimage-extract, com a versão
// dada.
func falso(versao string) string {
	return `#!/bin/bash
[ "$1" = --appimage-extract ] || exit 1
mkdir squashfs-root && cd squashfs-root
printf 'icone' > .DirIcon
cat > app.desktop <<'FIM'
[Desktop Entry]
Name=ArtCraft Launcher
Exec=artcraft --abrir %U
TryExec=artcraft
Icon=artcraft
Actions=novo;
X-AppImage-Version=` + versao + `

[Desktop Action novo]
Name=Novo
Exec=artcraft --novo
FIM
`
}

func gravar(t *testing.T, arq, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(arq), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(arq, []byte(conteudo), 0o755); err != nil {
		t.Fatal(err)
	}
}

func ler(t *testing.T, arq string) string {
	t.Helper()
	b, err := os.ReadFile(arq)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// rodar instala o AppImage falso da versão dada na home.
func rodar(t *testing.T, home, versao string) string {
	t.Helper()
	baixado := filepath.Join(t.TempDir(), "baixado.AppImage")
	gravar(t, baixado, falso(versao))
	cmd := exec.Command("bash", "-c", fmt.Sprintf(script, shQuote(baixado), arquivo("ArtCraft Launcher"), "artcraft-launcher", "ArtCraft Launcher"))
	cmd.Env = append(os.Environ(), "HOME="+home)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return string(out)
}

// O app fica como o Gear Lever o integraria, na pasta configurada nele ou na
// padrão.
func TestInstalaNoPadraoDoGearLever(t *testing.T) {
	casos := map[string]struct{ conf, pasta string }{
		"sem configuração": {"", "AppImages"},
		"outra pasta":      {"[it/mijorus/gearlever]\nappimages-default-folder='HOME/Meus Apps'\n", "Meus Apps"},
		"com til":          {"[it/mijorus/gearlever]\nappimages-default-folder='~/Applications'\n", "Applications"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			home := t.TempDir()
			if c.conf != "" {
				gravar(t, filepath.Join(home, ".var/app/it.mijorus.gearlever/config/glib-2.0/settings/keyfile"), strings.ReplaceAll(c.conf, "HOME", home))
			}
			rodar(t, home, "1.0")

			app := filepath.Join(home, c.pasta, "artcraft_launcher.appimage")
			icone := filepath.Join(home, c.pasta, ".icons/artcraft_launcher")
			if ler(t, app) != falso("1.0") || ler(t, icone) != "icone" {
				t.Error("o AppImage ou o ícone não é o baixado")
			}
			exe := app
			if strings.Contains(app, " ") {
				exe = `"` + app + `"`
			}
			want := "[Desktop Entry]\nTryExec=" + app + "\nX-AppImage-Name=ArtCraft Launcher\nName=ArtCraft Launcher\n" +
				"Exec=env DESKTOPINTEGRATION=1 " + exe + " --abrir %U\nIcon=" + icone + "\nActions=novo;\nX-AppImage-Version=1.0\n\n" +
				"[Desktop Action novo]\nName=Novo\nExec=env DESKTOPINTEGRATION=1 " + exe + " --novo\n"
			if got := ler(t, filepath.Join(home, ".local/share/applications/artcraft_launcher.desktop")); got != want {
				t.Errorf("atalho:\n%s\nqueria:\n%s", got, want)
			}
		})
	}
}

// Na mesma versão, nada muda (nem o que o usuário ajustou no atalho pelo Gear
// Lever); numa nova, o arquivo é trocado no lugar.
func TestReinstalar(t *testing.T) {
	home := t.TempDir()
	rodar(t, home, "1.0")
	atalho := filepath.Join(home, ".local/share/applications/artcraft_launcher.desktop")
	gravar(t, atalho, ler(t, atalho)+"X-Ajuste=1\n")

	if out := rodar(t, home, "1.0"); !strings.Contains(out, "última versão") || !strings.Contains(ler(t, atalho), "X-Ajuste") {
		t.Errorf("a mesma versão foi reinstalada: %s", out)
	}
	rodar(t, home, "2.0")
	if !strings.Contains(ler(t, atalho), "X-AppImage-Version=2.0") {
		t.Error("a versão nova não trocou o atalho")
	}
	if apps, _ := filepath.Glob(filepath.Join(home, "AppImages/*.appimage")); len(apps) != 1 {
		t.Errorf("arquivos %q, queria só um", apps)
	}
}

// O que as versões anteriores do módulo instalavam sai; um atalho com o mesmo
// nome que não é do módulo fica.
func TestLimpaAInstalacaoAntiga(t *testing.T) {
	for _, doModulo := range []bool{true, false} {
		home := t.TempDir()
		exe := "/opt/outro"
		if doModulo {
			exe = home + "/Applications/artcraft-launcher.AppImage"
		}
		antigos := []string{"Applications/artcraft-launcher.AppImage", ".local/share/icons/artcraft-launcher.png", ".local/share/applications/artcraft-launcher.desktop"}
		for _, a := range antigos {
			gravar(t, filepath.Join(home, a), "[Desktop Entry]\nExec="+exe+"\n")
		}
		gravar(t, filepath.Join(home, "Applications/outro.appimage"), "x")
		rodar(t, home, "1.0")
		for _, a := range antigos {
			if _, err := os.Stat(filepath.Join(home, a)); (err == nil) == doModulo {
				t.Errorf("do módulo %v: %s existe = %v", doModulo, a, err == nil)
			}
		}
		ler(t, filepath.Join(home, "Applications/outro.appimage"))
	}
}
