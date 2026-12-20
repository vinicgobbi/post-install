package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/vinicgobbi/post-install/internal/sessao"
)

// ---- Tela: verificando as extensões ----

// verificadoMsg avisa que a verificação das extensões terminou.
type verificadoMsg struct{}

// Enquanto a verificação roda, a tela só espera; o Ctrl+C (ou q) sai.
func (m Model) updateVerificando(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewVerificando() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	b.WriteString(m.spin.View() + " " + sessao.VerificandoExtensoes)
	b.WriteString("\n\n")
	b.WriteString(help("ctrl+c", "sair"))
	return b.String()
}

// ---- Tela: extensões do GNOME sem versão compatível ----

// Lista as extensões sem versão para o GNOME Shell da máquina, todas
// desmarcadas: por padrão não são instaladas, e o usuário marca as que quer
// instalar mesmo assim.
func (m Model) updateExtensoes(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	exts := m.perg.Extensoes.Incompativeis
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		return m, tea.Quit
	case "up", "k":
		if m.extCursor > 0 {
			m.extCursor--
		}
	case "down", "j":
		if m.extCursor < len(exts)-1 {
			m.extCursor++
		}
	case " ", "x":
		uuid := exts[m.extCursor].UUID
		if i := slices.Index(m.extMarcadas, uuid); i >= 0 {
			m.extMarcadas = slices.Delete(slices.Clone(m.extMarcadas), i, i+1)
		} else {
			m.extMarcadas = append(slices.Clone(m.extMarcadas), uuid)
		}
	case "enter":
		var forcar []string
		for _, e := range exts {
			if slices.Contains(m.extMarcadas, e.UUID) {
				forcar = append(forcar, e.UUID)
			}
		}
		return m.responder(sessao.Resposta{Extensoes: forcar})
	}
	return m, nil
}

func (m Model) viewExtensoes() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	b.WriteString(warnStyle.Bold(true).Render(fmt.Sprintf("Extensões sem versão compatível com o GNOME Shell %s", m.perg.Extensoes.Shell)))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Width(max(20, min(m.w, 100))).Render(
		"Estas extensões não serão instaladas automaticamente. Marque as que quiser instalar mesmo assim — " +
			"elas podem não funcionar corretamente (será instalada a versão mais recente publicada)."))
	b.WriteString("\n\n")

	for i, e := range m.perg.Extensoes.Incompativeis {
		check := subtleStyle.Render("[ ]")
		if slices.Contains(m.extMarcadas, e.UUID) {
			check = warnStyle.Render("[✓]")
		}
		nome, pointer := e.UUID, "  "
		if i == m.extCursor {
			pointer, nome = cursorStyle.Render("› "), cursorStyle.Render(nome)
		}
		b.WriteString(pointer + check + " " + nome + "  " + subtleStyle.Render("suporta até o GNOME "+e.MaiorShell) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(help("↑/↓", "mover", "espaço", "instalar mesmo assim", "enter", "continuar", "q", "sair"))
	return b.String()
}
