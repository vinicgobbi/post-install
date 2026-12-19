package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// tudoMarcado é uma sessão com os módulos mods, todos marcados, num sistema
// testado, com o usuário "ana" já dado e terminal interativo.
func tudoMarcado(mods []core.Module) *sessao.Sessao {
	return sessaoCom(&sysinfo.Info{}, false, mods, sessao.Preparo{Usuario: "ana", Interativo: true})
}

// sessaoCom é uma sessão no sistema sys, com os módulos mods, todos
// marcados, e o preparo p.
func sessaoCom(sys *sysinfo.Info, dryRun bool, mods []core.Module, p sessao.Preparo) *sessao.Sessao {
	s := sessao.Nova(sessao.Config{Sys: sys, DryRun: dryRun, Modulos: mods})
	s.MarcarTodos()
	s.Preparar(p)
	return s
}

func TestLinhasSelecao(t *testing.T) {
	mods := []core.Module{{ID: "a", Grupo: "G1"}, {ID: "b", Grupo: "G1"}, {ID: "c", Grupo: "G2"}}
	got := linhasSelecao(mods)
	want := []linhaSelecao{{mod: -1, grupo: "G1"}, {mod: 0}, {mod: 1}, {mod: -1, grupo: "G2"}, {mod: 2}}
	if len(got) != len(want) {
		t.Fatalf("linhasSelecao = %v, esperado %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("linha %d = %v, esperado %v", i, got[i], want[i])
		}
	}
}

// No checklist, o espaço marca com as dependências e desmarca com os
// dependentes, avisando quais vieram junto.
func TestChecklistSegueAsDependencias(t *testing.T) {
	mods := []core.Module{{ID: "base", Title: "Base"}, {ID: "app", Title: "App", Deps: []string{"base"}}}
	sel := tudoMarcado(mods)
	sel.DesmarcarTodos()
	m := New(Config{Sys: &sysinfo.Info{}, Sessao: sel})
	espaco := tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}

	m, _ = tecla(m, tea.KeyDown)
	mm, _ := m.Update(espaco)
	m = mm.(Model)
	if !sel.Marcado("base") || !strings.Contains(m.status, "Também marcado (dependência): Base") {
		t.Errorf("marcar App: base marcado %v, status %q", sel.Marcado("base"), m.status)
	}

	m, _ = tecla(m, tea.KeyUp)
	mm, _ = m.Update(espaco)
	m = mm.(Model)
	if sel.Marcado("app") || !strings.Contains(m.status, "Também desmarcado (depende deste): App") {
		t.Errorf("desmarcar Base: app marcado %v, status %q", sel.Marcado("app"), m.status)
	}
}
