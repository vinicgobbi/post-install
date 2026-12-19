package sessao_test

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
	"github.com/vinicgobbi/post-install/internal/tui"
)

// maquina é uma máquina falsa só com os arquivos dados.
type maquina struct{ arquivos fstest.MapFS }

func (m maquina) Consultar(string, []string) ([]byte, []byte, error) {
	return nil, nil, errors.New("sem resposta na máquina falsa")
}
func (m maquina) LookPath(name string) (string, error) { return "", exec.ErrNotFound }
func (m maquina) FS() fs.FS                            { return m.arquivos }
func (m maquina) Transport() http.RoundTripper         { return nil }

// registro guarda o log da execução, uma linha por entrada.
type registro struct {
	mu     sync.Mutex
	linhas []string
}

func (r *registro) logger(t *testing.T) *runlog.Logger {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	log.SetSink(func(e runlog.Entry) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.linhas = append(r.linhas, e.Text)
	})
	return log
}

// posicao devolve o índice da primeira linha que contém trecho (-1 = nenhuma).
func (r *registro) posicao(trecho string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, l := range r.linhas {
		if strings.Contains(l, trecho) {
			return i
		}
	}
	return -1
}

// modulo é um módulo de teste com o título "Módulo <id>".
func modulo(id string, run func(c *core.Ctx) error, deps ...string) core.Module {
	return core.Module{ID: id, Title: "Módulo " + id, Deps: deps, Run: run}
}

// nada é o Run de um módulo que sempre conclui.
func nada(*core.Ctx) error { return nil }

// novaSessao é uma sessão em dry-run, numa máquina falsa com os arquivos dados.
func novaSessao(t *testing.T, reg *registro, arquivos fstest.MapFS) *sessao.Sessao {
	t.Helper()
	return sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{Familia: sysinfo.Ubuntu},
		Distro:  core.Distro{Nome: "teste"},
		Log:     reg.logger(t),
		DryRun:  true,
		WorkDir: "/tmp/post-install-teste",
		Host:    maquina{arquivos: arquivos},
	})
}

func TestLimpaSobrasAntesDosModulos(t *testing.T) {
	var reg registro
	s := novaSessao(t, &reg, fstest.MapFS{
		strings.TrimPrefix(sistema.SudoersAUR, "/"): {Data: []byte("ana ALL=(ALL) NOPASSWD: /usr/bin/pacman\n")},
	})

	s.Executar(context.Background(), core.Escolhas{User: "ana"}, []core.Module{modulo("a", nada)}, func(any) {})

	sobra, passo := reg.posicao("Removendo "+sistema.SudoersAUR), reg.posicao("Módulo a")
	if sobra < 0 {
		t.Fatalf("a sobra %s não foi removida; log: %q", sistema.SudoersAUR, reg.linhas)
	}
	if passo < 0 || sobra > passo {
		t.Errorf("a sobra foi removida na linha %d, depois do módulo (linha %d)", sobra, passo)
	}
}

func TestExecutaPeloEngine(t *testing.T) {
	var reg registro
	s := novaSessao(t, &reg, fstest.MapFS{})
	mods := []core.Module{
		modulo("base", func(*core.Ctx) error { return errors.New("quebrou") }),
		modulo("depende", nada, "base"),
		modulo("solto", nada),
	}
	var eventos []any

	res := s.Executar(context.Background(), core.Escolhas{User: "ana"}, mods, func(ev any) { eventos = append(eventos, ev) })

	want := []engine.Status{engine.Failed, engine.Skipped, engine.Done}
	if len(res) != len(want) {
		t.Fatalf("%d resultados, queria %d", len(res), len(want))
	}
	for i, st := range want {
		if res[i].Status != st {
			t.Errorf("%s: status %v, queria %v", res[i].Module.ID, res[i].Status, st)
		}
	}
	// A repetição roda de novo o que falhou e o que foi pulado por causa dele.
	if got := tui.NaoConcluidos(res); !slices.Equal(got, []string{"base", "depende"}) {
		t.Errorf("a repetição rodaria %q, queria [base depende]", got)
	}
	if len(eventos) == 0 {
		t.Fatal("nenhum evento chegou")
	}
	if fim, ok := eventos[len(eventos)-1].(engine.FinishedEvent); !ok || len(fim.Results) != len(mods) {
		t.Errorf("o último evento não é o fim da execução: %#v", eventos[len(eventos)-1])
	}
}

// pacotesFalsos marca de onde veio o gerenciador de pacotes.
type pacotesFalsos struct{ nome string }

func (pacotesFalsos) Instalar(*core.Ctx, []string, ...string) error { return nil }
func (pacotesFalsos) Instalado(*core.Ctx, string) bool              { return false }

func TestContextoLevaEscolhasEDistro(t *testing.T) {
	var reg registro
	s := sessao.Nova(sessao.Config{
		Sys:       &sysinfo.Info{Familia: sysinfo.Fedora},
		Distro:    core.Distro{Nome: "teste", Pacotes: pacotesFalsos{"dnf"}},
		Log:       reg.logger(t),
		DryRun:    true,
		WorkDir:   "/tmp/post-install-teste",
		ConfigDir: "/opt/post-install/Config",
		Host:      maquina{arquivos: fstest.MapFS{}},
	})
	mods := []core.Module{modulo("a", nada)}
	ctx, cancelar := context.WithCancel(context.Background())

	c := s.Contexto(ctx, core.Escolhas{User: "ana", Wallpaper: "/fundos/praia.jpg", ForcarExtensoes: []string{"x@y"}}, mods)

	if c.User != "ana" || c.Wallpaper != "/fundos/praia.jpg" || len(c.ForcarExtensoes) != 1 {
		t.Errorf("escolhas não chegaram: usuário %q, papel de parede %q, extensões %q", c.User, c.Wallpaper, c.ForcarExtensoes)
	}
	if p, ok := c.Pacotes.(pacotesFalsos); !ok || p.nome != "dnf" {
		t.Errorf("Pacotes = %#v, queria o da distro", c.Pacotes)
	}
	if c.Sys.Familia != sysinfo.Fedora || c.ConfigDir != "/opt/post-install/Config" || !c.DryRun {
		t.Errorf("configuração da sessão não chegou: família %v, ConfigDir %q, dry-run %v", c.Sys.Familia, c.ConfigDir, c.DryRun)
	}
	if len(c.Selecionados) != 1 || c.Selecionados[0].ID != "a" {
		t.Errorf("Selecionados = %v", c.Selecionados)
	}
	cancelar()
	if c.Runner.Ctx.Err() == nil {
		t.Error("o contexto dos módulos não foi cancelado junto")
	}
}
