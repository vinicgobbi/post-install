package teclado

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
)

// O arquivo do repositório, que vai para o pacote da release.
var origem = filepath.Join("..", "..", "..", "Config", filepath.FromSlash(core.ArqXCompose))

func rodar(t *testing.T, home string) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash não encontrado")
	}
	cmd := exec.Command("bash", "-c", ScriptCedilha(origem))
	cmd.Env = append(os.Environ(), "HOME="+home)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script falhou: %v\n%s", err, out)
	}
}

// conferir compara o ~/.XCompose com o do repositório e devolve os backups.
func conferir(t *testing.T, home string) []string {
	t.Helper()
	want, err := os.ReadFile(origem)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(home, ".XCompose")
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf(".XCompose = %q", got)
	}
	backups, _ := filepath.Glob(dst + ".bak-*")
	return backups
}

// Sem o arquivo, só copia; rodar de novo não faz backup.
func TestCedilhaNova(t *testing.T) {
	home := t.TempDir()
	for range 2 {
		rodar(t, home)
		if b := conferir(t, home); len(b) != 0 {
			t.Errorf("backups = %v, esperado nenhum", b)
		}
	}
}

// Um .XCompose diferente vai para um backup datado.
func TestCedilhaComBackup(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".XCompose"), []byte("antigo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rodar(t, home)
	b := conferir(t, home)
	if len(b) != 1 {
		t.Fatalf("backups = %v, esperado 1", b)
	}
	if got, _ := os.ReadFile(b[0]); string(got) != "antigo\n" {
		t.Errorf("backup = %q", got)
	}
}

// Um link quebrado (ex.: de dotfiles que saíram do lugar) não faz o cp falhar.
func TestCedilhaLinkQuebrado(t *testing.T) {
	home := t.TempDir()
	if err := os.Symlink(filepath.Join(home, "sumiu"), filepath.Join(home, ".XCompose")); err != nil {
		t.Fatal(err)
	}
	rodar(t, home)
	if b := conferir(t, home); len(b) != 1 {
		t.Errorf("backups = %v, esperado o link", b)
	}
}
