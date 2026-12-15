package tui

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/modules"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

func ehQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// Fora da execução, o sinal só fecha a interface.
func TestSinalForaDaExecucao(t *testing.T) {
	m := New(Config{Sys: &sysinfo.Info{}, User: "ana", ValidateUser: func(string) error { return nil }})
	if _, cmd := m.Update(SinalMsg{}); !ehQuit(cmd) {
		t.Error("SinalMsg fora da execução não saiu da interface")
	}
}

// Durante a execução, o sinal cancela o contexto dos módulos e a interface
// só sai depois do FinishedEvent, quando o engine já terminou.
func TestSinalDuranteExecucao(t *testing.T) {
	iniciou := make(chan context.Context, 1)
	m := New(Config{
		Sys: &sysinfo.Info{}, User: "ana", ValidateUser: func(string) error { return nil },
		Modules:  []modules.Module{{ID: "a", Title: "A"}},
		Selected: []bool{true},
		Start: func(ctx context.Context, _ modules.Escolhas, _ []modules.Module, _ func(any)) {
			iniciou <- ctx
			<-ctx.Done()
		},
	})
	nm, _ := m.startRun()
	m = nm.(Model)
	ctx := <-iniciou

	nm, cmd := m.Update(SinalMsg{})
	m = nm.(Model)
	if ehQuit(cmd) {
		t.Fatal("a interface saiu antes de o engine terminar")
	}
	if ctx.Err() == nil {
		t.Fatal("SinalMsg não cancelou a execução")
	}
	if !m.canceling {
		t.Error("a tela não mostra que está cancelando")
	}
	if _, cmd := m.Update(eventsMsg{engine.FinishedEvent{}}); !ehQuit(cmd) {
		t.Error("depois do FinishedEvent, a interface não saiu")
	}
}
