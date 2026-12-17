package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Em todas as telas principais: no tamanho mínimo, o conteúdo cabe no
// terminal; abaixo dele, aparece só o aviso, também dentro do terminal.
func TestTamanhoDoTerminal(t *testing.T) {
	mods := []core.Module{
		{ID: "a", Title: "Módulo com um título bem longo", Grupo: "Sistema", Desc: strings.Repeat("descrição ", 20)},
		{ID: "b", Title: "B", Grupo: "Rede"},
	}
	fim := &engine.FinishedEvent{Results: []engine.Result{
		{Module: mods[0], Status: engine.Done},
		{Module: mods[1], Status: engine.Failed, Err: errErroLongo},
	}}
	for _, tam := range [][2]int{{larguraMinima, alturaMinima}, {120, 40}, {60, 15}, {20, 5}} {
		pequeno := tam[0] < larguraMinima || tam[1] < alturaMinima
		for _, st := range []state{stateSelect, stateConfirm, stateRunning, stateDone} {
			m := New(Config{Sys: &sysinfo.Info{PrettyName: "Ubuntu"}, User: "ana", ValidateUser: func(string) error { return nil }, Modules: mods, Selected: []bool{true, true}})
			mm, _ := m.Update(tea.WindowSizeMsg{Width: tam[0], Height: tam[1]})
			m = mm.(Model)
			m.state, m.finished = st, fim
			v := m.View()
			if got := strings.Contains(v, "Terminal pequeno"); got != pequeno {
				t.Errorf("%dx%d, tela %d: aviso de terminal pequeno = %v", tam[0], tam[1], st, got)
			}
			if tam[0] < 40 || tam[1] < 10 {
				continue // nem o aviso cabe; só precisa aparecer
			}
			linhas := strings.Split(v, "\n")
			if len(linhas) > tam[1] {
				t.Errorf("%dx%d, tela %d: %d linhas", tam[0], tam[1], st, len(linhas))
			}
			for _, l := range linhas {
				if w := lipgloss.Width(l); w > tam[0] {
					t.Errorf("%dx%d, tela %d: linha com %d colunas: %q", tam[0], tam[1], st, w, l)
					break
				}
			}
		}
	}
}

var errErroLongo = &erroTexto{strings.Repeat("apt-get install -y pacote-com-nome-comprido ", 4) + ": exit status 100"}

type erroTexto struct{ s string }

func (e *erroTexto) Error() string { return e.s }
