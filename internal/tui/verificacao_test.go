package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// semTravar roda f e falha o teste se ela não voltar logo: a interface não
// pode esperar a verificação das extensões.
func semTravar(t *testing.T, oQue string, f func()) {
	t.Helper()
	pronto := make(chan struct{})
	go func() {
		defer close(pronto)
		f()
	}()
	select {
	case <-pronto:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s travou esperando a verificação das extensões", oQue)
	}
}

// comVerificacaoLenta é a TUI de uma sessão com o módulo de extensões
// marcado e uma verificação que só termina quando libera é fechado.
func comVerificacaoLenta(t *testing.T, libera <-chan struct{}) Model {
	t.Helper()
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{},
		Modulos: []core.Module{{ID: "ferramentas", Title: "Ferramentas"}, {ID: "extensoes", Title: "Extensões"}},
		VerificarExtensoes: func(*runner.Runner) (string, []sessao.Extensao, error) {
			<-libera
			return "48", []sessao.Extensao{{UUID: "velha@x", MaiorShell: "45"}}, nil
		},
	})
	s.MarcarTodos()
	s.Preparar(sessao.Preparo{Usuario: "ana", Interativo: true})
	var m Model
	semTravar(t, "New", func() { m = New(Config{Sys: &sysinfo.Info{}, Sessao: s}) })
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	return nm.(Model)
}

// A verificação das extensões roda fora do Update, com uma tela de espera
// que mostra o que está sendo verificado; terminada, segue para a pergunta
// das extensões.
func TestVerificacaoDasExtensoesNaoTravaATela(t *testing.T) {
	libera := make(chan struct{})
	m := comVerificacaoLenta(t, libera)
	if m.state != stateSelect {
		t.Fatalf("primeira tela %v, queria o checklist", m.state)
	}

	var cmd tea.Cmd
	semTravar(t, "o Enter no checklist", func() { m, cmd = tecla(m, tea.KeyEnter) })

	if v := m.View(); !strings.Contains(v, "Verificando a compatibilidade das extensões do GNOME") {
		t.Errorf("a tela de espera não diz o que verifica:\n%s", v)
	}
	if cmd == nil {
		t.Fatal("o Enter no checklist não disparou a verificação")
	}
	close(libera)
	nm, _ := m.Update(cmd())
	if m = nm.(Model); m.state != stateExtensoes {
		t.Errorf("depois da verificação: tela %v, queria a das extensões", m.state)
	}
}

// O Ctrl+C durante a verificação sai da interface na hora.
func TestCtrlCDuranteAVerificacaoSai(t *testing.T) {
	libera := make(chan struct{})
	defer close(libera)
	m := comVerificacaoLenta(t, libera)
	semTravar(t, "o Enter no checklist", func() { m, _ = tecla(m, tea.KeyEnter) })

	if _, cmd := tecla(m, tea.KeyCtrlC); !ehQuit(cmd) {
		t.Error("o Ctrl+C durante a verificação não saiu")
	}
}
