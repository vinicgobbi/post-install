package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/runlog"
)

func TestPrimaryFingerprints(t *testing.T) {
	// Saída real (resumida) de "gpg --with-colons --show-keys" do keyring do
	// GitHub CLI: duas chaves primárias, cada uma com uma subchave.
	saida := `pub:e:4096:1:23F3D4EA75716059:1631745044:1726353044::-:::sc::::::23::0:
fpr:::::::::2C6106201985B60E6C7AC87323F3D4EA75716059:
uid:e::::1631745044::5C1FD3A3B4CD1A12::GitHub CLI <opensource+cli@github.com>::::::::::0:
sub:e:4096:1:E5FAF19590714157:1631745044:1726353044:::::e::::::23:
fpr:::::::::5700BAB26C8DE75F3EE323FEE5FAF19590714157:
pub:-:4096:1:5612B36462313325:1725380000:1882000000::-:::sc::::::23::0:
fpr:::::::::7F38BBB59D064DBCB3D84D725612B36462313325:
sub:-:4096:1:F4CAB2C46C97E579:1725380000:1882000000:::::e::::::23:
fpr:::::::::B84252FAAA164D9EBEA2E2C1F4CAB2C46C97E579:
`
	got := primaryFingerprints(saida)
	want := []string{"2C6106201985B60E6C7AC87323F3D4EA75716059", "7F38BBB59D064DBCB3D84D725612B36462313325"}
	if !slices.Equal(got, want) {
		t.Errorf("primaryFingerprints = %v, esperado %v", got, want)
	}
}

func TestVerifySHA256(t *testing.T) {
	f := filepath.Join(t.TempDir(), "x")
	if err := os.WriteFile(f, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	const abc = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if err := VerifySHA256(f, abc); err != nil {
		t.Errorf("hash correto recusado: %v", err)
	}
	if err := VerifySHA256(f, "00"+abc[2:]); err == nil {
		t.Error("hash errado aceito")
	}
}

func TestCopiarArquivoRecusaLink(t *testing.T) {
	log, _ := runlog.New("", "")
	r := &Runner{Ctx: context.Background(), Log: log}
	dir := t.TempDir()
	segredo := filepath.Join(dir, "shadow")
	if err := os.WriteFile(segredo, []byte("segredo"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "imagem.jpg")
	if err := os.Symlink(segredo, link); err != nil {
		t.Fatal(err)
	}
	if err := r.CopiarArquivo(link, filepath.Join(dir, "copia"), 0o644); err == nil {
		t.Fatal("CopiarArquivo seguiu o link")
	}
	if _, err := os.Stat(filepath.Join(dir, "copia")); err == nil {
		t.Fatal("o destino não deveria ter sido criado")
	}

	comum := filepath.Join(dir, "comum")
	if err := os.WriteFile(comum, []byte("conteúdo"), 0o600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "copia")
	if err := r.CopiarArquivo(comum, dest, 0o644); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dest); string(b) != "conteúdo" {
		t.Errorf("cópia = %q", b)
	}
	if info, _ := os.Stat(dest); info.Mode().Perm() != 0o644 {
		t.Errorf("permissão = %o", info.Mode().Perm())
	}
	// O destino é sempre novo: não sobrescreve nem segue um link plantado.
	if err := r.CopiarArquivo(comum, dest, 0o644); err == nil {
		t.Error("CopiarArquivo sobrescreveu um destino existente")
	}
}

// O erro de um comando guarda só o fim da saída (stdout e stderr, na ordem),
// e a mensagem continua "comando: causa".
func TestErroComando(t *testing.T) {
	log, _ := runlog.New("", "")
	r := &Runner{Ctx: context.Background(), Log: log}
	err := r.Run("sh", "-c", "head -c 20000 /dev/zero | tr '\\0' a; echo; echo fim-da-saida >&2; exit 3")
	var ec *ErroComando
	if !errors.As(err, &ec) {
		t.Fatalf("erro = %#v, esperado um *ErroComando", err)
	}
	if !strings.HasSuffix(err.Error(), ": exit status 3") || !strings.HasPrefix(err.Error(), "sh -c ") {
		t.Errorf("mensagem = %q", err.Error())
	}
	if len(ec.Saida) != limiteFimSaida || !strings.HasSuffix(ec.Saida, "\nfim-da-saida\n") {
		t.Errorf("saída com %d bytes, terminando em %q", len(ec.Saida), ec.Saida[max(0, len(ec.Saida)-20):])
	}
	var saida *exec.ExitError
	if !errors.As(err, &saida) || saida.ExitCode() != 3 {
		t.Errorf("a causa não é o *exec.ExitError com código 3: %v", err)
	}
	if err := r.Run("true"); err != nil {
		t.Errorf("true falhou: %v", err)
	}
}

// O "exit 0" de um script com set -e, rodado como o usuário, não pode virar
// erro por causa do ~/.bash_logout: o login shell o lê no builtin exit, e o
// do Ubuntu e do Mint chama o clear_console, que falha sem terminal.
func TestSuScriptIgnoraFalhaDoBashLogout(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".bash_logout"), []byte("false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Runner{User: "ana"}
	casos := []struct {
		script string
		status int
	}{
		{"set -e\necho pronto\nexit 0", 0},
		{"set -e\nfalse", 1},
		{"exit 3", 3},
		{"true", 0},
	}
	for _, c := range casos {
		args := r.suScript(c.script)
		cmd := exec.Command("bash", "-l", "-c", args[len(args)-1])
		cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
		err := cmd.Run()
		status := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			status = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if status != c.status {
			t.Errorf("script %q: status %d, esperado %d", c.script, status, c.status)
		}
	}
}
