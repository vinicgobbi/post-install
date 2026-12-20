package tui

import (
	"errors"
	"io/fs"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// soAna é uma máquina falsa em que só o usuário "ana" existe.
type soAna struct{}

func (soAna) Consultar(name string, args []string) ([]byte, []byte, error) {
	if name+" "+strings.Join(args, " ") == "id -u -- ana" {
		return []byte("1000\n"), nil, nil
	}
	return nil, nil, errors.New("sem resposta na máquina falsa")
}
func (soAna) LookPath(string) (string, error) { return "", exec.ErrNotFound }
func (soAna) FS() fs.FS                       { return fstest.MapFS{} }
func (soAna) Transport() http.RoundTripper    { return nil }

// A tela do usuário vem antes do checklist e sugere quem executou o sudo;
// um usuário que não existe é recusado pela sessão.
func TestUsuarioAntesDoChecklist(t *testing.T) {
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{},
		Log:     log,
		Host:    soAna{},
		Modulos: []core.Module{{ID: "a", Title: "A"}},
		Getenv:  func(k string) string { return map[string]string{"SUDO_USER": "ana"}[k] },
		Preparo: sessao.Preparo{Interativo: true},
	})
	s.MarcarTodos()
	m := New(Config{Sys: &sysinfo.Info{}, Sessao: s})
	if m.state != stateUser || !strings.Contains(m.viewUser(), "ana") {
		t.Fatalf("primeira tela %v, queria a do usuário sugerindo ana:\n%s", m.state, m.viewUser())
	}

	m = apertar(m, k(tea.KeyDown), k(tea.KeyEnter), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("bia")}, k(tea.KeyEnter))
	if m.state != stateUser || !strings.Contains(m.userErr, "bia") {
		t.Fatalf("usuário inexistente: tela %v, erro %q", m.state, m.userErr)
	}

	m = apertar(m, k(tea.KeyEsc), k(tea.KeyUp), k(tea.KeyEnter))
	if m.state != stateSelect || m.User() != "ana" {
		t.Errorf("depois de escolher ana: tela %v, usuário %q; queria o checklist", m.state, m.User())
	}
}
