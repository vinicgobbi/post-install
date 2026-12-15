package modules

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// Depois do Ctrl+C, o contexto da execução está cancelado e nenhum comando
// roda; os de c.Limpeza() precisam rodar mesmo assim (ex.: voltar o
// plasmashell), sem mexer no Ctx original.
func TestLimpezaIgnoraCancelamento(t *testing.T) {
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := &Ctx{Runner: &runner.Runner{Ctx: ctx, Log: log}}

	if err := c.Run("true"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run com o contexto cancelado = %v, esperado context.Canceled", err)
	}
	cl, fim := c.Limpeza()
	defer fim()
	if err := cl.Run("true"); err != nil {
		t.Fatalf("Run na limpeza = %v, esperado nil", err)
	}
	if _, ok := cl.Runner.Ctx.Deadline(); !ok {
		t.Error("o contexto da limpeza não tem prazo")
	}
	if c.Runner.Ctx != ctx || cl.Runner == c.Runner {
		t.Error("c.limpeza() alterou o Ctx original")
	}
}

// O trecho de backup de um arquivo do usuário, rodado duas vezes no bash:
// fica a cópia do original, não a da segunda vez; sem o arquivo, nada.
func TestBackupArquivoUsuario(t *testing.T) {
	home := t.TempDir()
	arq := filepath.Join(home, ".config", "plasmashellrc")
	if err := os.MkdirAll(filepath.Dir(arq), 0o755); err != nil {
		t.Fatal(err)
	}
	rodar := func(script string) {
		t.Helper()
		cmd := exec.Command("bash", "-c", "set -e\n"+script)
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	rodar(usuario.BackupArquivo(arq)) // sem o arquivo
	copia := filepath.Join(home, ".local/share/post-install/backups", runner.Marca, "plasmashellrc")
	if _, err := os.Stat(copia); !os.IsNotExist(err) {
		t.Fatalf("backup criado sem o arquivo existir (%v)", err)
	}
	for _, conteudo := range []string{"original\n", "alterado\n"} {
		if err := os.WriteFile(arq, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
		rodar(usuario.BackupArquivo(arq))
	}
	if data, err := os.ReadFile(copia); err != nil || string(data) != "original\n" {
		t.Errorf("backup = %q (%v), esperado o conteúdo original", data, err)
	}
}
