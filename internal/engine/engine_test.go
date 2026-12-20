package engine

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/plataforma"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
)

func fakeMods(runs map[string]error) []core.Module {
	mk := func(id string, deps ...string) core.Module {
		return core.Module{ID: id, Title: id, Deps: deps, Run: func(*core.Ctx) error { return runs[id] }}
	}
	return []core.Module{mk("a"), mk("b", "a"), mk("c", "b"), mk("d")}
}

func TestSelectWithDepsChain(t *testing.T) {
	mods := fakeMods(nil)
	sel := make([]bool, len(mods))
	added := SelectWithDeps(mods, sel, 2)
	if !slices.Equal(sel, []bool{true, true, true, false}) {
		t.Fatalf("sel = %v", sel)
	}
	if !slices.Equal(added, []string{"b", "a"}) {
		t.Fatalf("added = %v", added)
	}
}

func TestDeselectWithDependents(t *testing.T) {
	mods := fakeMods(nil)
	sel := []bool{true, true, true, true}
	removed := DeselectWithDependents(mods, sel, 0)
	if !slices.Equal(sel, []bool{false, false, false, true}) {
		t.Fatalf("sel = %v", sel)
	}
	if !slices.Equal(removed, []string{"b", "c"}) {
		t.Fatalf("removed = %v", removed)
	}
}

// Em cada distribuição e desktop, as dependências de cada módulo existem na
// mesma lista e rodam antes dele.
func TestRealModulesDepsExist(t *testing.T) {
	for _, distro := range plataforma.Todas() {
		for _, desk := range distro.Desktops {
			all := distro.Modulos(desk)
			ids := index(all)
			for i, m := range all {
				for _, d := range m.Deps {
					j, ok := ids[d]
					if !ok {
						t.Errorf("%s (%s): %s depende de %q, que não existe", distro.Nome, desk, m.ID, d)
					} else if j >= i {
						t.Errorf("%s (%s): %s depende de %s, que roda depois dele", distro.Nome, desk, m.ID, d)
					}
				}
			}
		}
	}
}

func TestRunSkipsDependentsOfFailure(t *testing.T) {
	mods := fakeMods(map[string]error{"a": errors.New("boom")})
	log, _ := runlog.New("", "test")
	c := &core.Ctx{Runner: &runner.Runner{Ctx: context.Background(), Log: log}}

	res := Run(context.Background(), mods, c, Options{}, func(any) {})
	want := []Status{Failed, Skipped, Skipped, Done}
	for i, r := range res {
		if r.Status != want[i] {
			t.Errorf("%s: status %v, esperado %v", r.Module.ID, r.Status, want[i])
		}
	}

	res = Run(context.Background(), mods, c, Options{FailFast: true}, func(any) {})
	if res[3].Status != Canceled {
		t.Errorf("fail-fast: d deveria ser cancelado, veio %v", res[3].Status)
	}
}

// Só o que falhou, foi pulado ou cancelado precisa rodar de novo.
func TestNaoConcluidos(t *testing.T) {
	r := func(id string, s Status) Result { return Result{Module: core.Module{ID: id}, Status: s} }
	res := []Result{r("go", Done), r("mise", Failed), r("node", Skipped), r("rust", DoneWithWarnings), r("limpeza", Canceled)}
	if got := NaoConcluidos(res); !slices.Equal(got, []string{"mise", "node", "limpeza"}) {
		t.Errorf("NaoConcluidos = %v", got)
	}
}
