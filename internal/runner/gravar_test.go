package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/runlog"
)

func runnerGravar(t *testing.T) (*Runner, string) {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "backup")
	return &Runner{Ctx: context.Background(), Log: log, Backup: backup}, backup
}

func ler(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Substituir um arquivo guarda o conteúdo anterior (só o original, mesmo
// gravando duas vezes) e não deixa temporários na pasta.
func TestWriteFileGuardaBackup(t *testing.T) {
	r, backup := runnerGravar(t)
	dir := t.TempDir()
	arq := filepath.Join(dir, "sources.list")
	if err := os.WriteFile(arq, []byte("original\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, conteudo := range []string{"novo\n", "mais novo\n"} {
		if err := r.WriteFile(arq, conteudo, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := ler(t, arq); got != "mais novo\n" {
		t.Errorf("conteúdo = %q", got)
	}
	if info, _ := os.Stat(arq); info.Mode().Perm() != 0o644 {
		t.Errorf("permissão = %o, esperado 644", info.Mode().Perm())
	}
	if got := ler(t, filepath.Join(backup, arq)); got != "original\n" {
		t.Errorf("backup = %q, esperado o conteúdo original", got)
	}
	entradas, _ := os.ReadDir(dir)
	if len(entradas) != 1 {
		t.Errorf("sobraram arquivos na pasta: %v", entradas)
	}
}

// Arquivo novo ou com o mesmo conteúdo: nenhum backup.
func TestWriteFileSemBackup(t *testing.T) {
	r, backup := runnerGravar(t)
	dir := t.TempDir()
	arq := filepath.Join(dir, "novo.list")
	for range 2 {
		if err := r.WriteFile(arq, "igual\n", 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(backup); !os.IsNotExist(err) {
		t.Errorf("criou backup sem conteúdo anterior diferente (%v)", err)
	}
}

// Num link, grava no alvo e mantém o link, como o os.WriteFile fazia.
func TestWriteFileSegueLink(t *testing.T) {
	r, _ := runnerGravar(t)
	dir := t.TempDir()
	alvo, link := filepath.Join(dir, "alvo"), filepath.Join(dir, "link")
	if err := os.WriteFile(alvo, []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(alvo, link); err != nil {
		t.Fatal(err)
	}
	if err := r.WriteFile(link, "b\n", 0o644); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("o link foi substituído por um arquivo")
	}
	if got := ler(t, alvo); got != "b\n" {
		t.Errorf("alvo = %q", got)
	}
}

// Sem conseguir guardar o backup, o arquivo fica como estava.
func TestWriteFileFalhaNoBackup(t *testing.T) {
	r, backup := runnerGravar(t)
	if err := os.WriteFile(backup, nil, 0o600); err != nil { // um arquivo no lugar da pasta
		t.Fatal(err)
	}
	arq := filepath.Join(t.TempDir(), "x.conf")
	if err := os.WriteFile(arq, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := r.WriteFile(arq, "novo\n", 0o644)
	if err == nil || !strings.Contains(err.Error(), "backup") {
		t.Fatalf("erro = %v, esperado falha no backup", err)
	}
	if got := ler(t, arq); got != "original\n" {
		t.Errorf("o arquivo mudou sem backup: %q", got)
	}
}

// Remove guarda a cópia antes de apagar.
func TestRemoveGuardaBackup(t *testing.T) {
	r, backup := runnerGravar(t)
	arq := filepath.Join(t.TempDir(), "mozilla.list")
	if err := os.WriteFile(arq, []byte("deb x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.Remove(arq); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(arq); !os.IsNotExist(err) {
		t.Error("o arquivo não foi removido")
	}
	if got := ler(t, filepath.Join(backup, arq)); got != "deb x\n" {
		t.Errorf("backup = %q", got)
	}
	if err := r.Remove(arq); err != nil {
		t.Errorf("Remove de arquivo inexistente = %v", err)
	}
}
