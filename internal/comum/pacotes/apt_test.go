package pacotes

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// hostLocks é uma máquina falsa em que o lslocks devolve saida.
type hostLocks struct{ saida string }

func (h hostLocks) Consultar(name string, args []string) ([]byte, []byte, error) {
	if name == "lslocks" {
		return []byte(h.saida), nil, nil
	}
	return nil, nil, errors.New("comando inesperado: " + name)
}
func (hostLocks) LookPath(name string) (string, error) { return "", errors.New("sem " + name) }
func (hostLocks) FS() fs.FS                            { return fstest.MapFS{} }
func (hostLocks) Transport() http.RoundTripper         { return nil }

func ctxTeste(t *testing.T, ctx context.Context, h runner.Host) (*core.Ctx, *[]string) {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	var linhas []string
	log.SetSink(func(e runlog.Entry) { linhas = append(linhas, e.Text) })
	return &core.Ctx{Runner: &runner.Runner{Ctx: ctx, Log: log, DryRun: true, Host: h}}, &linhas
}

// Todo apt-get leva a espera pelo lock do dpkg e mantém os conffiles do
// usuário, sem perguntar.
func TestAptGet(t *testing.T) {
	c, linhas := ctxTeste(t, context.Background(), hostLocks{})
	if err := AptGetEnv(c, []string{"ACCEPT_EULA=Y"}, "install", "-y", "pacote"); err != nil {
		t.Fatal(err)
	}
	want := "[dry-run] ACCEPT_EULA=Y apt-get -o DPkg::Lock::Timeout=600 -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold install -y pacote"
	if got := strings.Join(*linhas, "\n"); got != want {
		t.Errorf("log = %q, esperado %q", got, want)
	}
	// ComandoAptGet não altera a lista das opções de quem veio antes.
	a, b := ComandoAptGet("update"), ComandoAptGet("clean")
	if a[len(a)-1] != "update" || b[len(b)-1] != "clean" {
		t.Errorf("ComandoAptGet = %v e %v", a, b)
	}
}

// O update é repetido enquanto o lock das listas estiver ocupado ou um
// espelho estiver sincronizando, cada motivo com o seu limite e a sua espera.
func TestAtualizarListas(t *testing.T) {
	comum := &runner.ErroComando{Desc: "apt-get update", Err: errors.New("exit status 100"),
		Saida: "E: The repository 'http://exemplo.com x Release' does not have a Release file.\n"}
	espelho := &runner.ErroComando{Desc: "apt-get update", Err: errors.New("exit status 100"),
		Saida: "E: Failed to fetch http://archive.ubuntu.com/ubuntu/dists/noble-updates/main/binary-amd64/Packages.gz  File has unexpected size (1221532 != 1221553). Mirror sync in progress? [IP: 91.189.91.81 80]\n"}
	hash := &runner.ErroComando{Desc: "apt-get update", Err: errors.New("exit status 100"),
		Saida: "E: Failed to fetch http://br.archive.ubuntu.com/ubuntu/dists/noble/InRelease  Hash Sum mismatch\n"}
	casos := []struct {
		nome       string
		falha      error
		falhas     int  // quantas vezes o update falha antes de passar
		travadas   bool // se o lock das listas está ocupado
		tentativas int
		espera     time.Duration
		erro       bool
	}{
		{"passa de primeira", comum, 0, false, 1, 0, false},
		{"falha comum: não repete", comum, 5, false, 1, 0, true},
		{"lock liberado na terceira", comum, 2, true, 3, esperaListas, false},
		{"lock que não sai: desiste", comum, tentativasListas + 5, true, tentativasListas, esperaListas, true},
		{"espelho sincronizado na terceira", espelho, 2, false, 3, esperaEspelho, false},
		{"hash que não bate na segunda", hash, 1, false, 2, esperaEspelho, false},
		{"espelho que não termina: desiste", espelho, tentativasEspelho + 5, false, tentativasEspelho, esperaEspelho, true},
		{"erro sem a saída: não repete", errors.New("exit status 100"), 5, false, 1, 0, true},
	}
	for _, cc := range casos {
		t.Run(cc.nome, func(t *testing.T) {
			c, _ := ctxTeste(t, context.Background(), hostLocks{})
			n := 0
			var esperas []time.Duration
			err := atualizarListas(c,
				func() error {
					n++
					if n <= cc.falhas {
						return cc.falha
					}
					return nil
				},
				func() bool { return cc.travadas },
				func(d time.Duration) error { esperas = append(esperas, d); return nil },
			)
			if n != cc.tentativas || (err != nil) != cc.erro {
				t.Errorf("tentativas = %d, erro = %v; esperado %d, erro %v", n, err, cc.tentativas, cc.erro)
			}
			if len(esperas) != n-1 { // uma espera entre cada tentativa
				t.Errorf("esperas = %d com %d tentativas", len(esperas), n)
			}
			for _, d := range esperas {
				if d != cc.espera {
					t.Errorf("espera de %v, esperado %v", d, cc.espera)
				}
			}
		})
	}
}

// O erro do apt-get mostra o comando sem as opções fixas e guarda o fim da
// saída, que o AtualizarListas usa para reconhecer o espelho sincronizando.
func TestAptGetErroCurto(t *testing.T) {
	dir := t.TempDir()
	falso := "#!/bin/sh\necho 'Hit:1 http://archive.ubuntu.com/ubuntu noble InRelease'\necho 'E: Failed to fetch x  File has unexpected size (1 != 2). Mirror sync in progress?' >&2\nexit 100\n"
	if err := os.WriteFile(filepath.Join(dir, "apt-get"), []byte(falso), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	c, _ := ctxTeste(t, context.Background(), hostLocks{})
	c.DryRun = false

	err := AptGetEnv(c, []string{"LC_ALL=C"}, "update")
	if err == nil || err.Error() != "apt-get update: exit status 100" {
		t.Fatalf("erro = %v, esperado \"apt-get update: exit status 100\"", err)
	}
	var ec *runner.ErroComando
	if !errors.As(err, &ec) || !strings.Contains(ec.Saida, "Hit:1") || !strings.Contains(ec.Saida, "Mirror sync in progress?") {
		t.Errorf("a saída não chegou ao erro: %#v", err)
	}
	if !espelhoSincronizando(err) {
		t.Error("espelhoSincronizando = false com a mensagem do apt")
	}
}

// O cancelamento durante a espera interrompe as tentativas.
func TestAtualizarListasCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	c, _ := ctxTeste(t, ctx, hostLocks{})
	n := 0
	err := atualizarListas(c,
		func() error { n++; return errors.New("falhou") },
		func() bool { return true },
		func(d time.Duration) error { cancel(); return esperar(c, d) },
	)
	if !errors.Is(err, context.Canceled) || n != 1 {
		t.Errorf("err = %v depois de %d tentativas; esperado o cancelamento depois de 1", err, n)
	}
}

// O lslocks lista um caminho por linha; só o lock das listas conta.
func TestListasTravadas(t *testing.T) {
	for saida, want := range map[string]bool{
		"":                                  false,
		"/var/lib/dpkg/lock-frontend\n":     false,
		"/run/x\n/var/lib/apt/lists/lock\n": true,
		"/var/lib/apt/lists/lock.bak\n":     false,
	} {
		c, _ := ctxTeste(t, context.Background(), hostLocks{saida})
		if got := listasTravadas(c); got != want {
			t.Errorf("listasTravadas com %q = %v, esperado %v", saida, got, want)
		}
	}
}
