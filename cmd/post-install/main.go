// post-install configura uma workstation Ubuntu, Kubuntu, Fedora (Workstation ou KDE), Linux
// Mint (Cinnamon), Zorin OS (Core), CachyOS (KDE Plasma ou GNOME) ou Arch Linux (GNOME)
// recém-instalada: mirrors,
// atualização, repositórios, Docker/VSCode/PHP/SQL Server, Flatpaks,
// Tailscale, Chrome, Bitwarden, temas, ambiente do usuário, mise (Node, pnpm,
// Rust), Claude Code,
// OpenVPN e virt-manager — com uma TUI para escolher o que rodar.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"github.com/vinicgobbi/post-install/internal/comum/papelparede"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/plain"
	"github.com/vinicgobbi/post-install/internal/plataforma"
	"github.com/vinicgobbi/post-install/internal/previa"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
	"github.com/vinicgobbi/post-install/internal/tui"
	"github.com/vinicgobbi/post-install/internal/update"
)

var stdin = bufio.NewReader(os.Stdin)

// version é definido na compilação (-ldflags "-X main.version=...").
var version = "dev"

type options struct {
	user      string
	modules   string
	skip      string
	perfil    string
	yes       bool
	noTUI     bool
	dryRun    bool
	failFast  bool
	list      bool
	version   bool
	ovpnDir   string
	claudeDir string
	logDir    string
	wallDir   string
	wall      string
	configDir string
	git       core.IdentidadeGit
	// configLegada: a pasta é a GNOME/ das versões até a 4.0.0 (veja
	// pastaConfig).
	configLegada bool
	configDada   bool // a pasta veio de --config-dir (ou --gnome-dir)
	forceExt     string
	noUpdate     bool
	// allowUntested aceita rodar numa versão da distro mais nova que as
	// testadas, sem perguntar.
	allowUntested bool
}

func parseFlags() options {
	var o options
	flag.StringVar(&o.user, "user", "", "usuário do sistema que terá o ambiente configurado")
	flag.StringVar(&o.modules, "modules", "", "IDs dos módulos a selecionar, separados por vírgula (padrão: todos)")
	flag.StringVar(&o.skip, "skip", "", "IDs dos módulos a desmarcar, separados por vírgula")
	flag.StringVar(&o.perfil, "perfil", string(core.PerfilEssencial), "módulos marcados: essencial (sistema, terminal, aplicativos e desktop), dev (mais o desenvolvimento) ou completo (tudo, inclusive rede e os marcados com ⚠); --modules o ignora")
	flag.BoolVar(&o.yes, "yes", false, "não pedir confirmação antes de executar (modo texto)")
	flag.BoolVar(&o.noTUI, "no-tui", false, "usar saída em texto simples em vez da interface interativa")
	flag.BoolVar(&o.dryRun, "dry-run", false, "só mostrar o que seria feito, sem alterar o sistema")
	flag.BoolVar(&o.failFast, "fail-fast", false, "parar tudo no primeiro módulo que falhar")
	flag.BoolVar(&o.list, "list", false, "listar os módulos disponíveis e sair")
	flag.BoolVar(&o.version, "version", false, "mostrar a versão e sair")
	flag.StringVar(&o.ovpnDir, "ovpn-dir", "", "pasta com os arquivos .ovpn a importar (padrão: OVPN/ ao lado do binário)")
	flag.StringVar(&o.claudeDir, "claude-dir", "", "pasta com a configuração do Claude Code a copiar para ~/.claude (padrão: Claude/ ao lado do binário)")
	flag.StringVar(&o.wallDir, "wallpapers-dir", "", "pasta com as imagens de papel de parede (padrão: Wallpapers/ ao lado do binário)")
	flag.StringVar(&o.wall, "wallpaper", "", "papel de parede a aplicar: nome do arquivo em --wallpapers-dir, ou \"none\" para não alterar (padrão: perguntar)")
	flag.StringVar(&o.git.Nome, "git-name", "", "nome dos commits (user.name) a gravar no Git do usuário pelo módulo git_gcm, junto com --git-email (padrão: perguntar)")
	flag.StringVar(&o.git.Email, "git-email", "", "e-mail dos commits (user.email), junto com --git-name")
	flag.StringVar(&o.configDir, "config-dir", "", "pasta com os arquivos de configuração dos desktops: atalhos, extensões, favoritos e pastas do menu, painel do KDE (padrão: Config/ ao lado do binário)")
	flag.StringVar(&o.configDir, "gnome-dir", "", "nome antigo de --config-dir")
	flag.StringVar(&o.forceExt, "force-extensions", "", "extensões do GNOME sem versão compatível a instalar mesmo assim (UUIDs separados por vírgula, ou \"none\"); sem ela, pergunta")
	flag.BoolVar(&o.noUpdate, "no-update-check", false, "não verificar se há uma versão mais nova do post-install")
	flag.BoolVar(&o.allowUntested, "allow-untested-version", false, "aceitar, sem perguntar, rodar numa versão da distribuição mais nova que as testadas (por sua conta e risco)")
	flag.StringVar(&o.logDir, "log-dir", "", "pasta onde os logs da execução são gravados (padrão: logs/ ao lado do binário)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: sudo %s [opções]\n\nOpções:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	// Por padrão, OVPN/, Claude/, Wallpapers/, Config/ e logs/ ficam ao lado do binário (estrutura do
	// pacote .tar.gz da release), para funcionar de qualquer diretório.
	base := exeDir()
	if o.ovpnDir == "" {
		o.ovpnDir = filepath.Join(base, "OVPN")
	}
	if o.claudeDir == "" {
		o.claudeDir = filepath.Join(base, "Claude")
	}
	if o.logDir == "" {
		o.logDir = filepath.Join(base, "logs")
	}
	if o.wallDir == "" {
		o.wallDir = filepath.Join(base, "Wallpapers")
	}
	o.configDada = o.configDir != ""
	o.configDir, o.configLegada = pastaConfig(base, o.configDir, isDir)
	// Absolutos: os scripts como usuário rodam via "su -", que muda o
	// diretório atual para a home dele.
	for _, d := range []*string{&o.ovpnDir, &o.claudeDir, &o.wallDir, &o.configDir, &o.logDir} {
		if abs, err := filepath.Abs(*d); err == nil {
			*d = abs
		}
	}
	return o
}

// pastaConfig escolhe a pasta dos arquivos de configuração dos desktops: a
// dada (--config-dir) ou, por padrão, a Config/ ao lado do binário. Sem a
// Config/ e com a GNOME/ das versões até a 4.0.0, usa a GNOME/ (legada, com
// os nomes antigos): quem atualiza a partir delas recebe o binário novo, mas
// não a pasta nova, que só chega na próxima atualização. Uma pasta dada com
// os arquivos soltos, sem as subpastas, também é a do formato antigo.
func pastaConfig(base, dada string, ehPasta func(string) bool) (string, bool) {
	if dada != "" {
		novo := false
		for _, sub := range []string{"comum", "gnome", "cinnamon", "kde"} {
			novo = novo || ehPasta(filepath.Join(dada, sub))
		}
		return dada, !novo && ehPasta(dada)
	}
	if config := filepath.Join(base, "Config"); ehPasta(config) {
		return config, false
	}
	if antiga := filepath.Join(base, "GNOME"); ehPasta(antiga) {
		return antiga, true
	}
	return filepath.Join(base, "Config"), false
}

// resolveWallpaper converte o valor de --wallpaper no caminho da imagem.
// Devolve ok=false quando a flag não foi usada (é preciso perguntar).
func resolveWallpaper(walls []string, name string) (path string, ok bool, err error) {
	switch name {
	case "":
		return "", false, nil
	case "none":
		return "", true, nil
	}
	for _, w := range walls {
		if filepath.Base(w) == name {
			return w, true, nil
		}
	}
	return "", false, fmt.Errorf("papel de parede %q não encontrado na pasta de papéis de parede", name)
}

// exePath devolve o caminho real do executável (sem links simbólicos).
func exePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// exeDir devolve a pasta do executável (ou o diretório atual, se não der
// para descobrir).
func exeDir() string {
	if exe, err := exePath(); err == nil {
		return filepath.Dir(exe)
	}
	return "."
}

// verificarAtualizacao consulta a última release (com prazo curto, para não
// atrasar o início sem rede). Falhas só viram aviso.
func verificarAtualizacao(out *plain.Printer) *update.Release {
	if version == "dev" {
		return nil
	}
	out.Info("Verificando se há versão nova do post-install...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rel, err := update.Check(ctx, version)
	if err != nil {
		out.Warn("Não foi possível verificar se há versão nova: %v", err)
		return nil
	}
	return rel
}

// flagDada diz se a flag nome veio na linha de comando.
func flagDada(nome string) bool {
	dada := false
	flag.Visit(func(f *flag.Flag) { dada = dada || f.Name == nome })
	return dada
}

// usarCor diz se o modo texto usa cores: só num terminal e sem o NO_COLOR
// (https://no-color.org: qualquer valor não vazio desliga). A TUI e o resumo
// já o respeitam pelo lipgloss.
func usarCor(terminal bool, noColor string) bool {
	return terminal && noColor == ""
}

func main() {
	os.Exit(run())
}

func run() int {
	o := parseFlags()

	if o.version {
		fmt.Println("post-install", version)
		return 0
	}
	if o.list {
		// Os módulos da distribuição atual; fora de um sistema suportado,
		// todos (os do Ubuntu).
		all := plataforma.Todos()
		if sys, err := sysinfo.Detect(); err == nil {
			if ms, err := plataforma.Modulos(sys); err == nil {
				all = ms
			}
		}
		for i, m := range all {
			if i == 0 || m.Grupo != all[i-1].Grupo {
				if i > 0 {
					fmt.Println()
				}
				fmt.Println(m.Grupo + ":")
			}
			deps := ""
			if len(m.Deps) > 0 {
				deps = " (requer: " + strings.Join(m.Deps, ", ") + ")"
			}
			fmt.Printf("  %-20s %s%s\n", m.ID, m.Title, deps)
		}
		return 0
	}

	out := &plain.Printer{W: os.Stdout, Color: usarCor(term.IsTerminal(int(os.Stdout.Fd())), os.Getenv("NO_COLOR"))}
	fail := func(format string, a ...any) int {
		out.Handle(runlog.Entry{Level: runlog.Error, Text: fmt.Sprintf(format, a...)})
		return 1
	}

	if os.Geteuid() != 0 && !o.dryRun {
		return fail("Execute como root: sudo %s (ou use --dry-run para só simular).", os.Args[0])
	}

	sys, err := sysinfo.Detect()
	if err != nil {
		return fail("%v", err)
	}

	distro, err := plataforma.Para(sys)
	if err != nil {
		return fail("%v", err)
	}
	perfil, err := core.LerPerfil(o.perfil)
	if err != nil {
		return fail("%v", err)
	}
	exe, err := exePath()
	if err != nil {
		exe = os.Args[0]
	}
	var conhecidos []string
	for _, m := range plataforma.Todos() {
		conhecidos = append(conhecidos, m.ID)
	}
	modulos := distro.ModulosPara(sys)
	inicial, avisos, err := sessao.SelecionarInicial(modulos, conhecidos, sessao.SelecaoInicial{
		Perfil:     perfil,
		PerfilDado: flagDada("perfil"),
		Modulos:    o.modules,
		Pular:      o.skip,
	})
	for _, a := range avisos {
		out.Warn("%s", a)
	}
	if err != nil {
		return fail("%v", err)
	}

	// Espaço em disco e rede: os avisos aparecem com os do sistema (no
	// cabeçalho da TUI e antes da confirmação no modo texto). Sem o espaço
	// mínimo, a execução não começa; no dry-run, que não grava nada, só avisa.
	previos, err := previa.Verificar(previa.Real(), previa.Dirs(sys))
	if err != nil {
		if !o.dryRun {
			return fail("Pouco espaço em disco: %v", err)
		}
		previos = append(previos, "Pouco espaço em disco: "+err.Error())
	}
	sys.Warnings = append(sys.Warnings, previos...)
	switch {
	case o.configLegada && o.configDada:
		sys.Warnings = append(sys.Warnings, "A pasta "+o.configDir+" está no formato antigo, com os arquivos soltos: os nomes antigos continuam valendo, mas o formato novo os separa em comum/, gnome/, cinnamon/ e kde/ (veja o README).")
	case o.configLegada:
		sys.Warnings = append(sys.Warnings, "Usando os arquivos de configuração da pasta GNOME/ antiga ("+o.configDir+"); a pasta Config/ chega na próxima atualização do post-install.")
	}

	if o.user != "" {
		if err := sessao.ConferirUsuario(nil, o.user); err != nil {
			return fail("%v", err)
		}
	}

	if err := o.git.Conferir(); err != nil {
		return fail("--git-name e --git-email: %v", err)
	}

	log, err := runlog.New(o.logDir, "setup")
	if err != nil {
		return fail("%v", err)
	}
	defer log.Close()

	workDir, err := os.MkdirTemp("", "post-install-")
	if err != nil {
		return fail("%v", err)
	}
	defer os.RemoveAll(workDir)
	// Legível por todos: o apt instala os .deb baixados aqui como o usuário _apt.
	os.Chmod(workDir, 0o755)

	interactive := !o.noTUI && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	pr := sessao.Preparo{
		Interativo: term.IsTerminal(int(os.Stdin.Fd())),
		// O --yes é do modo texto: a TUI sempre oferece a atualização e
		// pede a confirmação.
		SemConfirmacao: o.yes && !interactive,
		VersaoAceita:   o.allowUntested,
		Versao:         version,
		Usuario:        o.user,
		IdentidadeGit:  o.git,
		PapeisDeParede: papelparede.Listar(o.wallDir),
	}
	var upd *update.Release // versão nova disponível (nil = nenhuma)
	if !o.noUpdate {
		upd = verificarAtualizacao(out)
	}
	if upd != nil {
		pr.NovaVersao = upd.Tag
	}
	pr.PapelDeParede, pr.PapelDeParedeDado, err = resolveWallpaper(pr.PapeisDeParede, o.wall)
	if err != nil {
		return fail("%v", err)
	}
	if o.forceExt != "" {
		pr.ExtensoesDadas = true
		if o.forceExt != "none" {
			pr.ForcarExtensoes = splitList(o.forceExt)
		}
	}
	s := sessao.Nova(sessao.Config{
		Sys:                sys,
		Distro:             distro,
		Log:                log,
		DryRun:             o.dryRun,
		WorkDir:            workDir,
		OVPNDir:            o.ovpnDir,
		ClaudeDir:          o.claudeDir,
		ConfigDir:          o.configDir,
		ConfigLegada:       o.configLegada,
		FailFast:           o.failFast,
		Modulos:            modulos,
		Inicial:            inicial,
		Preparo:            pr,
		VerificarExtensoes: plataforma.VerificarExtensoes(sys, core.CaminhoConfig(o.configDir, o.configLegada, core.ArqExtensoes)),
		Executavel:         exe,
		Argumentos:         os.Args[1:],
	})
	start := func(ctx context.Context, esc core.Escolhas, mods []core.Module, emit func(any)) []engine.Result {
		log.SetSink(func(e runlog.Entry) { emit(e) })
		log.Infof("Sistema detectado: %s", sys.Summary())
		if sys.NaoTestada {
			log.Warnf("Versão não testada (testadas: %s): execução aceita por conta e risco do usuário.", strings.Join(sys.Testadas, ", "))
		}
		log.Infof("Configuração será aplicada para: %s", esc.User)
		if log.CleanPath != "" {
			log.Infof("Log desta execução: %s", log.CleanPath)
			if !o.dryRun {
				if err := chownLogs(log, esc.User); err != nil {
					log.Warnf("Não foi possível passar os logs para %s: %v", esc.User, err)
				}
			}
		}
		return s.Executar(ctx, esc, mods, emit)
	}

	if interactive {
		return runTUI(o, sys, s, upd, log, start)
	}
	return runPlain(sys, s, upd, out, start)
}

type startFunc func(ctx context.Context, esc core.Escolhas, mods []core.Module, emit func(any)) []engine.Result

func runTUI(o options, sys *sysinfo.Info, s *sessao.Sessao, upd *update.Release, log *runlog.Logger, start startFunc) int {
	cfg := tui.Config{
		Sys:      sys,
		Version:  version,
		DryRun:   o.dryRun,
		Sessao:   s,
		LogPaths: []string{log.CleanPath, log.RawPath},
	}
	// Com o handler do Bubble Tea, o SIGTERM encerrava a interface e o
	// programa saía com o engine no meio de um comando, cujos filhos (em
	// grupo de processos próprio) ficavam órfãos; o SIGHUP (terminal
	// fechado) nem era tratado. Aqui os três cancelam a execução e o
	// programa espera o engine terminar antes de sair.
	sinal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	ctx, cancelar := context.WithCancel(sinal)
	defer cancelar()
	cfg.Ctx = ctx
	saiu := make(chan struct{})
	cfg.Saiu = saiu
	var g guarda
	var resultados []engine.Result
	var fim engine.FinishedEvent
	cfg.Start = func(ctx context.Context, esc core.Escolhas, mods []core.Module, emit func(any)) {
		g.rodar(func() {
			resultados = start(ctx, esc, mods, func(ev any) {
				if f, ok := ev.(engine.FinishedEvent); ok {
					fim = f
				}
				emit(ev)
			})
		})
	}
	var rerun string
	if exe, err := exePath(); err == nil && upd != nil {
		rerun = s.Reexecucao()
		cfg.UpdateVersion = upd.Tag
		cfg.RerunCommand = rerun
		cfg.ApplyUpdate = func() error { return update.Apply(context.Background(), upd, exe) }
	}
	prog := tea.NewProgram(tui.New(cfg), tea.WithAltScreen(), tea.WithoutSignalHandler())
	go func() {
		<-sinal.Done()
		prog.Send(tui.SinalMsg{})
	}()
	final, err := prog.Run()
	close(saiu)
	// A interface pode sair antes do engine (erro no terminal, por
	// exemplo): cancela e espera, para não deixar comandos órfãos.
	if g.encerrar(cancelar) {
		log.Warnf("A interface encerrou antes da execução: os módulos que faltavam foram cancelados.")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro na interface:", err)
		if resultados != nil {
			fmt.Println(tui.Summary(resultados, fim.Elapsed, []string{log.CleanPath, log.RawPath}, s.Repetir(resultados)))
		}
		return 1
	}
	if final.(tui.Model).Updated() {
		fmt.Printf("post-install atualizado para %s. Execute de novo para usar a versão nova:\n  %s\n", upd.Tag, rerun)
		return 0
	}
	if resultados == nil {
		if sinal.Err() != nil {
			fmt.Println("Interrompido por sinal antes de executar.")
			return 130
		}
		fmt.Println("Nenhum módulo executado.")
		return 0
	}
	// A TUI roda em tela alternativa; reimprime o resumo para ficar no
	// histórico do terminal.
	fmt.Println(tui.Summary(resultados, fim.Elapsed, []string{log.CleanPath, log.RawPath}, s.Repetir(resultados)))
	return exitCode(resultados)
}

// guarda acompanha a execução que a TUI dispara numa goroutine, para o main
// esperar por ela antes de sair.
type guarda struct {
	mu      sync.Mutex
	fechada bool
	rodando chan struct{}
}

// rodar executa f, a não ser que encerrar já tenha sido chamado (a interface
// saiu antes de a goroutine começar).
func (g *guarda) rodar(f func()) {
	g.mu.Lock()
	if g.fechada {
		g.mu.Unlock()
		return
	}
	g.rodando = make(chan struct{})
	ch := g.rodando
	g.mu.Unlock()
	defer close(ch)
	f()
}

// encerrar impede novas execuções e, se houver uma em andamento, chama
// cancelar e espera ela terminar. Devolve se precisou esperar.
func (g *guarda) encerrar(cancelar func()) bool {
	g.mu.Lock()
	g.fechada = true
	ch := g.rodando
	g.mu.Unlock()
	if ch == nil {
		return false
	}
	select {
	case <-ch:
		return false
	default:
	}
	cancelar()
	<-ch
	return true
}

// runPlain é o modo texto: mostra as perguntas que a sessão diz faltar,
// entrega as respostas e imprime a execução.
func runPlain(sys *sysinfo.Info, s *sessao.Sessao, upd *update.Release, out *plain.Printer, start startFunc) int {
	out.Info("Sistema detectado: %s", sys.Summary())
	for _, w := range sys.Warnings {
		out.Warn("%s", w)
	}

	// Sem checklist, a seleção é a inicial.
	s.SelecaoConfirmada()
	confirmou := false
	for {
		p, ok := s.Proxima()
		for _, a := range s.Avisos() {
			out.Handle(a)
		}
		if !ok {
			break
		}
		for _, a := range p.Avisos {
			out.Handle(a)
		}
		if p.Tipo == sessao.PerguntaConfirmacao {
			mostrarSelecionados(out, p.Confirmacao.Modulos)
			confirmou = true
		}
		if code, sair := perguntarTexto(out, s, p, upd); sair {
			return code
		}
	}
	if s.Impedida() {
		return 1
	}
	if !confirmou {
		// A sessão seguiu sem pedir a confirmação: mostra o que vai rodar.
		mostrarSelecionados(out, s.Selecionados())
		if len(s.Selecionados()) == 0 {
			return 0
		}
	}

	esc := s.Escolhas()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	var elapsed engine.FinishedEvent
	results := start(ctx, esc, s.Selecionados(), func(ev any) {
		if f, ok := ev.(engine.FinishedEvent); ok {
			elapsed = f
		}
		out.Handle(ev)
	})
	fmt.Println()
	fmt.Println(tui.Summary(results, elapsed.Elapsed, nil, s.Repetir(results)))
	return exitCode(results)
}

// fail imprime o erro e devolve o código de saída 1.
func fail(out *plain.Printer, format string, a ...any) int {
	out.Handle(runlog.Entry{Level: runlog.Error, Text: fmt.Sprintf(format, a...)})
	return 1
}

// mostrarSelecionados imprime os módulos que vão rodar, com os cuidados.
func mostrarSelecionados(out *plain.Printer, mods []core.Module) {
	if len(mods) == 0 {
		out.Warn("Nenhum módulo selecionado. Nada a fazer.")
		return
	}
	out.Info("Módulos selecionados:")
	for _, m := range mods {
		linha := "  - " + m.Title
		if _, ok := core.Cuidados[m.ID]; ok {
			linha += " ⚠"
		}
		fmt.Fprintln(out.W, linha)
	}
	if cuidados := tui.CuidadosMarcados(mods); len(cuidados) > 0 {
		out.Warn("Atenção, estes módulos:")
		for _, c := range cuidados {
			fmt.Fprintln(out.W, "  • "+c)
		}
	}
}

// perguntarTexto faz a pergunta p no terminal e entrega a resposta à
// sessão. Devolve sair=true quando a execução deve parar (cancelada,
// atualizada ou com falha), com o código de saída.
func perguntarTexto(out *plain.Printer, s *sessao.Sessao, p sessao.Pergunta, upd *update.Release) (code int, sair bool) {
	var r sessao.Resposta
	switch p.Tipo {
	case sessao.PerguntaAtualizacao:
		if confirmDefaultYes(p.Atualizacao.Novidade + " Atualizar agora (depois é preciso executar de novo)?") {
			return aplicarAtualizacao(out, s, upd), true
		}
	case sessao.PerguntaVersaoNaoTestada, sessao.PerguntaConfirmacao:
		pergunta := "Continuar mesmo assim, aceitando os riscos?"
		if p.Tipo == sessao.PerguntaConfirmacao {
			pergunta = fmt.Sprintf("Iniciar a configuração com os %d módulos acima?", len(p.Confirmacao.Modulos))
		}
		if !confirm(pergunta) {
			out.Warn("Operação cancelada pelo usuário.")
			return 0, true
		}
		r.Sim = true
	case sessao.PerguntaUsuario:
		// promptUser já entrega o nome à sessão, que o valida.
		if _, ok := promptUser(out, p.Usuario.Sugestao, func(u string) error { return s.Responder(sessao.Resposta{Usuario: u}) }); !ok {
			return fail(out, "Entrada encerrada sem um usuário: nada foi alterado."), true
		}
		return 0, false
	case sessao.PerguntaIdentidadeGit:
		// promptIdentidadeGit já entrega a resposta à sessão, que a valida.
		promptIdentidadeGit(out, p.IdentidadeGit.Atual, func(id core.IdentidadeGit) error {
			return s.Responder(sessao.Resposta{IdentidadeGit: id})
		})
		return 0, false
	case sessao.PerguntaPapelDeParede:
		r.PapelDeParede = promptWallpaper(out, p.PapelDeParede.Imagens)
	case sessao.PerguntaExtensoes:
		for _, e := range p.Extensoes.Incompativeis {
			if confirm(fmt.Sprintf("Instalar %s mesmo assim (suporta até o GNOME %s; pode não funcionar corretamente)?", e.UUID, e.MaiorShell)) {
				r.Extensoes = append(r.Extensoes, e.UUID)
			}
		}
	}
	// Só as respostas do usuário e da identidade do Git podem ser recusadas,
	// e elas já foram entregues acima; uma recusa aqui é um erro do programa, que não deve seguir.
	if err := s.Responder(r); err != nil {
		return fail(out, "%v", err), true
	}
	return 0, false
}

// aplicarAtualizacao baixa a versão nova sobre o executável e mostra como
// executar de novo. Devolve o código de saída.
func aplicarAtualizacao(out *plain.Printer, s *sessao.Sessao, rel *update.Release) int {
	exe, err := exePath()
	if err != nil {
		return fail(out, "Falha ao localizar o executável: %v", err)
	}
	out.Info("Baixando e conferindo %s...", rel.Tag)
	if err := update.Apply(context.Background(), rel, exe); err != nil {
		return fail(out, "Falha ao atualizar: %v", err)
	}
	out.Handle(runlog.Entry{Level: runlog.Success, Text: fmt.Sprintf("post-install atualizado para %s. Execute de novo para usar a versão nova:", rel.Tag)})
	fmt.Fprintln(out.W, "  "+s.Reexecucao())
	return 0
}

func exitCode(results []engine.Result) int {
	code := 0
	for _, r := range results {
		switch r.Status {
		case engine.Canceled:
			return 130
		case engine.Failed:
			code = 1
		}
	}
	return code
}

// chownLogs passa os logs desta execução para o usuário alvo.
func chownLogs(log *runlog.Logger, user string) error {
	ids := make([]int, 2)
	for i, flag := range []string{"-u", "-g"} {
		out, err := exec.Command("id", flag, "--", user).Output()
		if err != nil {
			return err
		}
		if ids[i], err = strconv.Atoi(strings.TrimSpace(string(out))); err != nil {
			return err
		}
	}
	return log.Chown(ids[0], ids[1])
}

// promptUser pergunta o usuário alvo e o entrega a responder, até ele
// aceitar; ok é falso se a entrada acabar (Ctrl+D) antes de um nome válido.
// Quem chama sai pelo return, para os defer (o WorkDir e os logs) rodarem.
func promptUser(out *plain.Printer, detected string, responder func(string) error) (user string, ok bool) {
	if detected != "" && confirmDefaultYes(fmt.Sprintf("Configurar o ambiente para o usuário '%s' (quem executou o sudo)?", detected)) && responder(detected) == nil {
		return detected, true
	}
	for {
		fmt.Fprint(out.W, "[?] Para qual usuário do sistema devo configurar o ambiente? ")
		line, err := stdin.ReadString('\n')
		if err != nil {
			fmt.Fprintln(out.W)
			return "", false
		}
		name := strings.TrimSpace(line)
		if name == "" {
			out.Warn("Digite um nome de usuário.")
			continue
		}
		if err := responder(name); err != nil {
			out.Warn("%v. Tente novamente.", err)
			continue
		}
		return name, true
	}
}

// promptIdentidadeGit pergunta o nome e o e-mail dos commits e os entrega a
// responder, até ele aceitar. Enter mantém o valor atual; sem um nome (ou
// com o fim da entrada), a identidade não é alterada.
func promptIdentidadeGit(out *plain.Printer, atual core.IdentidadeGit, responder func(core.IdentidadeGit) error) {
	ler := func(rotulo, atual string) (string, bool) {
		if atual != "" {
			rotulo += " [" + atual + "]"
		}
		fmt.Fprintf(out.W, "[?] %s: ", rotulo)
		line, err := stdin.ReadString('\n')
		if err != nil {
			fmt.Fprintln(out.W)
			return "", false
		}
		if v := strings.TrimSpace(line); v != "" {
			return v, true
		}
		return atual, true
	}
	for {
		var id core.IdentidadeGit
		var ok bool
		rotulo := "Nome para os commits do Git"
		if atual.Nome == "" {
			rotulo += " (Enter para não configurar)"
		}
		if id.Nome, ok = ler(rotulo, atual.Nome); ok && id.Nome != "" {
			id.Email, ok = ler("E-mail para os commits do Git", atual.Email)
		}
		if !ok {
			id = core.IdentidadeGit{}
		}
		err := responder(id)
		if err == nil {
			return
		}
		out.Warn("%v. Tente novamente.", err)
	}
}

func splitList(s string) []string {
	var out []string
	for _, it := range strings.Split(s, ",") {
		if it = strings.TrimSpace(it); it != "" {
			out = append(out, it)
		}
	}
	return out
}

// promptWallpaper pergunta qual papel de parede aplicar (modo texto).
func promptWallpaper(out *plain.Printer, walls []string) string {
	fmt.Fprintln(out.W, "[?] Qual papel de parede deseja aplicar?")
	for i, w := range walls {
		fmt.Fprintf(out.W, "  %d) %s\n", i+1, filepath.Base(w))
	}
	fmt.Fprintln(out.W, "  0) Não alterar o papel de parede")
	for {
		fmt.Fprint(out.W, "[?] Número: ")
		line, err := stdin.ReadString('\n')
		if err != nil {
			return ""
		}
		var n int
		if _, err := fmt.Sscanf(strings.TrimSpace(line), "%d", &n); err == nil && n >= 0 && n <= len(walls) {
			if n == 0 {
				return ""
			}
			return walls[n-1]
		}
		out.Warn("Opção inválida.")
	}
}

// confirmDefaultYes é como confirm, mas Enter vazio conta como "sim".
func confirmDefaultYes(question string) bool {
	fmt.Printf("[?] %s [S/n]: ", question)
	line, _ := stdin.ReadString('\n')
	switch strings.TrimSpace(strings.ToLower(line)) {
	case "", "s", "y", "sim", "yes":
		return true
	}
	return false
}

func confirm(question string) bool {
	fmt.Printf("[?] %s [s/N]: ", question)
	line, _ := stdin.ReadString('\n')
	switch strings.TrimSpace(strings.ToLower(line)) {
	case "s", "y", "sim", "yes":
		return true
	}
	return false
}

// isDir diz se p é uma pasta (seguindo links, como o resto do pacote).
func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
