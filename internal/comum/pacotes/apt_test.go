package pacotes

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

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

// O update é repetido só enquanto o lock das listas estiver ocupado.
func TestAtualizarListas(t *testing.T) {
	falha := errors.New("apt-get update: exit status 100")
	casos := []struct {
		nome       string
		falhas     int  // quantas vezes o update falha antes de passar
		travadas   bool // se o lock das listas está ocupado
		tentativas int
		erro       bool
	}{
		{"passa de primeira", 0, false, 1, false},
		{"falha sem lock: não repete", 5, false, 1, true},
		{"lock liberado na terceira", 2, true, 3, false},
		{"lock que não sai: desiste", tentativasListas + 5, true, tentativasListas, true},
	}
	for _, cc := range casos {
		t.Run(cc.nome, func(t *testing.T) {
			c, _ := ctxTeste(t, context.Background(), hostLocks{})
			n, esperas := 0, 0
			err := atualizarListas(c,
				func() error {
					n++
					if n <= cc.falhas {
						return falha
					}
					return nil
				},
				func() bool { return cc.travadas },
				func() error { esperas++; return nil },
			)
			if n != cc.tentativas || (err != nil) != cc.erro {
				t.Errorf("tentativas = %d, erro = %v; esperado %d, erro %v", n, err, cc.tentativas, cc.erro)
			}
			if esperas != n-1 { // uma espera entre cada tentativa
				t.Errorf("esperas = %d com %d tentativas", esperas, n)
			}
		})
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
		func() error { cancel(); return esperar(c, esperaListas) },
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
