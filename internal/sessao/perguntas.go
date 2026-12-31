package sessao

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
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
	// PerguntaIdentidadeGit pede o nome e o e-mail dos commits do usuário.
	PerguntaIdentidadeGit
	// PerguntaPapelDeParede pede o papel de parede a aplicar.
	PerguntaPapelDeParede
	// PerguntaExtensoes pede quais extensões incompatíveis instalar mesmo
	// assim.
	PerguntaExtensoes
	// PerguntaConfirmacao pede para iniciar a execução.
	PerguntaConfirmacao
)

// Extensao é o nome curto de core.ExtensaoIncompativel na sessão.
type Extensao = core.ExtensaoIncompativel

// Preparo é o que decide as perguntas: as respostas vindas por flag e o
// que foi consultado antes da interface.
type Preparo struct {
	// Interativo diz se há terminal para perguntar.
	Interativo bool
	// SemConfirmacao é o --yes: não pede a confirmação final.
	SemConfirmacao bool
	// VersaoAceita é o --allow-untested-version.
	VersaoAceita bool
	// Versao é a versão do post-install em execução.
	Versao string
	// NovaVersao é a versão nova disponível ("" = nenhuma).
	NovaVersao string
	// Usuario é o --user, já validado ("" = perguntar).
	Usuario string
	// IdentidadeGit é a do --git-name e do --git-email, já conferida (vazia
	// = perguntar).
	IdentidadeGit core.IdentidadeGit
	// PapeisDeParede são as imagens disponíveis para o papel de parede.
	PapeisDeParede []string
	// PapelDeParede é o papel de parede do --wallpaper ("" = não alterar).
	PapelDeParede string
	// PapelDeParedeDado diz se o --wallpaper veio.
	PapelDeParedeDado bool
	// ForcarExtensoes são as extensões do --force-extensions.
	ForcarExtensoes []string
	// ExtensoesDadas diz se o --force-extensions veio.
	ExtensoesDadas bool
}

// Pergunta é uma pergunta que falta fazer antes da execução, com o que é
// preciso para apresentá-la. O que a sessão decide sem perguntar (não há
// terminal, uma flag já decidiu) não vira pergunta: só deixa avisos (veja
// Avisos).
type Pergunta struct {
	// Tipo diz o que a pergunta decide.
	Tipo TipoPergunta
	// Avisos são mostrados junto da pergunta, antes dela.
	Avisos []runlog.Entry
	// O que só vale para o tipo da pergunta: só o do Tipo é preenchido.
	Atualizacao   DadosAtualizacao
	Usuario       DadosUsuario
	IdentidadeGit DadosIdentidadeGit
	PapelDeParede DadosPapelDeParede
	Extensoes     DadosExtensoes
	Confirmacao   DadosConfirmacao
}

// DadosAtualizacao é o que a PerguntaAtualizacao apresenta.
type DadosAtualizacao struct {
	// Versao é a versão oferecida.
	Versao string
	// Novidade é o texto que anuncia a versão oferecida e diz a atual.
	Novidade string
}

// DadosUsuario é o que a PerguntaUsuario apresenta.
type DadosUsuario struct {
	// Sugestao é o usuário detectado ("" = nenhum).
	Sugestao string
}

// DadosIdentidadeGit é o que a PerguntaIdentidadeGit apresenta.
type DadosIdentidadeGit struct {
	// Atual é a identidade a sugerir; cada campo pode estar vazio.
	Atual core.IdentidadeGit
}

// DadosPapelDeParede é o que a PerguntaPapelDeParede apresenta.
type DadosPapelDeParede struct {
	// Imagens são as imagens a escolher.
	Imagens []string
}

// DadosExtensoes é o que a PerguntaExtensoes apresenta.
type DadosExtensoes struct {
	// Shell é a versão do GNOME Shell da máquina.
	Shell string
	// Incompativeis são as extensões sem versão para ele.
	Incompativeis []Extensao
}

// DadosConfirmacao é o que a PerguntaConfirmacao apresenta.
type DadosConfirmacao struct {
	// Modulos são os módulos que vão rodar.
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
	// IdentidadeGit é o nome e o e-mail dos commits (vazia = não alterar).
	IdentidadeGit core.IdentidadeGit
	// PapelDeParede é a imagem escolhida ("" = não alterar, o que desmarca o
	// módulo de papel de parede).
	PapelDeParede string
	// Extensoes são os UUIDs das extensões a instalar mesmo assim.
	Extensoes []string
}

// Proxima devolve a próxima pergunta pendente, calculada a partir da
// seleção atual e do preparo; ok=false: não falta nenhuma, ou a execução
// não pode seguir (veja Impedida). As perguntas que dependem da seleção
// (identidade do Git, papel de parede, extensões e confirmação) só vêm depois de
// SelecaoConfirmada. Chamá-la de novo sem responder devolve a mesma
// pergunta. Os avisos do que ela decidiu sem perguntar ficam em Avisos.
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
	switch p.Tipo {
	case PerguntaUsuario:
		if err := conferirUsuario(s.consultas(), r.Usuario); err != nil {
			return err
		}
		s.esc.User = r.Usuario
	case PerguntaIdentidadeGit:
		if err := r.IdentidadeGit.Conferir(); err != nil {
			return err
		}
		s.esc.IdentidadeGit = r.IdentidadeGit
		s.identidade = &r.IdentidadeGit
	case PerguntaPapelDeParede:
		s.esc.Wallpaper = r.PapelDeParede
		if r.PapelDeParede == "" {
			s.Desmarcar(core.IDPapelDeParede)
		}
	case PerguntaExtensoes:
		s.esc.ForcarExtensoes = append(s.esc.ForcarExtensoes, r.Extensoes...)
	}
	s.feitas[p.Tipo] = true
	s.pendente = nil
	return nil
}

// SelecaoConfirmada avisa que a seleção foi confirmada (de novo) no
// checklist, ou que não há checklist (o modo texto segue com a seleção
// inicial): as perguntas que dependem dela (identidade do Git, papel de
// parede, extensões e confirmação) passam a ser calculadas, e as respostas anteriores a elas são
// esquecidas. A verificação das extensões não se repete.
func (s *Sessao) SelecaoConfirmada() {
	s.confirmada = true
	for _, tipo := range []TipoPergunta{PerguntaIdentidadeGit, PerguntaPapelDeParede, PerguntaExtensoes, PerguntaConfirmacao} {
		delete(s.feitas, tipo)
	}
	s.pendente = nil
	s.esc.IdentidadeGit = s.cfg.Preparo.IdentidadeGit
	s.esc.Wallpaper = s.cfg.Preparo.PapelDeParede
	s.esc.ForcarExtensoes = slices.Clone(s.cfg.Preparo.ForcarExtensoes)
}

// Avisos devolve, na ordem, os avisos do que a sessão decidiu sem perguntar
// desde a última chamada, e os esquece. Quem apresenta as perguntas os
// mostra antes de cada pergunta e ao fim delas.
func (s *Sessao) Avisos() []runlog.Entry {
	out := s.avisos
	s.avisos = nil
	return out
}

// Impedida diz se a execução não pode seguir: falta uma resposta e não há
// como pedi-la (os avisos explicam o motivo).
func (s *Sessao) Impedida() bool { return s.impedida }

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
func (s *Sessao) Verificar() { s.extensoesIncompativeis() }

// calcular monta a próxima pergunta que falta (nil = nenhuma). Sem
// verificar, para antes de rodar a verificação das extensões e devolve
// precisa=true se ela é necessária para a próxima pergunta.
func (s *Sessao) calcular(verificar bool) (p *Pergunta, precisa bool) {
	if s.impedida {
		return nil, false
	}
	pr := s.cfg.Preparo
	// decidida: o tipo foi resolvido sem perguntar, com os avisos dados.
	decidida := func(tipo TipoPergunta, avs []runlog.Entry) {
		s.avisos = append(s.avisos, avs...)
		s.feitas[tipo] = true
	}
	for _, tipo := range []TipoPergunta{PerguntaAtualizacao, PerguntaVersaoNaoTestada, PerguntaUsuario, PerguntaIdentidadeGit, PerguntaPapelDeParede, PerguntaExtensoes, PerguntaConfirmacao} {
		if s.feitas[tipo] {
			continue
		}
		if tipo >= PerguntaIdentidadeGit && !s.confirmada {
			return nil, false
		}
		switch tipo {
		case PerguntaAtualizacao:
			if pr.NovaVersao == "" {
				continue
			}
			novidade := fmt.Sprintf("Nova versão disponível: %s (você está na %s).", pr.NovaVersao, pr.Versao)
			switch {
			case s.cfg.DryRun:
				decidida(tipo, avisos(runlog.Info, novidade+" Execute sem --dry-run para atualizar."))
			case !pr.Interativo || pr.SemConfirmacao:
				decidida(tipo, avisos(runlog.Warn, novidade+" Execute de forma interativa para atualizar."))
			default:
				return &Pergunta{Tipo: tipo, Atualizacao: DadosAtualizacao{Versao: pr.NovaVersao, Novidade: novidade}}, false
			}
		case PerguntaVersaoNaoTestada:
			// O aviso em si sai com os demais de Sys.Warnings; no dry-run,
			// que não altera nada, não pergunta.
			if !s.cfg.Sys.NaoTestada || s.cfg.DryRun || pr.VersaoAceita {
				continue
			}
			switch {
			case pr.Interativo:
				return &Pergunta{Tipo: tipo}, false
			case pr.SemConfirmacao:
				decidida(tipo, avisos(runlog.Warn, "--yes sem terminal interativo: seguindo na versão não testada, por sua conta e risco."))
			default:
				s.impedir(avisos(runlog.Error, "Sem terminal interativo: para seguir numa versão não testada, use --allow-untested-version (ou --yes)."))
				return nil, false
			}
		case PerguntaUsuario:
			if pr.Usuario != "" {
				continue
			}
			if !pr.Interativo {
				s.impedir(avisos(runlog.Error, "Sem terminal interativo: informe o usuário com --user NOME."))
				return nil, false
			}
			return &Pergunta{Tipo: tipo, Usuario: DadosUsuario{Sugestao: s.usuarioSugerido()}}, false
		case PerguntaIdentidadeGit:
			if !pr.IdentidadeGit.Vazia() || !s.Marcado(core.IDGit) {
				continue
			}
			if !pr.Interativo {
				decidida(tipo, avisos(runlog.Warn, "Sem terminal interativo e sem --git-name e --git-email: a identidade do Git não será alterada."))
				continue
			}
			return &Pergunta{Tipo: tipo, IdentidadeGit: DadosIdentidadeGit{Atual: s.identidadeAtual()}}, false
		case PerguntaPapelDeParede:
			if pr.PapelDeParedeDado || len(pr.PapeisDeParede) == 0 || !s.Marcado(core.IDPapelDeParede) {
				continue
			}
			if !pr.Interativo {
				decidida(tipo, avisos(runlog.Warn, "Sem terminal interativo e sem --wallpaper: o papel de parede não será alterado."))
				continue
			}
			return &Pergunta{Tipo: tipo, PapelDeParede: DadosPapelDeParede{Imagens: pr.PapeisDeParede}}, false
		case PerguntaExtensoes:
			if !verificar && s.extensoes == nil && s.verificacaoNecessaria() {
				return nil, true
			}
			shell, incompativeis, verificados := s.extensoesIncompativeis()
			if len(verificados) == 0 {
				continue
			}
			if len(incompativeis) > 0 {
				verificados = append(verificados, avisos(runlog.Warn, fmt.Sprintf("Extensões sem versão compatível com o GNOME Shell %s: não serão instaladas automaticamente.", shell))...)
			}
			if len(incompativeis) == 0 || !pr.Interativo {
				for _, e := range incompativeis {
					verificados = append(verificados, avisos(runlog.Warn, fmt.Sprintf("  - %s (suporta até o GNOME %s); use --force-extensions para instalar mesmo assim.", e.UUID, e.MaiorShell))...)
				}
				decidida(tipo, verificados)
				continue
			}
			return &Pergunta{Tipo: tipo, Avisos: verificados, Extensoes: DadosExtensoes{Shell: shell, Incompativeis: incompativeis}}, false
		case PerguntaConfirmacao:
			var avs []runlog.Entry
			if !s.cfg.Inicial.modulosDados && !pr.Interativo {
				avs = avisos(runlog.Warn, "Entrada não é um terminal interativo: executando todos os módulos (exceto os de --skip).")
			}
			avs = append(avs, avisos(runlog.Warn, s.completarDependencias()...)...)
			mods := s.Selecionados()
			if !pr.Interativo || pr.SemConfirmacao || len(mods) == 0 {
				decidida(tipo, avs)
				continue
			}
			return &Pergunta{Tipo: tipo, Avisos: avs, Confirmacao: DadosConfirmacao{Modulos: mods}}, false
		}
	}
	return nil, false
}

// impedir guarda os avisos que explicam por que a execução não pode seguir
// e a para.
func (s *Sessao) impedir(avs []runlog.Entry) {
	s.avisos = append(s.avisos, avs...)
	s.impedida = true
}

// verificacao é o resultado da verificação das extensões.
type verificacao struct {
	shell         string
	incompativeis []Extensao
	avisos        []runlog.Entry
}

// extensoesIncompativeis devolve a versão do GNOME Shell da máquina e as
// extensões sem versão para ela, com os avisos da verificação (o de que ela
// rodou e o de falha, se houver). Só verifica se a pergunta de extensões é
// necessária (o módulo extensoes marcado e sem --force-extensions); sem
// isso, não devolve nada (nem avisos). A verificação roda no máximo uma vez
// por sessão: as chamadas seguintes devolvem o mesmo resultado.
func (s *Sessao) extensoesIncompativeis() (shell string, incompativeis []Extensao, verificados []runlog.Entry) {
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
	return !s.cfg.Preparo.ExtensoesDadas && s.cfg.VerificarExtensoes != nil && s.Marcado(core.IDExtensoes)
}

// avisos são as entradas de log do nível dado com os textos dados.
func avisos(nivel runlog.Level, textos ...string) []runlog.Entry {
	var out []runlog.Entry
	for _, t := range textos {
		out = append(out, runlog.Entry{Level: nivel, Text: t})
	}
	return out
}

// usuarioSugerido é quem executou o programa via sudo ou pkexec (ou o dono
// da sessão, via logname), se existir na máquina; nunca o root ("" =
// nenhum). As consultas passam pelo Host.
func (s *Sessao) usuarioSugerido() string {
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

// identidadeAtual é a identidade a sugerir: a última resposta ou a da
// configuração global do Git do usuário (vazia se ele não tiver uma ou se o
// Git ainda não estiver instalado). Lê os arquivos direto, e não como o
// usuário, porque o "su" pediria a senha num dry-run sem root.
func (s *Sessao) identidadeAtual() core.IdentidadeGit {
	if s.identidade != nil {
		return *s.identidade
	}
	var id core.IdentidadeGit
	r := s.consultas()
	home, err := usuario.HomeDe(&core.Ctx{Runner: r}, s.esc.User)
	if err == nil {
		// Na ordem do Git: o ~/.gitconfig vale sobre o do XDG.
		for _, arq := range []string{".gitconfig", ".config/git/config"} {
			ler := func(campo *string, chave string) {
				if *campo != "" {
					return
				}
				if out, err := r.Output("git", "config", "--file", filepath.Join(home, arq), "--get", chave); err == nil {
					*campo = strings.TrimSpace(out)
				}
			}
			ler(&id.Nome, "user.name")
			ler(&id.Email, "user.email")
		}
	}
	s.identidade = &id
	return id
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
