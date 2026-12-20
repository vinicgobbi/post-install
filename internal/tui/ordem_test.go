package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// espaco é a tecla de espaço, que marca e desmarca nas listas.
var espaco = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}

// apertar envia as teclas ao modelo, em ordem. Como o Bubble Tea, espera a
// verificação das extensões que uma tecla dispara e entrega o fim dela.
func apertar(m Model, teclas ...tea.KeyMsg) Model {
	for _, k := range teclas {
		nm, cmd := m.Update(k)
		m = nm.(Model)
		if m.state == stateVerificando && cmd != nil {
			nm, _ = m.Update(cmd())
			m = nm.(Model)
		}
	}
	return m
}

// k é a tecla do tipo dado.
func k(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

// O checklist vem antes das perguntas do papel de parede e das extensões, que
// seguem o que foi marcado nele (e não a seleção inicial); a confirmação
// mostra a lista com as respostas aplicadas. Voltar da confirmação e
// desmarcar o papel de parede faz a pergunta dele sumir.
func TestChecklistAntesDoPapelDeParedeEDasExtensoes(t *testing.T) {
	mods := []core.Module{{ID: "ferramentas", Title: "Ferramentas"}, {ID: "papel_parede", Title: "Papel de parede"}, {ID: "extensoes", Title: "Extensões"}}
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{},
		Modulos: mods,
		VerificarExtensoes: func(*runner.Runner) (string, []sessao.Extensao, error) {
			return "48", []sessao.Extensao{{UUID: "velha@x", MaiorShell: "45"}}, nil
		},
		Preparo: sessao.Preparo{Usuario: "ana", Interativo: true, PapeisDeParede: []string{"/fundos/praia.jpg", "/fundos/serra.jpg"}},
	})
	s.Marcar("ferramentas")
	m := New(Config{Sys: &sysinfo.Info{}, Sessao: s})
	m = apertar(m)
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	m = nm.(Model)

	if m.state != stateSelect {
		t.Fatalf("primeira tela %v, queria o checklist", m.state)
	}
	m = apertar(m, k(tea.KeyDown), espaco, k(tea.KeyDown), espaco, k(tea.KeyEnter))
	if m.state != stateWallpaper {
		t.Fatalf("depois de marcar o papel de parede no checklist: tela %v, queria a do papel de parede", m.state)
	}
	m = apertar(m, k(tea.KeyDown), k(tea.KeyEnter))
	if m.state != stateExtensoes {
		t.Fatalf("depois do papel de parede: tela %v, queria a das extensões", m.state)
	}
	m = apertar(m, espaco, k(tea.KeyEnter))
	if m.state != stateConfirm {
		t.Fatalf("depois das extensões: tela %v, queria a confirmação", m.state)
	}
	v := m.View()
	for _, want := range []string{"3 módulos", "Papel de parede: serra.jpg", "velha@x"} {
		if !strings.Contains(v, want) {
			t.Errorf("confirmação sem %q:\n%s", want, v)
		}
	}

	m = apertar(m, k(tea.KeyEsc), k(tea.KeyUp), espaco, k(tea.KeyEnter))
	if m.state != stateExtensoes {
		t.Fatalf("depois de desmarcar o papel de parede: tela %v, queria a das extensões", m.state)
	}
	m = apertar(m, k(tea.KeyEnter))
	if v := m.View(); m.state != stateConfirm || !strings.Contains(v, "2 módulos") || strings.Contains(v, "Papel de parede:") {
		t.Errorf("tela %v; confirmação sem o papel de parede:\n%s", m.state, v)
	}
}
