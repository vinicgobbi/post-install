package usuario

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/vinicgobbi/post-install/internal/runner"
)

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
	rodar(BackupArquivo(arq)) // sem o arquivo
	copia := filepath.Join(home, ".local/share/post-install/backups", runner.Marca, "plasmashellrc")
	if _, err := os.Stat(copia); !os.IsNotExist(err) {
		t.Fatalf("backup criado sem o arquivo existir (%v)", err)
	}
	for _, conteudo := range []string{"original\n", "alterado\n"} {
		if err := os.WriteFile(arq, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
		rodar(BackupArquivo(arq))
	}
	if data, err := os.ReadFile(copia); err != nil || string(data) != "original\n" {
		t.Errorf("backup = %q (%v), esperado o conteúdo original", data, err)
	}
}
