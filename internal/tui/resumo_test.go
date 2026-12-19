package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

func resultados() []engine.Result {
	r := func(id string, s engine.Status, err error) engine.Result {
		return engine.Result{Module: core.Module{ID: id, Title: id}, Status: s, Err: err}
	}
	return []engine.Result{
		r("go", engine.Done, nil),
		r("mise", engine.Failed, errors.New("exit status 1")),
		r("node", engine.Skipped, errors.New("dependência 'mise' não concluída")),
		r("ruby", engine.DoneWithWarnings, nil),
		r("limpeza", engine.Canceled, nil),
	}
}

// Só o que falhou, foi pulado ou cancelado precisa rodar de novo.
func TestNaoConcluidos(t *testing.T) {
	if got := NaoConcluidos(resultados()); !slices.Equal(got, []string{"mise", "node", "limpeza"}) {
		t.Errorf("NaoConcluidos = %v", got)
	}
}

// Com falha, o resumo diz onde está o motivo e como repetir só o que não
// terminou; sem falha, não fala de nenhum dos dois.
func TestSummaryRepetir(t *testing.T) {
	s := Summary(resultados(), time.Minute, nil, "sudo ./post-install --modules mise,node,limpeza")
	for _, want := range []string{"O motivo de cada falha está no log", "Para tentar de novo só o que não terminou:", "sudo ./post-install --modules mise,node,limpeza"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q no resumo:\n%s", want, s)
		}
	}
	ok := Summary(resultados()[:1], time.Minute, nil, "")
	if strings.Contains(ok, "falha está no log") || strings.Contains(ok, "tentar de novo") {
		t.Errorf("resumo sem falhas fala de falha:\n%s", ok)
	}
}

// Os módulos com cuidado aparecem com ⚠ na seleção e com o motivo na
// confirmação, quando marcados.
func TestCuidadosNaTUI(t *testing.T) {
	mods := []core.Module{{ID: "go", Title: "Go", Grupo: core.GrupoDesenvolvimento}, {ID: "shell", Title: "Zsh e dotfiles", Grupo: core.GrupoTerminal}}
	m := New(Config{Sys: &sysinfo.Info{}, Sessao: tudoMarcado(mods)})
	mm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = mm.(Model)
	if v := m.viewSelect(); !strings.Contains(v, "Zsh e dotfiles ⚠") || strings.Contains(v, "Go ⚠") {
		t.Errorf("seleção sem o ⚠ certo:\n%s", v)
	}
	m = apertar(m, k(tea.KeyEnter))
	if v := m.viewConfirm(); !strings.Contains(v, "Zsh e dotfiles: "+core.Cuidados["shell"]) {
		t.Errorf("confirmação sem o motivo:\n%s", v)
	}
	m = apertar(m, k(tea.KeyEsc), k(tea.KeyDown), espaco, k(tea.KeyEnter))
	if v := m.viewConfirm(); strings.Contains(v, "Atenção") {
		t.Errorf("confirmação com aviso sem módulo com cuidado marcado:\n%s", v)
	}
}
