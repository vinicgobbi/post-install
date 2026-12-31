package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sessao"
)

// ---- Tela: identidade do Git ----

// Os campos da tela, na ordem.
const (
	campoGitNome = iota
	campoGitEmail
)

// prepararIdentidade cria os campos, preenchidos com a identidade atual.
func (m *Model) prepararIdentidade(atual core.IdentidadeGit) {
	campo := func(prompt, exemplo, valor string) textinput.Model {
		in := textinput.New()
		in.Prompt, in.Placeholder = prompt, exemplo
		in.SetValue(valor)
		return in
	}
	m.gitCampos = [2]textinput.Model{
		campoGitNome:  campo("Nome:   ", "Fulano de Tal", atual.Nome),
		campoGitEmail: campo("E-mail: ", "fulano@exemplo.com", atual.Email),
	}
	m.gitErr = ""
	m.focarIdentidade(campoGitNome)
}

// focarIdentidade leva o cursor ao campo i.
func (m *Model) focarIdentidade(i int) tea.Cmd {
	m.gitCampos[m.gitFoco].Blur()
	m.gitFoco = i
	return m.gitCampos[i].Focus()
}

func (m Model) updateIdentidade(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.state = stateSelect
		return m, nil
	case "tab", "shift+tab", "up", "down":
		cmd := m.focarIdentidade(1 - m.gitFoco)
		return m, cmd
	case "enter":
		if m.gitFoco == campoGitNome {
			cmd := m.focarIdentidade(campoGitEmail)
			return m, cmd
		}
		err := m.cfg.Sessao.Responder(sessao.Resposta{IdentidadeGit: core.IdentidadeGit{
			Nome:  strings.TrimSpace(m.gitCampos[campoGitNome].Value()),
			Email: strings.TrimSpace(m.gitCampos[campoGitEmail].Value()),
		}})
		if err != nil {
			m.gitErr = err.Error()
			return m, nil
		}
		m.status = ""
		cmd := m.avancar()
		return m, cmd
	}
	m.gitErr = ""
	return m.digitarIdentidade(msg)
}

// digitarIdentidade entrega msg (uma tecla ou o piscar do cursor) ao campo
// com o foco.
func (m Model) digitarIdentidade(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.gitCampos[m.gitFoco], cmd = m.gitCampos[m.gitFoco].Update(msg)
	return m, cmd
}

func (m Model) viewIdentidade() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	b.WriteString(boldStyle.Render("Qual nome e e-mail o Git deve usar nos seus commits?"))
	b.WriteString("\n")
	b.WriteString(subtleStyle.Render("Vão para o user.name e o user.email globais do usuário. Deixe os dois vazios para não alterar."))
	b.WriteString("\n\n")
	for _, campo := range m.gitCampos {
		b.WriteString(campo.View() + "\n")
	}
	b.WriteString("\n")
	if m.gitErr != "" {
		b.WriteString(errStyle.Render("✗ " + m.gitErr))
	}
	b.WriteString("\n\n")
	b.WriteString(help("tab", "trocar de campo", "enter", "continuar", "esc", "voltar", "ctrl+c", "sair"))
	return b.String()
}
