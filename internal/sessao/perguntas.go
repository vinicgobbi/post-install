package sessao

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// TipoPergunta diz o que uma pergunta decide.
type TipoPergunta int

// As perguntas, na ordem em que a sessão as faz.
const (
	// PerguntaAtualizacao oferece a versão nova do post-install.
	PerguntaAtualizacao TipoPergunta = iota + 1
	// PerguntaVersaoNaoTestada pede para seguir numa versão da
	// distribuição mais nova que as testadas.
	PerguntaVersaoNaoTestada
	// PerguntaUsuario pede o usuário que terá o ambiente configurado.
	PerguntaUsuario
	// PerguntaPapelDeParede pede o papel de parede a aplicar.
	PerguntaPapelDeParede
	// PerguntaExtensoes pede quais extensões incompatíveis instalar mesmo
	// assim.
	PerguntaExtensoes
	// PerguntaConfirmacao pede para iniciar a execução.
	PerguntaConfirmacao
)

// Extensao é uma extensão do GNOME sem versão compatível com o GNOME Shell
// da máquina, como a pergunta de extensões a mostra.
type Extensao = core.ExtensaoIncompativel

// Preparo é o que o main só levanta depois da seleção inicial: o log, o
// diretório de trabalho e o que decide as perguntas (as respostas vindas
// por flag e o que foi consultado antes da interface).
type Preparo struct {
	// Log recebe as mensagens da execução.
	Log *runlog.Logger
	// WorkDir é o diretório temporário desta execução.
	WorkDir string
	// Interativo diz se há terminal para perguntar.
	Interativo bool
	// Sim é o --yes: não pede a confirmação final.
	Sim bool
	// VersaoAceita é o --allow-untested-version.
	VersaoAceita bool
	// Versao é a versão do post-install em execução.
	Versao string
	// NovaVersao é a versão nova disponível ("" = nenhuma).
	NovaVersao string
	// Usuario é o --user, já validado ("" = perguntar).
	Usuario string
	// Wallpapers são as imagens disponíveis para o papel de parede.
	Wallpapers []string
	// Wallpaper é o papel de parede do --wallpaper ("" = não alterar).
	Wallpaper string
	// WallpaperDado diz se o --wallpaper veio.
	WallpaperDado bool
	// ForcarExtensoes são as extensões do --force-extensions.
	ForcarExtensoes []string
	// ExtensoesDadas diz se o --force-extensions veio.
	ExtensoesDadas bool
}

// Pergunta é uma pergunta que falta fazer antes da execução, com o que é
// preciso para apresentá-la.
type Pergunta struct {
	// Tipo diz o que a pergunta decide.
	Tipo TipoPergunta
	// Avisos são mostrados antes da pergunta (ou no lugar dela).
	Avisos []runlog.Entry
	// Perguntar diz se a pergunta deve ser feita. Falso: não há terminal
	// ou uma flag já decidiu, e a sessão segue com o padrão ao receber
	// qualquer resposta.
	Perguntar bool
	// Impede diz que a execução não pode seguir sem a resposta, e não há
	// como pedi-la: os avisos explicam o motivo.
	Impede bool
	// NovaVersao é a versão oferecida (PerguntaAtualizacao).
	NovaVersao string
	// Sugestao é o usuário detectado ("" = nenhum; PerguntaUsuario).
	Sugestao string
	// Wallpapers são as imagens a escolher (PerguntaPapelDeParede).
	Wallpapers []string
	// Shell é a versão do GNOME Shell da máquina (PerguntaExtensoes).
	Shell string
	// Extensoes são as extensões incompatíveis (PerguntaExtensoes).
	Extensoes []Extensao
	// Modulos são os módulos que vão rodar (PerguntaConfirmacao).
	Modulos []core.Module
}

// Resposta é a resposta a uma pergunta; cada tipo usa só o seu campo.
type Resposta struct {
	// Sim aceita a atualização, a versão não testada ou a confirmação. A
	// sessão não guarda a recusa: quem pergunta não segue para a execução
	// (e, ao aceitar a atualização, a aplica e encerra).
	Sim bool
	// Usuario é o usuário escolhido.
	Usuario string
	// Wallpaper é a imagem escolhida ("" = não alterar, o que desmarca o
	// módulo de papel de parede).
	Wallpaper string
	// Extensoes são os UUIDs das extensões a instalar mesmo assim.
	Extensoes []string
}

// Proxima devolve a próxima pergunta pendente, calculada a partir da
// seleção atual e do preparo; ok=false: não falta nenhuma. Chamá-la de
// novo sem responder devolve a mesma pergunta.
func (s *Sessao) Proxima() (p Pergunta, ok bool) {
	if s.pendente == nil {
		s.pendente, _ = s.calcular(true)
	}
	if s.pendente == nil {
		return Pergunta{}, false
	}
	return *s.pendente, true
}

// Responder aplica r à pergunta devolvida por Proxima. Erro: a resposta
// não vale (a pergunta continua pendente).
func (s *Sessao) Responder(r Resposta) error {
	p, ok := s.Proxima()
	if !ok {
		return nil
	}
	if p.Perguntar {
		switch p.Tipo {
		case PerguntaUsuario:
			if err := conferirUsuario(s.consultas(), r.Usuario); err != nil {
				return err
			}
			s.esc.User = r.Usuario
		case PerguntaPapelDeParede:
			s.esc.Wallpaper = r.Wallpaper
			if r.Wallpaper == "" {
				s.Desmarcar("papel_parede")
			}
		case PerguntaExtensoes:
			s.esc.ForcarExtensoes = append(s.esc.ForcarExtensoes, r.Extensoes...)
		}
	}
	s.feitas[p.Tipo] = true
	s.pendente = nil
	return nil
}

// SelecaoConfirmada avisa que a seleção foi confirmada (de novo) no
// checklist: as perguntas que dependem dela (papel de parede, extensões e
// confirmação) voltam a ser calculadas, e as respostas anteriores a elas são
// esquecidas. A verificação das extensões não se repete.
func (s *Sessao) SelecaoConfirmada() {
	for _, tipo := range []TipoPergunta{PerguntaPapelDeParede, PerguntaExtensoes, PerguntaConfirmacao} {
		delete(s.feitas, tipo)
	}
	s.pendente = nil
	s.esc.Wallpaper = s.preparo.Wallpaper
	s.esc.ForcarExtensoes = slices.Clone(s.preparo.ForcarExtensoes)
}

// Escolhas são as escolhas da sessão até aqui: as das flags e as das
// respostas.
func (s *Sessao) Escolhas() core.Escolhas { return s.esc }

// VerificacaoPendente diz se a próxima pergunta depende da verificação das
// extensões, que ainda não rodou: Proxima a rodaria antes de voltar. Quem não
// pode esperar por ela (a TUI) chama Verificar fora do seu laço e só então
// Proxima.
func (s *Sessao) VerificacaoPendente() bool {
	if s.pendente != nil {
		return false
	}
	var precisa bool
	s.pendente, precisa = s.calcular(false)
	return precisa
}

// VerificandoExtensoes é o aviso de que a verificação das extensões está
// rodando.
const VerificandoExtensoes = "Verificando a compatibilidade das extensões do GNOME..."

// Verificar roda a verificação das extensões, se ela for necessária e ainda
// não tiver rodado. Pode demorar (consulta a rede).
func (s *Sessao) Verificar() { s.ExtensoesIncompativeis() }

// calcular monta a próxima pergunta que falta (nil = nenhuma). Sem
// verificar, para antes de rodar a verificação das extensões e devolve
// precisa=true se ela é necessária para a próxima pergunta.
func (s *Sessao) calcular(verificar bool) (p *Pergunta, precisa bool) {
	pr := s.preparo
	for _, tipo := range []TipoPergunta{PerguntaAtualizacao, PerguntaVersaoNaoTestada, PerguntaUsuario, PerguntaPapelDeParede, PerguntaExtensoes, PerguntaConfirmacao} {
		if s.feitas[tipo] {
			continue
		}
		switch tipo {
		case PerguntaAtualizacao:
			if pr.NovaVersao == "" {
				continue
			}
			p := &Pergunta{Tipo: tipo, NovaVersao: pr.NovaVersao}
			novidade := fmt.Sprintf("Nova versão disponível: %s (você está na %s).", pr.NovaVersao, pr.Versao)
			switch {
			case s.cfg.DryRun:
				p.Avisos = avisos(runlog.Info, novidade+" Execute sem --dry-run para atualizar.")
			case !pr.Interativo || pr.Sim:
				p.Avisos = avisos(runlog.Warn, novidade+" Execute de forma interativa para atualizar.")
			default:
				p.Perguntar = true
			}
			return p, false
		case PerguntaVersaoNaoTestada:
			// O aviso em si sai com os demais de Sys.Warnings; no dry-run,
			// que não altera nada, não pergunta.
			if !s.cfg.Sys.NaoTestada || s.cfg.DryRun || pr.VersaoAceita {
				continue
			}
			p := &Pergunta{Tipo: tipo}
			switch {
			case pr.Interativo:
				p.Perguntar = true
			case pr.Sim:
				p.Avisos = avisos(runlog.Warn, "--yes sem terminal interativo: seguindo na versão não testada, por sua conta e risco.")
			default:
				p.Impede = true
				p.Avisos = avisos(runlog.Error, "Sem terminal interativo: para seguir numa versão não testada, use --allow-untested-version (ou --yes).")
			}
			return p, false
		case PerguntaUsuario:
			if pr.Usuario != "" {
				continue
			}
			if !pr.Interativo {
				return &Pergunta{Tipo: tipo, Impede: true, Avisos: avisos(runlog.Error, "Sem terminal interativo: informe o usuário com --user NOME.")}, false
			}
			return &Pergunta{Tipo: tipo, Perguntar: true, Sugestao: s.UsuarioSugerido()}, false
		case PerguntaPapelDeParede:
			if pr.WallpaperDado || len(pr.Wallpapers) == 0 || !s.Marcado("papel_parede") {
				continue
			}
			p := &Pergunta{Tipo: tipo, Perguntar: pr.Interativo, Wallpapers: pr.Wallpapers}
			if !pr.Interativo {
				p.Avisos = avisos(runlog.Warn, "Sem terminal interativo e sem --wallpaper: o papel de parede não será alterado.")
			}
			return p, false
		case PerguntaExtensoes:
			if !verificar && s.extensoes == nil && s.verificacaoNecessaria() {
				return nil, true
			}
			shell, incompativeis, verificados := s.ExtensoesIncompativeis()
			if len(verificados) == 0 {
				continue
			}
			p := &Pergunta{Tipo: tipo, Avisos: verificados, Shell: shell, Extensoes: incompativeis}
			if len(incompativeis) == 0 {
				return p, false
			}
			p.Perguntar = pr.Interativo
			p.Avisos = append(p.Avisos, avisos(runlog.Warn, fmt.Sprintf("Extensões sem versão compatível com o GNOME Shell %s: não serão instaladas automaticamente.", shell))...)
			for _, e := range incompativeis {
				if !pr.Interativo {
					p.Avisos = append(p.Avisos, avisos(runlog.Warn, fmt.Sprintf("  - %s (suporta até o GNOME %s); use --force-extensions para instalar mesmo assim.", e.UUID, e.MaiorShell))...)
				}
			}
			return p, false
		case PerguntaConfirmacao:
			p := &Pergunta{Tipo: tipo}
			if !s.modulosDados && !pr.Interativo {
				p.Avisos = avisos(runlog.Warn, "Entrada não é um terminal interativo: executando todos os módulos (exceto os de --skip).")
			}
			p.Avisos = append(p.Avisos, avisos(runlog.Warn, s.CompletarDependencias()...)...)
			p.Modulos = s.Selecionados()
			p.Perguntar = pr.Interativo && !pr.Sim && len(p.Modulos) > 0
			return p, false
		}
	}
	return nil, false
}

// verificacao é o resultado da verificação das extensões.
type verificacao struct {
	shell         string
	incompativeis []Extensao
	avisos        []runlog.Entry
}

// ExtensoesIncompativeis devolve a versão do GNOME Shell da máquina e as
// extensões sem versão para ela, com os avisos da verificação (o de que ela
// rodou e o de falha, se houver). Só verifica se a pergunta de extensões é
// necessária (o módulo extensoes marcado e sem --force-extensions); sem
// isso, não devolve nada (nem avisos). A verificação roda no máximo uma vez
// por sessão: as chamadas seguintes devolvem o mesmo resultado.
func (s *Sessao) ExtensoesIncompativeis() (shell string, incompativeis []Extensao, verificados []runlog.Entry) {
	if !s.verificacaoNecessaria() {
		return "", nil, nil
	}
	if s.extensoes == nil {
		v := &verificacao{avisos: avisos(runlog.Info, VerificandoExtensoes)}
		var err error
		v.shell, v.incompativeis, err = s.cfg.VerificarExtensoes(s.consultas())
		if err != nil {
			v.avisos = append(v.avisos, avisos(runlog.Warn, fmt.Sprintf("Não foi possível verificar a compatibilidade das extensões do GNOME (%v): elas serão instaladas sem essa verificação.", err))...)
		}
		s.extensoes = v
	}
	return s.extensoes.shell, s.extensoes.incompativeis, s.extensoes.avisos
}

// verificacaoNecessaria diz se a pergunta de extensões depende da
// verificação: há uma, o módulo extensoes está marcado e não veio o
// --force-extensions.
func (s *Sessao) verificacaoNecessaria() bool {
	return !s.preparo.ExtensoesDadas && s.cfg.VerificarExtensoes != nil && s.Marcado("extensoes")
}

// avisos são as entradas de log do nível dado com os textos dados.
func avisos(nivel runlog.Level, textos ...string) []runlog.Entry {
	var out []runlog.Entry
	for _, t := range textos {
		out = append(out, runlog.Entry{Level: nivel, Text: t})
	}
	return out
}

// UsuarioSugerido é quem executou o programa via sudo ou pkexec (ou o dono
// da sessão, via logname), se existir na máquina; nunca o root ("" =
// nenhum). As consultas passam pelo Host.
func (s *Sessao) UsuarioSugerido() string {
	r := s.consultas()
	cands := []string{s.cfg.Getenv("SUDO_USER")}
	if uid := s.cfg.Getenv("PKEXEC_UID"); uid != "" {
		if out, err := r.Output("id", "-nu", uid); err == nil {
			cands = append(cands, strings.TrimSpace(out))
		}
	}
	if out, err := r.Output("logname"); err == nil {
		cands = append(cands, strings.TrimSpace(out))
	}
	for _, c := range cands {
		if c != "" && c != "root" && conferirUsuario(r, c) == nil {
			return c
		}
	}
	return ""
}

// ConferirUsuario diz se o usuário existe na máquina do host (nil = a
// real), como a pergunta do usuário confere a resposta: é por aqui que o
// main confere o --user.
func ConferirUsuario(host runner.Host, usuario string) error {
	return conferirUsuario(&runner.Runner{Ctx: context.Background(), Log: &runlog.Logger{}, Host: host}, usuario)
}

// conferirUsuario diz, pelo runner r, se o usuário existe. Usa "id" (e não
// os/user) para resolver também contas de domínio (AD/LDAP via NSS), já
// que o binário é compilado sem cgo. Se o id nem chega a rodar (o binário
// não existe ou não pôde ser iniciado), devolve essa falha como veio; se
// roda e falha, o usuário não existe.
func conferirUsuario(r *runner.Runner, usuario string) error {
	_, err := r.Output("id", "-u", "--", usuario)
	if err == nil {
		return nil
	}
	var naoRodou *exec.Error
	var naoIniciou *fs.PathError
	if errors.As(err, &naoRodou) || errors.As(err, &naoIniciou) {
		// Sem o prefixo do comando que o Output põe, como o exec o devolve.
		if errors.Unwrap(err) != nil {
			return errors.Unwrap(err)
		}
		return err
	}
	return fmt.Errorf("usuário '%s' não existe neste sistema", usuario)
}

// consultas é o runner das consultas que a sessão faz à máquina antes da
// execução.
func (s *Sessao) consultas() *runner.Runner {
	return &runner.Runner{Ctx: context.Background(), Log: s.cfg.Log, DryRun: s.cfg.DryRun, Host: s.cfg.Host}
}
