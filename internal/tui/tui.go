// Package tui é a interface interativa (Bubble Tea): apresenta as perguntas
// da sessão (atualização → versão não testada → usuário → checklist → papel
// de parede → extensões → confirmação), roda a execução com progresso ao vivo
// e mostra o resumo. Quando perguntar é decisão da sessão.
package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Selecao é a seleção de módulos que a TUI mostra e altera no checklist
// (a da sessão). Marcar e desmarcar já seguem as dependências.
type Selecao interface {
	// Modulos são os módulos disponíveis, na ordem de execução.
	Modulos() []core.Module
	// Marcado diz se o módulo id está marcado.
	Marcado(id string) bool
	// Marcar marca id e as dependências; devolve os títulos marcados junto.
	Marcar(id string) []string
	// Desmarcar desmarca id e os dependentes; devolve os títulos
	// desmarcados junto.
	Desmarcar(id string) []string
	// MarcarTodos e DesmarcarTodos marcam ou desmarcam tudo.
	MarcarTodos()
	DesmarcarTodos()
	// Selecionados são os módulos marcados, na ordem de execução.
	Selecionados() []core.Module
}

// Sessao é a sessão que a TUI apresenta (a do pacote sessao): a seleção do
// checklist, as perguntas que faltam e as escolhas feitas. A TUI não decide
// quando perguntar: mostra a pergunta que Proxima descreve e entrega a
// resposta.
type Sessao interface {
	Selecao
	// Proxima é a próxima pergunta pendente (ok=false: nenhuma).
	Proxima() (p sessao.Pergunta, ok bool)
	// Responder responde à pergunta pendente; erro: a resposta não vale.
	Responder(r sessao.Resposta) error
	// Escolhas são as escolhas das flags e das respostas até aqui.
	Escolhas() core.Escolhas
	// SelecaoConfirmada recalcula as perguntas que dependem da seleção,
	// depois de o checklist ser confirmado.
	SelecaoConfirmada()
	// Avisos são os do que a sessão decidiu sem perguntar, desde a última
	// chamada; Impedida diz se a execução não pode seguir.
	Avisos() []runlog.Entry
	Impedida() bool
	// VerificacaoPendente diz se a próxima pergunta espera a verificação
	// das extensões, que Verificar roda (e pode demorar).
	VerificacaoPendente() bool
	Verificar()
	// Repetir é o comando que roda de novo o que não terminou em results,
	// mostrado no resumo ("" = não mostra).
	Repetir(results []engine.Result) string
}

// Config é o que a TUI recebe do main.
type Config struct {
	Sys     *sysinfo.Info
	Version string
	DryRun  bool
	// Sessao guarda a seleção, as perguntas e as escolhas: a TUI só as
	// apresenta.
	Sessao Sessao
	// Start roda a execução dos módulos escolhidos, enviando eventos do
	// engine (e entradas de log) para emit. Bloqueia até terminar.
	Start    func(ctx context.Context, esc core.Escolhas, mods []core.Module, emit func(any))
	LogPaths []string
	// Ctx é o contexto de onde sai o da execução (nil = context.Background):
	// cancelado, a execução para como no Ctrl+C confirmado.
	Ctx context.Context
	// Saiu é fechado quando a interface já saiu (nil = nunca): daí em
	// diante os eventos da execução são descartados em vez de travar o
	// engine num canal que ninguém mais lê.
	Saiu <-chan struct{}
	// UpdateVersion é a release mais nova disponível (vazio = nenhuma).
	// Fora do dry-run, a primeira tela oferece rodar ApplyUpdate; depois de
	// atualizar, mostra RerunCommand e sai. No dry-run, só avisa no topo.
	UpdateVersion string
	ApplyUpdate   func() error
	RerunCommand  string
}

type state int

const (
	stateUser state = iota
	stateAtualizacao
	stateVersao
	stateIdentidade
	stateWallpaper
	stateExtensoes
	stateVerificando
	stateSelect
	stateConfirm
	stateRunning
	stateDone
)

const maxLogLines = 3000

type Model struct {
	cfg   Config
	state state
	w, h  int

	// perg é a pergunta da sessão que a tela atual apresenta.
	perg sessao.Pergunta
	// checklist diz se o checklist já foi confirmado: antes disso, as
	// perguntas que dependem da seleção esperam por ele.
	checklist bool
	// avisos são os avisos das perguntas respondidas sem tela desde a
	// última confirmação do checklist, mostrados na confirmação.
	avisos []runlog.Entry
	// impedida: a sessão não pode seguir (a interface sai ao iniciar).
	impedida bool

	input      textinput.Model
	userErr    string
	userChoice int  // 0 = usuário detectado, 1 = outro
	typing     bool // campo de texto visível

	// Os campos da identidade do Git, o que tem o foco e o erro da
	// resposta.
	gitCampos [2]textinput.Model
	gitFoco   int
	gitErr    string

	wallCursor int
	extCursor  int
	// extMarcadas são as extensões incompatíveis marcadas para instalar
	// mesmo assim.
	extMarcadas []string

	updChoice   int // 0 = atualizar, 1 = ignorar
	atualizando bool
	atualizado  bool
	updErr      string

	versaoChoice int // 0 = sair, 1 = continuar

	cursor int
	status string

	// Execução.
	runMods   []core.Module
	results   []engine.Result
	current   int
	started   time.Time
	elapsed   time.Duration
	events    chan any
	cancel    context.CancelFunc
	cancelAsk bool
	canceling bool
	sinal     bool // a execução foi cancelada por um sinal (SinalMsg)
	logs      []runlog.Entry
	vp        viewport.Model
	follow    bool
	spin      spinner.Model
	bar       progress.Model
	finished  *engine.FinishedEvent
}

// Result devolve o resultado final (nil se o usuário saiu antes de executar).
func (m Model) Result() *engine.FinishedEvent { return m.finished }

// Updated diz se o post-install foi atualizado nesta sessão (é preciso
// executar de novo).
func (m Model) Updated() bool { return m.atualizado }

// User é o usuário alvo escolhido (pela flag ou na tela de usuário).
func (m Model) User() string { return m.cfg.Sessao.Escolhas().User }

func New(cfg Config) Model {
	in := textinput.New()
	in.Placeholder = "nome do usuário"
	in.Prompt = "› "
	in.CharLimit = 64

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = accentStyle

	bar := progress.New(progress.WithGradient("#7C3AED", "#22C55E"), progress.WithoutPercentage())

	m := Model{
		cfg:    cfg,
		input:  in,
		spin:   sp,
		bar:    bar,
		follow: true,
		vp:     viewport.New(80, 10),
	}
	m.avancar()
	return m
}

// avancar vai para a tela da próxima pergunta da sessão. As que dependem
// da seleção (identidade do Git, papel de parede, extensões e confirmação) a sessão só faz
// depois de o checklist ser confirmado. Os avisos do que a sessão decidiu
// sem perguntar ficam para a confirmação; a atualização, sem como
// aplicá-la, é recusada. Sem perguntas, inicia a execução.
func (m *Model) avancar() tea.Cmd {
	for {
		if m.cfg.Sessao.VerificacaoPendente() {
			// A verificação consulta a rede: roda fora do Update, com a
			// tela de espera, e a resposta volta como verificadoMsg.
			m.state = stateVerificando
			s := m.cfg.Sessao
			return func() tea.Msg {
				s.Verificar()
				return verificadoMsg{}
			}
		}
		p, ok := m.cfg.Sessao.Proxima()
		for _, a := range m.cfg.Sessao.Avisos() {
			if a.Level == runlog.Warn || a.Level == runlog.Error {
				m.avisos = append(m.avisos, a)
			}
		}
		if !ok {
			switch {
			case m.cfg.Sessao.Impedida():
				m.impedida = true
				return tea.Quit
			case !m.checklist:
				m.state = stateSelect
				return nil
			case m.countSelected() == 0:
				// A resposta a uma pergunta pode ter desmarcado o último
				// módulo.
				m.state = stateSelect
				m.status = warnStyle.Render("Nenhum módulo selecionado.")
				return nil
			}
			nm, cmd := m.startRun()
			*m = nm.(Model)
			return cmd
		}
		m.perg = p
		if tela, ok := m.tela(p); ok {
			m.state = tela
			return nil
		}
		// A atualização sem como aplicá-la: recusar sempre vale.
		_ = m.cfg.Sessao.Responder(sessao.Resposta{})
	}
}

// tela é a tela que apresenta a pergunta p (ok=false: não há como
// apresentá-la) e a prepara.
func (m *Model) tela(p sessao.Pergunta) (state, bool) {
	switch p.Tipo {
	case sessao.PerguntaAtualizacao:
		return stateAtualizacao, m.cfg.ApplyUpdate != nil
	case sessao.PerguntaVersaoNaoTestada:
		return stateVersao, true
	case sessao.PerguntaUsuario:
		m.typing = p.Usuario.Sugestao == ""
		if m.typing {
			m.input.Focus()
		}
		return stateUser, true
	case sessao.PerguntaIdentidadeGit:
		m.prepararIdentidade(p.IdentidadeGit.Atual)
		return stateIdentidade, true
	case sessao.PerguntaPapelDeParede:
		return stateWallpaper, true
	case sessao.PerguntaExtensoes:
		return stateExtensoes, true
	case sessao.PerguntaConfirmacao:
		return stateConfirm, true
	}
	return 0, false
}

// responder entrega r à sessão e vai para a próxima pergunta.
func (m Model) responder(r sessao.Resposta) (tea.Model, tea.Cmd) {
	// Só as respostas do usuário e da identidade do Git podem ser recusadas,
	// e as telas delas entregam a resposta e mostram o erro.
	_ = m.cfg.Sessao.Responder(r)
	cmd := m.avancar()
	return m, cmd
}

func (m Model) Init() tea.Cmd {
	if m.impedida {
		return tea.Quit
	}
	return tea.Batch(textinput.Blink, m.spin.Tick)
}

type eventsMsg []any
type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// listen espera o próximo evento do engine e já drena os que estiverem na
// fila, para não redesenhar a tela a cada linha de saída do apt.
func listen(ch chan any) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		batch := []any{ev}
		for len(batch) < 500 {
			select {
			case ev, ok := <-ch:
				if !ok {
					return eventsMsg(batch)
				}
				batch = append(batch, ev)
			default:
				return eventsMsg(batch)
			}
		}
		return eventsMsg(batch)
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Descontando o padding aplicado em View.
		m.w, m.h = msg.Width-4, msg.Height-1
		m.resize()
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case progress.FrameMsg:
		pm, cmd := m.bar.Update(msg)
		m.bar = pm.(progress.Model)
		return m, cmd

	case tickMsg:
		if m.state == stateRunning {
			m.elapsed = time.Since(m.started)
			return m, tick()
		}
		return m, nil

	case eventsMsg:
		return m.handleEvents(msg)

	case SinalMsg:
		return m.sinalRecebido()

	case verificadoMsg:
		if m.state != stateVerificando {
			return m, nil
		}
		cmd := m.avancar()
		return m, cmd

	case atualizadoMsg:
		m.atualizando = false
		if msg.err != nil {
			m.updErr = msg.err.Error()
		} else {
			m.atualizado = true
		}
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case stateUser:
			return m.updateUser(msg)
		case stateAtualizacao:
			return m.updateAtualizacao(msg)
		case stateVersao:
			return m.updateVersao(msg)
		case stateIdentidade:
			return m.updateIdentidade(msg)
		case stateWallpaper:
			return m.updateWallpaper(msg)
		case stateExtensoes:
			return m.updateExtensoes(msg)
		case stateVerificando:
			return m.updateVerificando(msg)
		case stateSelect:
			return m.updateSelect(msg)
		case stateConfirm:
			return m.updateConfirm(msg)
		case stateRunning:
			return m.updateRunning(msg)
		case stateDone:
			return m.updateDone(msg)
		}
	}

	switch m.state {
	case stateUser:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	case stateIdentidade:
		return m.digitarIdentidade(msg)
	}
	return m, nil
}

// ---- Tela: usuário ----

// Com um usuário detectado (quem chamou o sudo), a tela oferece ele ou
// "outro usuário"; só em "outro" (ou sem detecção) aparece o campo de texto.

func (m Model) updateUser(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if !m.typing {
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			return m, tea.Quit
		case "up", "k":
			m.userChoice = 0
		case "down", "j":
			m.userChoice = 1
		case "enter", " ":
			if m.userChoice == 1 {
				m.typing = true
				m.input.Focus()
				return m, textinput.Blink
			}
			return m.chooseUser(m.perg.Usuario.Sugestao)
		}
		return m, nil
	}

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		if m.perg.Usuario.Sugestao == "" {
			return m, tea.Quit
		}
		m.typing, m.userErr = false, ""
		m.input.Blur()
		return m, nil
	case "enter":
		nome := strings.TrimSpace(m.input.Value())
		if nome == "" {
			m.userErr = "Digite um nome de usuário."
			return m, nil
		}
		return m.chooseUser(nome)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.userErr = ""
	return m, cmd
}

func (m Model) chooseUser(nome string) (tea.Model, tea.Cmd) {
	if err := m.cfg.Sessao.Responder(sessao.Resposta{Usuario: nome}); err != nil {
		m.userErr = err.Error()
		return m, nil
	}
	m.userErr = ""
	cmd := m.avancar()
	return m, cmd
}

func (m Model) viewUser() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	b.WriteString(boldStyle.Render("Para qual usuário do sistema devo configurar o ambiente?"))
	b.WriteString("\n")
	b.WriteString(subtleStyle.Render("Grupos, shell (Zsh e Oh My Zsh), mise (Node, pnpm, Rust) e Claude Code serão aplicados a este usuário."))
	b.WriteString("\n\n")

	if d := m.perg.Usuario.Sugestao; d != "" {
		opcoes := []struct{ nome, info string }{
			{d, "usuário detectado (quem executou o sudo)"},
			{"Outro usuário…", ""},
		}
		for i, o := range opcoes {
			pointer, radio, nome := "  ", subtleStyle.Render("( )"), o.nome
			if i == m.userChoice {
				pointer, radio, nome = cursorStyle.Render("› "), cursorStyle.Render("(•)"), cursorStyle.Render(o.nome)
			}
			if o.info != "" {
				nome += "  " + subtleStyle.Render(o.info)
			}
			b.WriteString(pointer + radio + " " + nome + "\n")
		}
		b.WriteString("\n")
	}

	if m.typing {
		b.WriteString(m.input.View())
		b.WriteString("\n")
	}
	if m.userErr != "" {
		b.WriteString(errStyle.Render("✗ " + m.userErr))
	}
	b.WriteString("\n\n")
	switch {
	case !m.typing:
		b.WriteString(help("↑/↓", "mover", "enter", "escolher", "esc", "sair"))
	case m.perg.Usuario.Sugestao != "":
		b.WriteString(help("enter", "continuar", "esc", "voltar"))
	default:
		b.WriteString(help("enter", "continuar", "esc", "sair"))
	}
	return b.String()
}

// ---- Tela: seleção de módulos ----

func (m *Model) countSelected() int { return len(m.cfg.Sessao.Selecionados()) }

func (m Model) updateSelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	mods := m.cfg.Sessao.Modulos()
	switch msg.String() {
	case "ctrl+c", "q", "esc":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(mods)-1 {
			m.cursor++
		}
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = len(mods) - 1
	case " ", "x":
		m.status = ""
		id := mods[m.cursor].ID
		if m.cfg.Sessao.Marcado(id) {
			if removed := m.cfg.Sessao.Desmarcar(id); len(removed) > 0 {
				m.status = warnStyle.Render("Também desmarcado (depende deste): " + strings.Join(removed, ", "))
			}
		} else if added := m.cfg.Sessao.Marcar(id); len(added) > 0 {
			m.status = infoStyle.Render("Também marcado (dependência): " + strings.Join(added, ", "))
		}
	case "a":
		if m.countSelected() == len(mods) {
			m.cfg.Sessao.DesmarcarTodos()
		} else {
			m.cfg.Sessao.MarcarTodos()
		}
		m.status = ""
	case "enter":
		if m.countSelected() == 0 {
			m.status = warnStyle.Render("Nenhum módulo selecionado.")
			return m, nil
		}
		m.checklist, m.avisos, m.status = true, nil, ""
		m.cfg.Sessao.SelecaoConfirmada()
		cmd := m.avancar()
		return m, cmd
	}
	return m, nil
}

func (m Model) viewSelect() string {
	mods := m.cfg.Sessao.Modulos()
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	fmt.Fprintf(&b, "%s %s\n\n", boldStyle.Render("Escolha o que deseja executar"),
		subtleStyle.Render(fmt.Sprintf("(%d de %d selecionados)", m.countSelected(), len(mods))))

	detail := m.moduleDetail(mods[m.cursor])
	fixed := lipgloss.Height(m.header()) + 3 + lipgloss.Height(detail) + 3
	rows := max(3, m.h-fixed)
	linhas := linhasSelecao(mods)
	cur := 0
	for j, l := range linhas {
		if l.mod == m.cursor {
			cur = j
		}
	}
	start, end := window(cur, len(linhas), rows)

	for _, l := range linhas[start:end] {
		if l.mod < 0 {
			b.WriteString(accentStyle.Render(l.grupo) + "\n")
			continue
		}
		i := l.mod
		check := subtleStyle.Render("[ ]")
		if m.cfg.Sessao.Marcado(mods[i].ID) {
			check = okStyle.Render("[✓]")
		}
		title := mods[i].Title
		pointer := "  "
		if i == m.cursor {
			pointer = cursorStyle.Render("› ")
			title = cursorStyle.Render(title)
		}
		if _, ok := core.Cuidados[mods[i].ID]; ok {
			title += warnStyle.Render(" ⚠")
		}
		b.WriteString(pointer + check + " " + title + "\n")
	}
	restantes := 0
	for _, l := range linhas[end:] {
		if l.mod >= 0 {
			restantes++
		}
	}
	if restantes > 0 {
		b.WriteString(subtleStyle.Render(fmt.Sprintf("   ↓ mais %d", restantes)) + "\n")
	} else {
		b.WriteString("\n")
	}

	b.WriteString(detail + "\n")
	b.WriteString(lipgloss.NewStyle().Width(max(20, m.w)).Render(m.status) + "\n")
	b.WriteString(help("↑/↓", "mover", "espaço", "marcar", "a", "todos", "enter", "continuar", "q", "sair"))
	return b.String()
}

// linhaSelecao é uma linha do checklist: um módulo (índice em mod) ou o
// cabeçalho de um grupo (mod < 0).
type linhaSelecao struct {
	mod   int
	grupo string
}

// linhasSelecao intercala os módulos com um cabeçalho antes de cada grupo.
func linhasSelecao(mods []core.Module) []linhaSelecao {
	var out []linhaSelecao
	for i, mod := range mods {
		if i == 0 || mod.Grupo != mods[i-1].Grupo {
			out = append(out, linhaSelecao{mod: -1, grupo: mod.Grupo})
		}
		out = append(out, linhaSelecao{mod: i})
	}
	return out
}

func (m Model) moduleDetail(mod core.Module) string {
	width := max(30, min(m.w, 100)-4)
	var lines []string
	lines = append(lines, accentStyle.Render(mod.Title))
	lines = append(lines, lipgloss.NewStyle().Width(width).Render(mod.Desc))
	if motivo, ok := core.Cuidados[mod.ID]; ok {
		lines = append(lines, warnStyle.Width(width).Render("⚠ "+motivo+": fica desmarcado, menos no perfil completo"))
	}

	var reqs, usedBy []string
	for _, d := range mod.Deps {
		for _, o := range m.cfg.Sessao.Modulos() {
			if o.ID == d {
				reqs = append(reqs, o.Title)
			}
		}
	}
	for _, o := range m.cfg.Sessao.Modulos() {
		for _, d := range o.Deps {
			if d == mod.ID {
				usedBy = append(usedBy, o.Title)
			}
		}
	}
	if len(reqs) > 0 {
		lines = append(lines, subtleStyle.Render("Requer: "+strings.Join(reqs, ", ")))
	}
	if len(usedBy) > 0 {
		lines = append(lines, subtleStyle.Render("Necessário para: "+strings.Join(usedBy, ", ")))
	}
	return sectionStyle.Width(width + 2).Render(strings.Join(lines, "\n"))
}

// window devolve o intervalo [start, end) de itens visíveis para manter o
// cursor na tela.
func window(cursor, total, rows int) (int, int) {
	if total <= rows {
		return 0, total
	}
	start := max(0, cursor-rows/2)
	end := start + rows
	if end > total {
		end = total
		start = end - rows
	}
	return start, end
}

// ---- Tela: confirmação ----

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc", "backspace", "n":
		m.state = stateSelect
	case "enter", "s", "y":
		return m.responder(sessao.Resposta{Sim: true})
	}
	return m, nil
}

func (m Model) viewConfirm() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	// A lista é a da pergunta: a final, com as respostas já aplicadas.
	selecionados := m.perg.Confirmacao.Modulos
	fmt.Fprintf(&b, "%s\n\n", boldStyle.Render(fmt.Sprintf("Iniciar a configuração com os %d módulos abaixo?", len(selecionados))))

	var items []string
	for _, mod := range selecionados {
		items = append(items, fmt.Sprintf("%s %s", subtleStyle.Render(fmt.Sprintf("%2d.", len(items)+1)), mod.Title))
	}
	// Em duas colunas quando não cabe na altura da tela.
	rows := max(5, m.h-lipgloss.Height(m.header())-8)
	if len(items) > rows && m.w >= 90 {
		half := (len(items) + 1) / 2
		left := strings.Join(items[:half], "\n")
		right := strings.Join(items[half:], "\n")
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(45).Render(left), right))
	} else {
		b.WriteString(strings.Join(items, "\n"))
	}
	b.WriteString("\n\n")
	esc := m.cfg.Sessao.Escolhas()
	roda := func(id string) bool {
		return slices.ContainsFunc(selecionados, func(mod core.Module) bool { return mod.ID == id })
	}
	if roda(core.IDGit) && !esc.IdentidadeGit.Vazia() {
		b.WriteString(subtleStyle.Render("Identidade do Git: ") + accentStyle.Render(esc.IdentidadeGit.String()) + "\n\n")
	}
	if roda(core.IDPapelDeParede) {
		nome := "não alterar"
		if esc.Wallpaper != "" {
			nome = filepath.Base(esc.Wallpaper)
		}
		b.WriteString(subtleStyle.Render("Papel de parede: ") + accentStyle.Render(nome) + "\n\n")
	}
	if cuidados := CuidadosMarcados(selecionados); len(cuidados) > 0 {
		b.WriteString(warnStyle.Render("⚠ Atenção, estes módulos:") + "\n")
		for _, c := range cuidados {
			b.WriteString(warnStyle.Width(max(20, m.w)).Render("  • "+c) + "\n")
		}
		b.WriteString("\n")
	}
	if roda(core.IDExtensoes) && len(esc.ForcarExtensoes) > 0 {
		b.WriteString(warnStyle.Render("Instalar mesmo sem versão compatível (podem não funcionar): "+strings.Join(esc.ForcarExtensoes, ", ")) + "\n\n")
	}
	for _, a := range append(slices.Clone(m.avisos), m.perg.Avisos...) {
		b.WriteString(renderEntry(a, 0) + "\n")
	}
	if m.cfg.DryRun {
		b.WriteString(warnStyle.Render("Modo dry-run: nada será alterado no sistema, os comandos só serão listados.") + "\n\n")
	}
	b.WriteString(help("enter", "iniciar", "esc", "voltar", "q", "sair"))
	return b.String()
}

// ---- Tela: execução ----

func (m Model) startRun() (tea.Model, tea.Cmd) {
	m.runMods = m.cfg.Sessao.Selecionados()
	m.results = make([]engine.Result, len(m.runMods))
	for i, mod := range m.runMods {
		m.results[i] = engine.Result{Module: mod, Status: engine.Pending}
	}
	m.current = -1
	m.state = stateRunning
	m.started = time.Now()
	m.events = make(chan any, 2048)

	pai := m.cfg.Ctx
	if pai == nil {
		pai = context.Background()
	}
	ctx, cancel := context.WithCancel(pai)
	m.cancel = cancel
	ch, mods, saiu := m.events, m.runMods, m.cfg.Saiu
	esc := m.cfg.Sessao.Escolhas()
	go func() {
		m.cfg.Start(ctx, esc, mods, func(ev any) {
			select {
			case ch <- ev:
			case <-saiu:
			}
		})
		close(ch)
	}()
	m.resize()
	return m, tea.Batch(listen(m.events), tick(), m.spin.Tick)
}

func (m Model) handleEvents(batch eventsMsg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	logChanged := false
	for _, ev := range batch {
		switch ev := ev.(type) {
		case runlog.Entry:
			m.logs = append(m.logs, ev)
			logChanged = true
		case engine.ModuleStartEvent:
			m.current = ev.Index
			m.results[ev.Index].Status = engine.Running
		case engine.ModuleDoneEvent:
			m.results[ev.Index] = ev.Result
			cmds = append(cmds, m.bar.SetPercent(m.progress()))
		case engine.FinishedEvent:
			m.finished = &ev
			m.elapsed = ev.Elapsed
			m.state = stateDone
			if m.sinal {
				cmds = append(cmds, tea.Quit)
			}
		}
	}
	if len(m.logs) > maxLogLines {
		m.logs = m.logs[len(m.logs)-maxLogLines:]
	}
	if logChanged {
		m.refreshLog()
	}
	if m.state == stateRunning {
		cmds = append(cmds, listen(m.events))
	}
	return m, tea.Batch(cmds...)
}

// SinalMsg avisa que o programa recebeu SIGINT, SIGTERM ou SIGHUP (de fora:
// o Ctrl+C na TUI chega como tecla). Durante a execução, cancela como o
// Ctrl+C confirmado e sai quando o engine terminar, para nenhum comando ficar
// rodando sem ninguém esperando por ele; nas demais telas, sai na hora.
type SinalMsg struct{}

func (m Model) sinalRecebido() (tea.Model, tea.Cmd) {
	if m.state != stateRunning {
		return m, tea.Quit
	}
	m.sinal, m.canceling, m.cancelAsk = true, true, false
	m.cancel()
	return m, nil
}

func (m *Model) progress() float64 {
	if len(m.results) == 0 {
		return 0
	}
	done := 0
	for _, r := range m.results {
		if r.Status != engine.Pending && r.Status != engine.Running {
			done++
		}
	}
	return float64(done) / float64(len(m.results))
}

func (m Model) updateRunning(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		if m.canceling {
			return m, nil
		}
		if !m.cancelAsk {
			m.cancelAsk = true
			return m, nil
		}
		m.canceling = true
		m.cancel()
		return m, nil
	case "esc", "n":
		m.cancelAsk = false
		return m, nil
	case "end", "G":
		m.follow = true
		m.vp.GotoBottom()
		return m, nil
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	m.follow = m.vp.AtBottom()
	return m, cmd
}

func (m *Model) listWidth() int {
	return min(40, max(28, m.w/3))
}

func (m *Model) stacked() bool { return m.w < 90 }

func (m *Model) resize() {
	m.bar.Width = max(20, min(m.w-24, 80))
	if m.w == 0 {
		return
	}
	headerH := lipgloss.Height(m.header())
	if m.stacked() {
		m.vp.Width = m.w - 4
		m.vp.Height = max(5, m.h-headerH-13)
	} else {
		m.vp.Width = m.w - m.listWidth() - 4 - 4
		m.vp.Height = max(5, m.h-headerH-5)
	}
	m.refreshLog()
}

func (m *Model) refreshLog() {
	var b strings.Builder
	for i, e := range m.logs {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(renderEntry(e, m.vp.Width))
	}
	m.vp.SetContent(b.String())
	if m.follow {
		m.vp.GotoBottom()
	}
}

func renderEntry(e runlog.Entry, width int) string {
	var line string
	switch e.Level {
	case runlog.Info:
		line = infoStyle.Render("• " + e.Text)
	case runlog.Success:
		line = okStyle.Render("✓ " + e.Text)
	case runlog.Warn:
		line = warnStyle.Render("! " + e.Text)
	case runlog.Error:
		line = errStyle.Render("✗ " + e.Text)
	case runlog.Step:
		line = accentStyle.Render("▶ " + e.Text)
	default:
		line = subtleStyle.Render("  " + e.Text)
	}
	if width > 0 {
		line = ansi.Truncate(line, width, "…")
	}
	return line
}

func statusIcon(s engine.Status, spin string) string {
	switch s {
	case engine.Running:
		return spin
	case engine.Done:
		return okStyle.Render("✓")
	case engine.DoneWithWarnings:
		return warnStyle.Render("!")
	case engine.Failed:
		return errStyle.Render("✗")
	case engine.Skipped:
		return warnStyle.Render("⤼")
	case engine.Canceled:
		return subtleStyle.Render("⊘")
	default:
		return subtleStyle.Render("·")
	}
}

func (m Model) viewRunning() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")

	done := int(m.progress()*float64(len(m.results)) + 0.5)
	fmt.Fprintf(&b, "%s  %s  %s\n\n", m.bar.View(),
		boldStyle.Render(fmt.Sprintf("%d/%d", done, len(m.results))),
		subtleStyle.Render(fmtDuration(m.elapsed)))

	listW := m.listWidth()
	listH := m.vp.Height
	if m.stacked() {
		listW, listH = m.w-4, 6
	}
	start, end := window(max(0, m.current), len(m.results), listH)
	var list []string
	for i := start; i < end; i++ {
		r := m.results[i]
		title := r.Module.Title
		if r.Status == engine.Running {
			title = boldStyle.Render(title)
		} else if r.Status == engine.Pending {
			title = subtleStyle.Render(title)
		}
		list = append(list, ansi.Truncate(statusIcon(r.Status, m.spin.View())+" "+title, listW, "…"))
	}
	listBox := sectionStyle.Width(listW + 2).Height(listH).Render(strings.Join(list, "\n"))
	logBox := sectionStyle.Width(m.vp.Width + 2).Render(m.vp.View())

	if m.stacked() {
		b.WriteString(lipgloss.JoinVertical(lipgloss.Left, listBox, logBox))
	} else {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, listBox, logBox))
	}
	b.WriteString("\n")

	switch {
	case m.canceling:
		b.WriteString(warnStyle.Render("Cancelando... aguardando o comando atual encerrar."))
	case m.cancelAsk:
		b.WriteString(warnStyle.Render("Cancelar a execução? ") + help("ctrl+c", "sim, cancelar", "esc", "continuar"))
	default:
		b.WriteString(help("↑/↓ pgup/pgdn", "rolar saída", "G", "seguir saída", "ctrl+c", "cancelar"))
	}
	return b.String()
}

// ---- Tela: resumo ----

func (m Model) updateDone(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "enter", "esc":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewDone() string {
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")
	repetir := m.cfg.Sessao.Repetir(m.finished.Results)
	// O resumo quebra na largura da tela: as linhas de erro podem ser longas.
	b.WriteString(lipgloss.NewStyle().Width(m.w).Render(Summary(m.finished.Results, m.finished.Elapsed, m.cfg.LogPaths, repetir)))
	b.WriteString("\n\n")
	b.WriteString(help("enter/q", "sair"))
	return b.String()
}

// Summary é o resumo final, usado pela TUI e impresso de novo no terminal
// depois que ela fecha. repetir, se dado, é o comando que roda de novo o que
// não terminou (veja engine.NaoConcluidos).
func Summary(results []engine.Result, elapsed time.Duration, logPaths []string, repetir string) string {
	var b strings.Builder
	counts := map[engine.Status]int{}
	nameW := 0
	for _, r := range results {
		nameW = max(nameW, lipgloss.Width(r.Module.Title))
	}
	for _, r := range results {
		counts[r.Status]++
		line := fmt.Sprintf("%s %-*s", statusIcon(r.Status, "…"), nameW, r.Module.Title)
		if r.Duration > 0 {
			line += subtleStyle.Render("  " + fmtDuration(r.Duration))
		}
		switch {
		case r.Status == engine.DoneWithWarnings:
			line += warnStyle.Render(fmt.Sprintf("  %d aviso(s)", r.Warnings))
		case r.Err != nil && r.Status != engine.Canceled:
			line += errStyle.Render("  " + r.Err.Error())
		}
		b.WriteString(line + "\n")
	}

	ok := counts[engine.Done] + counts[engine.DoneWithWarnings]
	b.WriteString("\n")
	title := okStyle.Bold(true).Render("Concluído")
	switch {
	case counts[engine.Canceled] > 0:
		title = errStyle.Bold(true).Render("Cancelado")
	case counts[engine.Failed] > 0:
		title = errStyle.Bold(true).Render("Concluído com falhas")
	}
	fmt.Fprintf(&b, "%s  %s\n", title, subtleStyle.Render(fmt.Sprintf(
		"%d ok · %d falha(s) · %d pulado(s) · %d cancelado(s) · tempo total %s",
		ok, counts[engine.Failed], counts[engine.Skipped], counts[engine.Canceled], fmtDuration(elapsed))))
	if ok > 0 {
		b.WriteString(infoStyle.Render("Recomenda-se reiniciar a máquina para aplicar as mudanças de grupo e kernel.") + "\n")
	}
	if counts[engine.Failed] > 0 {
		b.WriteString(infoStyle.Render("O motivo de cada falha está no log, logo antes da linha \"falhou\" do módulo.") + "\n")
	}
	if repetir != "" {
		b.WriteString(infoStyle.Render("Para tentar de novo só o que não terminou:") + "\n  " + repetir + "\n")
	}
	for _, p := range logPaths {
		if p != "" {
			b.WriteString(subtleStyle.Render("Log: "+p) + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func fmtDuration(d time.Duration) string {
	d = d.Round(time.Second)
	if d >= time.Hour {
		return fmt.Sprintf("%dh%02dm%02ds", int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// ---- Comum ----

func (m Model) header() string {
	title := titleStyle.Render("POST-INSTALL")
	if m.cfg.Version != "" {
		title += " " + subtleStyle.Render(m.cfg.Version)
	}
	if m.cfg.DryRun {
		title += " " + warnStyle.Bold(true).Render("[dry-run]")
	}
	info := subtleStyle.Render(m.cfg.Sys.Summary())
	if u := m.User(); u != "" {
		info += subtleStyle.Render(" · usuário ") + accentStyle.Render(u)
	}
	out := title + "\n" + info
	if m.cfg.UpdateVersion != "" && m.cfg.DryRun {
		out += "\n" + infoStyle.Render("↑ Nova versão disponível: "+m.cfg.UpdateVersion+" — execute sem --dry-run para atualizar.")
	}
	for _, w := range m.cfg.Sys.Warnings {
		out += "\n" + warnStyle.Width(max(20, m.w)).Render("! "+w)
	}
	return out + "\n"
}

// Tamanho mínimo do terminal para as telas caberem: abaixo dele, as linhas
// quebram e a tela alternativa fica embaralhada.
const (
	larguraMinima = 80
	alturaMinima  = 24
)

func (m Model) View() string {
	if m.w == 0 {
		return ""
	}
	// m.w e m.h já descontam o padding (veja o WindowSizeMsg).
	if larg, alt := m.w+4, m.h+1; larg < larguraMinima || alt < alturaMinima {
		return terminalPequeno(larg, alt, m.state == stateRunning)
	}
	var v string
	switch m.state {
	case stateUser:
		v = m.viewUser()
	case stateAtualizacao:
		v = m.viewAtualizacao()
	case stateVersao:
		v = m.viewVersao()
	case stateIdentidade:
		v = m.viewIdentidade()
	case stateWallpaper:
		v = m.viewWallpaper()
	case stateExtensoes:
		v = m.viewExtensoes()
	case stateVerificando:
		v = m.viewVerificando()
	case stateSelect:
		v = m.viewSelect()
	case stateConfirm:
		v = m.viewConfirm()
	case stateRunning:
		v = m.viewRunning()
	case stateDone:
		v = m.viewDone()
	}
	return lipgloss.NewStyle().Padding(1, 2, 0, 2).Render(v)
}

// terminalPequeno é a tela no lugar das outras quando o terminal é menor que
// o mínimo. A execução, se já começou, continua.
func terminalPequeno(larg, alt int, rodando bool) string {
	msg := fmt.Sprintf("Terminal pequeno (%d×%d): a interface precisa de %d×%d. Aumente a janela ou use --no-tui.", larg, alt, larguraMinima, alturaMinima)
	if rodando {
		msg += " A execução continua."
	}
	return lipgloss.NewStyle().Width(max(10, larg-1)).Render(warnStyle.Render(msg) + "\n" + subtleStyle.Render("ctrl+c: cancelar"))
}

// CuidadosMarcados são as linhas "Título: motivo" dos módulos mods (os
// marcados) que têm cuidado (core.Cuidados), para a confirmação da TUI e
// do modo texto.
func CuidadosMarcados(mods []core.Module) []string {
	var out []string
	for _, mod := range mods {
		if motivo, ok := core.Cuidados[mod.ID]; ok {
			out = append(out, mod.Title+": "+motivo)
		}
	}
	return out
}
