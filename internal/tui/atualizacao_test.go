package tui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

func tecla(m Model, k tea.KeyType) (Model, tea.Cmd) {
	nm, cmd := m.Update(tea.KeyMsg{Type: k})
	return nm.(Model), cmd
}

// comAtualizacao é a configuração da TUI com a v1.6.0 oferecida a quem está
// na v1.5.0, aplicada por apply, numa sessão nova (em dry-run, com dry).
func comAtualizacao(dry bool, apply func() error) Config {
	s := sessaoCom(&sysinfo.Info{}, dry, []core.Module{{ID: "a", Title: "A"}},
		sessao.Preparo{Usuario: "ana", Interativo: true, Versao: "v1.5.0", NovaVersao: "v1.6.0"})
	return Config{Sys: &sysinfo.Info{}, Version: "v1.5.0", DryRun: dry, Sessao: s, UpdateVersion: "v1.6.0", ApplyUpdate: apply}
}

func TestTelaAtualizacao(t *testing.T) {
	ok := func() error { return nil }

	// Ignorar: segue para a tela que viria sem a atualização.
	m := New(comAtualizacao(false, ok))
	if m.state != stateAtualizacao {
		t.Fatalf("estado inicial = %v, esperado a tela de atualização", m.state)
	}
	m, _ = tecla(m, tea.KeyDown)
	m, _ = tecla(m, tea.KeyEnter)
	if m.state != stateSelect || m.Updated() {
		t.Errorf("depois de ignorar: estado %v, atualizado %v", m.state, m.Updated())
	}

	// Atualizar com sucesso.
	m = New(comAtualizacao(false, ok))
	m, cmd := tecla(m, tea.KeyEnter)
	if !m.atualizando || cmd == nil {
		t.Fatal("enter em 'Atualizar agora' não iniciou a atualização")
	}
	nm, _ := m.Update(cmd())
	if m = nm.(Model); !m.Updated() {
		t.Error("atualização bem-sucedida não marcou Updated")
	}

	// Falha: mostra o erro e continua permitindo ignorar.
	m = New(comAtualizacao(false, func() error { return errors.New("sem rede") }))
	m, cmd = tecla(m, tea.KeyEnter)
	nm, _ = m.Update(cmd())
	if m = nm.(Model); m.Updated() || m.updErr != "sem rede" {
		t.Errorf("falha: atualizado %v, erro %q", m.Updated(), m.updErr)
	}

	// Dry-run: sem tela, só o aviso no topo.
	if m = New(comAtualizacao(true, ok)); m.state == stateAtualizacao {
		t.Error("dry-run não deveria abrir a tela de atualização")
	}
}
