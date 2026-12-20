package openlogi

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ambienteFalso monta uma home vazia e uma pasta de binários com um
// systemctl e um flatpak falsos, que registram as chamadas em chamadas.log.
// agenteAtivo e appAberto dizem o que eles respondem.
func ambienteFalso(t *testing.T, agenteAtivo, appAberto bool) (home, bin string) {
	t.Helper()
	home, bin = t.TempDir(), t.TempDir()
	ativo, aberto := "1", ""
	if agenteAtivo {
		ativo = "0"
	}
	if appAberto {
		aberto = AppID
	}
	scripts := map[string]string{
		"systemctl": `echo "systemctl $*" >> "$HOME/chamadas.log"
case "$*" in *is-active*) exit ` + ativo + ` ;; esac
`,
		"flatpak": `echo "flatpak $*" >> "$HOME/chamadas.log"
case "$1" in ps) echo "` + aberto + `" ;; esac
`,
	}
	for nome, corpo := range scripts {
		if err := os.WriteFile(filepath.Join(bin, nome), []byte("#!/bin/sh\n"+corpo), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return home, bin
}

func rodar(t *testing.T, home, bin, script string) string {
	t.Helper()
	cmd := exec.Command("bash", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script falhou: %v\n%s", err, out)
	}
	return string(out)
}

func chamadas(t *testing.T, home string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, "chamadas.log"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

func origemFalsa(t *testing.T, conteudo string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func ler(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func precisaDoBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash não encontrado")
	}
}

// Pacote nativo com o agente rodando: ele para antes da cópia e volta
// depois; a configuração anterior vai para um backup datado.
func TestScriptConfigNativo(t *testing.T) {
	precisaDoBash(t)
	home, bin := ambienteFalso(t, true, false)
	dst := filepath.Join(home, ".config/openlogi/config.toml")
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("schema_version = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	origem := origemFalsa(t, "schema_version = 11\n")

	rodar(t, home, bin, ScriptConfig(origem, false))

	if got := ler(t, dst); got != "schema_version = 11\n" {
		t.Errorf("config = %q", got)
	}
	backups, _ := filepath.Glob(dst + ".bak-*")
	if len(backups) != 1 || ler(t, backups[0]) != "schema_version = 1\n" {
		t.Errorf("backups = %v, esperado 1 com a configuração anterior", backups)
	}
	want := "systemctl --user is-active --quiet " + Servico + "\n" +
		"systemctl --user stop " + Servico + "\n" +
		"systemctl --user start " + Servico + "\n"
	if got := chamadas(t, home); got != want {
		t.Errorf("chamadas =\n%s\nesperado\n%s", got, want)
	}
}

// Primeira vez, sem o agente rodando: só copia, sem backup e sem ligar o
// agente (o módulo openlogi é quem o liga).
func TestScriptConfigNativoSemAgente(t *testing.T) {
	precisaDoBash(t)
	home, bin := ambienteFalso(t, false, false)
	origem := origemFalsa(t, "schema_version = 11\n")

	rodar(t, home, bin, ScriptConfig(origem, false))

	dst := filepath.Join(home, ".config/openlogi/config.toml")
	if got := ler(t, dst); got != "schema_version = 11\n" {
		t.Errorf("config = %q", got)
	}
	if backups, _ := filepath.Glob(dst + ".bak-*"); len(backups) != 0 {
		t.Errorf("backup sem configuração anterior: %v", backups)
	}
	if got := chamadas(t, home); strings.Contains(got, "start") || strings.Contains(got, "stop") {
		t.Errorf("mexeu no agente parado:\n%s", got)
	}
}

// Configuração igual: não para o agente nem faz backup.
func TestScriptConfigIgual(t *testing.T) {
	precisaDoBash(t)
	home, bin := ambienteFalso(t, true, false)
	dst := filepath.Join(home, ".config/openlogi/config.toml")
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("schema_version = 11\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := rodar(t, home, bin, ScriptConfig(origemFalsa(t, "schema_version = 11\n"), false))

	if !strings.Contains(out, "já é a do autor") {
		t.Errorf("saída = %q", out)
	}
	if got := chamadas(t, home); got != "" {
		t.Errorf("chamadas com a configuração igual:\n%s", got)
	}
	if backups, _ := filepath.Glob(dst + ".bak-*"); len(backups) != 0 {
		t.Errorf("backup com a configuração igual: %v", backups)
	}
}

// Flatpak aberto: fecha o app e grava na pasta de configuração do sandbox.
func TestScriptConfigFlatpak(t *testing.T) {
	precisaDoBash(t)
	home, bin := ambienteFalso(t, false, true)

	rodar(t, home, bin, ScriptConfig(origemFalsa(t, "schema_version = 11\n"), true))

	dst := filepath.Join(home, ".var/app", AppID, "config/openlogi/config.toml")
	if got := ler(t, dst); got != "schema_version = 11\n" {
		t.Errorf("config = %q", got)
	}
	want := "flatpak ps --columns=application\nflatpak kill " + AppID + "\n"
	if got := chamadas(t, home); got != want {
		t.Errorf("chamadas =\n%s\nesperado\n%s", got, want)
	}
}
