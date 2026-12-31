package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

func texto(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

// A tela da identidade vem depois do checklist, recusa a incompleta, e a
// confirmação mostra a escolhida; ao voltar ao checklist e confirmar de novo,
// os campos vêm preenchidos.
func TestTelaDaIdentidadeDoGit(t *testing.T) {
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{},
		Log:     log,
		Host:    soAna{},
		Modulos: []core.Module{{ID: core.IDGit, Title: "Git"}},
		Preparo: sessao.Preparo{Usuario: "ana", Interativo: true},
	})
	s.MarcarTodos()
	m := New(Config{Sys: &sysinfo.Info{}, Sessao: s})
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = apertar(nm.(Model), k(tea.KeyEnter))
	if m.state != stateIdentidade {
		t.Fatalf("depois do checklist: tela %v, queria a da identidade", m.state)
	}

	// O "q" é texto aqui, e não o atalho de sair.
	m = apertar(m, texto("Quim q"), k(tea.KeyEnter), k(tea.KeyEnter))
	if m.state != stateIdentidade || !strings.Contains(m.View(), "ou nenhum dos dois") {
		t.Fatalf("sem o e-mail: tela %v:\n%s", m.state, m.View())
	}
	m = apertar(m, texto("quim@exemplo.test"), k(tea.KeyEnter))
	if m.state != stateConfirm || !strings.Contains(m.View(), "Quim q <quim@exemplo.test>") {
		t.Fatalf("confirmação sem a identidade: tela %v:\n%s", m.state, m.View())
	}

	m = apertar(m, k(tea.KeyEsc), k(tea.KeyEnter))
	if m.state != stateIdentidade || m.gitCampos[campoGitEmail].Value() != "quim@exemplo.test" {
		t.Fatalf("de novo: tela %v, e-mail %q", m.state, m.gitCampos[campoGitEmail].Value())
	}
	m = apertar(m, k(tea.KeyEsc))
	if m.state != stateSelect {
		t.Errorf("esc: tela %v, queria o checklist", m.state)
	}
}
