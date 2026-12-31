package sessao_test

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// respondedor é o respondedor falso das perguntas da sessão: responde cada
// tipo de pergunta com a resposta dada (a zero, se não houver) e guarda as
// perguntas recebidas e os avisos vistos, na ordem em que um adapter os
// mostraria.
type respondedor struct {
	respostas map[sessao.TipoPergunta]sessao.Resposta
	recebidas []sessao.Pergunta
	vistos    []runlog.Entry
}

// responderTodas responde às perguntas até não sobrar nenhuma; devolve se
// a execução ficou impedida.
func (r *respondedor) responderTodas(t *testing.T, s *sessao.Sessao) (impedida bool) {
	t.Helper()
	for range 20 {
		p, ok := s.Proxima()
		r.vistos = append(r.vistos, s.Avisos()...)
		if !ok {
			return s.Impedida()
		}
		r.recebidas = append(r.recebidas, p)
		r.vistos = append(r.vistos, p.Avisos...)
		if err := s.Responder(r.respostas[p.Tipo]); err != nil {
			t.Fatalf("Responder(%v): %v", p.Tipo, err)
		}
	}
	t.Fatal("a sessão não parou de perguntar")
	return false
}

// pergunta devolve a pergunta recebida do tipo dado (ok=false: nenhuma).
func (r *respondedor) pergunta(tipo sessao.TipoPergunta) (sessao.Pergunta, bool) {
	i := slices.IndexFunc(r.recebidas, func(p sessao.Pergunta) bool { return p.Tipo == tipo })
	if i < 0 {
		return sessao.Pergunta{}, false
	}
	return r.recebidas[i], true
}

// tipos são os tipos das perguntas recebidas, na ordem.
func (r *respondedor) tipos() []sessao.TipoPergunta {
	var out []sessao.TipoPergunta
	for _, p := range r.recebidas {
		out = append(out, p.Tipo)
	}
	return out
}

// textos são os textos dos avisos da pergunta p.
func textos(p sessao.Pergunta) []string { return textosDe(p.Avisos) }

// textosDe são os textos dos avisos avs.
func textosDe(avs []runlog.Entry) []string {
	var out []string
	for _, a := range avs {
		out = append(out, a.Text)
	}
	return out
}

// desktop são módulos de teste com o papel de parede e as extensões.
func desktop() []core.Module {
	return []core.Module{
		{ID: "ferramentas", Title: "Ferramentas"},
		{ID: "papel_parede", Title: "Papel de parede"},
		{ID: "extensoes", Title: "Extensões"},
	}
}

// cenario descreve a sessão de um teste de perguntas.
type cenario struct {
	// maquina é a máquina falsa (sem arquivos nem respostas, se vazia).
	maquina maquina
	// sys é o sistema detectado (Ubuntu testado, se nil).
	sys *sysinfo.Info
	// dryRun liga o dry-run da sessão.
	dryRun bool
	// mods são os módulos disponíveis (desktop(), se nil), todos marcados
	// se não houver inicial.
	mods []core.Module
	// inicial é a seleção inicial pedida pelas flags (nil = tudo marcado).
	inicial *sessao.SelecaoInicial
	// env são as variáveis de ambiente que a sessão vê.
	env map[string]string
	// preparo é o que o main levanta antes das perguntas.
	preparo sessao.Preparo
	// verificacao é a verificação das extensões (nil = nenhuma).
	verificacao *verificacaoFalsa
}

// verificacaoFalsa é a verificação de compatibilidade das extensões dos
// testes: lê a versão do GNOME Shell pela máquina da sessão (falha se a
// máquina não responder "gnome-shell --version"), devolve as extensões e o
// erro dados e conta as chamadas.
type verificacaoFalsa struct {
	incompativeis []sessao.Extensao
	err           error
	chamadas      int
}

func (v *verificacaoFalsa) verificar(r *runner.Runner) (string, []sessao.Extensao, error) {
	v.chamadas++
	out, err := r.Output("gnome-shell", "--version")
	if err != nil {
		return "", nil, err
	}
	return strings.TrimPrefix(strings.TrimSpace(out), "GNOME Shell "), v.incompativeis, v.err
}

// comShell é a máquina falsa com o GNOME Shell da versão dada.
func comShell(versao string) maquina {
	return maquina{comandos: map[string]string{"gnome-shell --version": "GNOME Shell " + versao + "\n"}}
}

// perguntando é a sessão do cenário c, com a seleção já confirmada (como no
// modo texto, que não tem checklist).
func perguntando(t *testing.T, c cenario) *sessao.Sessao {
	t.Helper()
	var reg registro
	if c.sys == nil {
		c.sys = &sysinfo.Info{Familia: sysinfo.Ubuntu}
	}
	if c.maquina.arquivos == nil {
		c.maquina.arquivos = fstest.MapFS{}
	}
	if c.mods == nil {
		c.mods = desktop()
	}
	cfg := sessao.Config{
		Sys:     c.sys,
		Distro:  core.Distro{Nome: "teste"},
		Log:     reg.logger(t),
		DryRun:  c.dryRun,
		WorkDir: "/tmp/post-install-teste",
		Host:    c.maquina,
		Modulos: c.mods,
		Getenv:  func(k string) string { return c.env[k] },
		Preparo: c.preparo,
	}
	if c.verificacao != nil {
		cfg.VerificarExtensoes = c.verificacao.verificar
	}
	if c.inicial != nil {
		var err error
		if cfg.Inicial, _, err = sessao.SelecionarInicial(c.mods, ids(c.mods), *c.inicial); err != nil {
			t.Fatal(err)
		}
	}
	s := sessao.Nova(cfg)
	if c.inicial == nil {
		s.MarcarTodos()
	}
	s.SelecaoConfirmada()
	return s
}

var fundos = []string{"/fundos/praia.jpg", "/fundos/serra.jpg"}

func TestPapelDeParedePerguntaComOModuloMarcado(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana", Interativo: true, PapeisDeParede: fundos}})
	r := respondedor{respostas: map[sessao.TipoPergunta]sessao.Resposta{
		sessao.PerguntaPapelDeParede: {PapelDeParede: fundos[1]},
	}}

	r.responderTodas(t, s)

	p, ok := r.pergunta(sessao.PerguntaPapelDeParede)
	if !ok || !slices.Equal(p.PapelDeParede.Imagens, fundos) {
		t.Fatalf("pergunta do papel de parede: %+v (recebida %v)", p, ok)
	}
	if got := s.Escolhas().Wallpaper; got != fundos[1] {
		t.Errorf("papel de parede escolhido %q, queria %q", got, fundos[1])
	}
}

func TestPapelDeParedeDadoPorFlagNaoPergunta(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{
		Usuario: "ana", Interativo: true, PapeisDeParede: fundos, PapelDeParede: fundos[0], PapelDeParedeDado: true,
	}})
	var r respondedor

	r.responderTodas(t, s)

	if _, ok := r.pergunta(sessao.PerguntaPapelDeParede); ok {
		t.Errorf("com --wallpaper, perguntou o papel de parede: %v", r.tipos())
	}
	if got := s.Escolhas().Wallpaper; got != fundos[0] {
		t.Errorf("papel de parede %q, queria o da flag %q", got, fundos[0])
	}
}

func TestPapelDeParedeNaoAlterarDesmarcaOModulo(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana", Interativo: true, PapeisDeParede: fundos}})
	r := respondedor{respostas: map[sessao.TipoPergunta]sessao.Resposta{sessao.PerguntaPapelDeParede: {}}}

	r.responderTodas(t, s)

	if s.Marcado("papel_parede") {
		t.Error(`"não alterar" deixou o papel de parede marcado`)
	}
	if p, ok := r.pergunta(sessao.PerguntaConfirmacao); !ok || slices.Contains(ids(p.Confirmacao.Modulos), "papel_parede") {
		t.Errorf("a confirmação lista %q (recebida %v)", ids(p.Confirmacao.Modulos), ok)
	}
}

func TestPapelDeParedeDesmarcadoNaoPergunta(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana", Interativo: true, PapeisDeParede: fundos}})
	s.Desmarcar("papel_parede")
	var r respondedor

	r.responderTodas(t, s)

	if _, ok := r.pergunta(sessao.PerguntaPapelDeParede); ok {
		t.Errorf("perguntou o papel de parede com o módulo desmarcado: %v", r.tipos())
	}
}

// Sem terminal e sem --wallpaper, avisa e segue sem alterar o papel de
// parede, com o módulo ainda marcado, como antes.
func TestPapelDeParedeSemTerminalAvisa(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana", PapeisDeParede: fundos}})
	var r respondedor

	r.responderTodas(t, s)

	want := "Sem terminal interativo e sem --wallpaper: o papel de parede não será alterado."
	if _, ok := r.pergunta(sessao.PerguntaPapelDeParede); ok || !slices.Contains(textosDe(r.vistos), want) {
		t.Fatalf("perguntas %v, avisos %q; queria só o aviso %q", r.tipos(), textosDe(r.vistos), want)
	}
	if s.Escolhas().Wallpaper != "" || !s.Marcado("papel_parede") {
		t.Errorf("papel de parede %q, marcado %v", s.Escolhas().Wallpaper, s.Marcado("papel_parede"))
	}
}

var incompativeis = []sessao.Extensao{{UUID: "a@x", MaiorShell: "45"}, {UUID: "b@y", MaiorShell: "46"}}

const verificando = "Verificando a compatibilidade das extensões do GNOME..."

func TestExtensoesIncompativeisPerguntaQuaisForcar(t *testing.T) {
	v := &verificacaoFalsa{incompativeis: incompativeis}
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: v, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})
	r := respondedor{respostas: map[sessao.TipoPergunta]sessao.Resposta{sessao.PerguntaExtensoes: {Extensoes: []string{"b@y"}}}}

	r.responderTodas(t, s)

	p, ok := r.pergunta(sessao.PerguntaExtensoes)
	want := []string{verificando, "Extensões sem versão compatível com o GNOME Shell 48: não serão instaladas automaticamente."}
	if !ok || p.Extensoes.Shell != "48" || !slices.Equal(p.Extensoes.Incompativeis, incompativeis) || !slices.Equal(textos(p), want) {
		t.Fatalf("pergunta das extensões: %+v, avisos %q (recebida %v)", p, textos(p), ok)
	}
	if got := s.Escolhas().ForcarExtensoes; !slices.Equal(got, []string{"b@y"}) {
		t.Errorf("extensões forçadas %q, queria [b@y]", got)
	}
	if v.chamadas != 1 {
		t.Errorf("verificou as extensões %d vezes, queria 1", v.chamadas)
	}
}

func TestExtensoesSemTerminalListamAFlag(t *testing.T) {
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: &verificacaoFalsa{incompativeis: incompativeis}, preparo: sessao.Preparo{Usuario: "ana"}})
	var r respondedor

	r.responderTodas(t, s)

	want := []string{
		verificando,
		"Extensões sem versão compatível com o GNOME Shell 48: não serão instaladas automaticamente.",
		"  - a@x (suporta até o GNOME 45); use --force-extensions para instalar mesmo assim.",
		"  - b@y (suporta até o GNOME 46); use --force-extensions para instalar mesmo assim.",
		"Entrada não é um terminal interativo: executando todos os módulos (exceto os de --skip).",
	}
	if _, ok := r.pergunta(sessao.PerguntaExtensoes); ok || !slices.Equal(textosDe(r.vistos), want) {
		t.Errorf("perguntas %v, avisos %q; queria %q", r.tipos(), textosDe(r.vistos), want)
	}
	if got := s.Escolhas().ForcarExtensoes; len(got) != 0 {
		t.Errorf("sem terminal, forçou %q", got)
	}
}

// Sem extensões incompatíveis, só fica o aviso da verificação.
func TestExtensoesCompativeisNaoPerguntam(t *testing.T) {
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: &verificacaoFalsa{}, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})
	var r respondedor

	r.responderTodas(t, s)

	if _, ok := r.pergunta(sessao.PerguntaExtensoes); ok || !slices.Equal(textosDe(r.vistos), []string{verificando}) {
		t.Errorf("perguntas %v, avisos %q; queria só o aviso da verificação", r.tipos(), textosDe(r.vistos))
	}
}

// Uma verificação que falha vira aviso, e a sessão segue até a
// confirmação, com as extensões que ela conseguiu verificar.
func TestFalhaNaVerificacaoDasExtensoesViraAviso(t *testing.T) {
	casos := []struct {
		nome     string
		maquina  maquina
		v        *verificacaoFalsa
		aviso    string
		pergunta bool
	}{
		{"sem resposta do GNOME Shell", maquina{}, &verificacaoFalsa{}, "Não foi possível verificar a compatibilidade das extensões do GNOME (gnome-shell --version: sem resposta na máquina falsa): elas serão instaladas sem essa verificação.", false},
		{"rede", comShell("48"), &verificacaoFalsa{incompativeis: incompativeis[:1], err: errors.New("b@y: HTTP 503")}, "Não foi possível verificar a compatibilidade das extensões do GNOME (b@y: HTTP 503): elas serão instaladas sem essa verificação.", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			s := perguntando(t, cenario{maquina: c.maquina, verificacao: c.v, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})
			var r respondedor

			if r.responderTodas(t, s) {
				t.Fatalf("a falha na verificação impediu a execução: %v", r.tipos())
			}

			_, perguntou := r.pergunta(sessao.PerguntaExtensoes)
			if !slices.Contains(textosDe(r.vistos), c.aviso) || perguntou != c.pergunta {
				t.Errorf("perguntou %v, avisos %q; queria o aviso %q", perguntou, textosDe(r.vistos), c.aviso)
			}
			if _, ok := r.pergunta(sessao.PerguntaConfirmacao); !ok {
				t.Errorf("não chegou à confirmação: %v", r.tipos())
			}
		})
	}
}

// A verificação roda uma vez por sessão, mesmo pedida de novo ou com a
// seleção confirmada outra vez.
func TestExtensoesVerificadasUmaVez(t *testing.T) {
	v := &verificacaoFalsa{incompativeis: incompativeis}
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: v, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})

	s.Verificar()
	var r respondedor
	r.responderTodas(t, s)
	s.SelecaoConfirmada()
	r.responderTodas(t, s)
	s.Verificar()

	p, _ := r.pergunta(sessao.PerguntaExtensoes)
	if p.Extensoes.Shell != "48" || !slices.Equal(p.Extensoes.Incompativeis, incompativeis) {
		t.Errorf("pergunta das extensões com %q, %v", p.Extensoes.Shell, p.Extensoes.Incompativeis)
	}
	if v.chamadas != 1 {
		t.Errorf("verificou as extensões %d vezes, queria 1", v.chamadas)
	}
}

// Quem não pode esperar a verificação sabe, antes de pedir a próxima
// pergunta, que ela depende da verificação; depois de Verificar, a pergunta
// sai sem verificar de novo.
func TestVerificacaoPendenteAntesDaPerguntaDeExtensoes(t *testing.T) {
	v := &verificacaoFalsa{incompativeis: incompativeis}
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: v, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})

	if !s.VerificacaoPendente() || v.chamadas != 0 {
		t.Fatalf("pendente %v, %d verificações; queria pendente e nenhuma", s.VerificacaoPendente(), v.chamadas)
	}
	s.Verificar()
	p, _ := s.Proxima()

	if s.VerificacaoPendente() || p.Tipo != sessao.PerguntaExtensoes || v.chamadas != 1 {
		t.Errorf("pendente %v, pergunta %v, %d verificações; queria a das extensões com uma", s.VerificacaoPendente(), p.Tipo, v.chamadas)
	}
}

func TestExtensoesDadasPorFlagNaoVerificamNemPerguntam(t *testing.T) {
	v := &verificacaoFalsa{incompativeis: incompativeis}
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: v, preparo: sessao.Preparo{
		Usuario: "ana", Interativo: true, ExtensoesDadas: true, ForcarExtensoes: []string{"a@x"},
	}})
	var r respondedor

	r.responderTodas(t, s)
	s.Verificar()

	if _, ok := r.pergunta(sessao.PerguntaExtensoes); ok {
		t.Errorf("com --force-extensions, perguntou as extensões: %v", r.tipos())
	}
	if v.chamadas != 0 {
		t.Errorf("com --force-extensions, verificou as extensões %d vezes", v.chamadas)
	}
	if got := s.Escolhas().ForcarExtensoes; !slices.Equal(got, []string{"a@x"}) {
		t.Errorf("extensões forçadas %q, queria as da flag", got)
	}
}

func TestExtensoesDesmarcadasNaoVerificamNemPerguntam(t *testing.T) {
	v := &verificacaoFalsa{incompativeis: incompativeis}
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: v, preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})
	s.Desmarcar("extensoes")
	var r respondedor

	r.responderTodas(t, s)
	s.Verificar()

	if _, ok := r.pergunta(sessao.PerguntaExtensoes); ok {
		t.Errorf("perguntou as extensões com o módulo desmarcado: %v", r.tipos())
	}
	if v.chamadas != 0 {
		t.Errorf("com o módulo desmarcado, verificou as extensões %d vezes", v.chamadas)
	}
}

// A confirmação final completa as dependências (com aviso) e mostra o que
// vai rodar; com --yes ou sem terminal, não pergunta.
func TestConfirmacaoFinal(t *testing.T) {
	casos := []struct {
		nome       string
		interativo bool
		sim        bool
		perguntar  bool
	}{
		{"terminal", true, false, true},
		{"--yes", true, true, false},
		{"sem terminal", false, false, false},
	}
	for _, cc := range casos {
		s := perguntando(t, cenario{mods: cadeia(), inicial: &sessao.SelecaoInicial{Modulos: "lib,solto"},
			preparo: sessao.Preparo{Usuario: "ana", Interativo: cc.interativo, SemConfirmacao: cc.sim}})
		var r respondedor

		r.responderTodas(t, s)

		p, ok := r.pergunta(sessao.PerguntaConfirmacao)
		avisos := []string{"'Lib' depende de 'Base': selecionando automaticamente."}
		if ok != cc.perguntar || !slices.Equal(textosDe(r.vistos), avisos) || !slices.Equal(ids(s.Selecionados()), []string{"base", "lib", "solto"}) {
			t.Errorf("%s: perguntou %v, avisos %q, marcados %q", cc.nome, ok, textosDe(r.vistos), ids(s.Selecionados()))
		}
		if ok && !slices.Equal(ids(p.Confirmacao.Modulos), ids(s.Selecionados())) {
			t.Errorf("%s: a confirmação lista %q", cc.nome, ids(p.Confirmacao.Modulos))
		}
	}
}

// Sem --modules e sem terminal, a confirmação avisa que roda a seleção
// toda.
func TestConfirmacaoSemTerminalAvisaDaSelecaoToda(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana"}})
	var r respondedor

	r.responderTodas(t, s)

	want := []string{"Entrada não é um terminal interativo: executando todos os módulos (exceto os de --skip)."}
	if _, ok := r.pergunta(sessao.PerguntaConfirmacao); ok || !slices.Equal(textosDe(r.vistos), want) {
		t.Errorf("perguntas %v, avisos %q; queria %q", r.tipos(), textosDe(r.vistos), want)
	}
}

func TestUsuarioDadoPorFlagNaoPergunta(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana", Interativo: true}})
	var r respondedor

	r.responderTodas(t, s)

	if _, ok := r.pergunta(sessao.PerguntaUsuario); ok {
		t.Errorf("com --user, perguntou o usuário: %v", r.tipos())
	}
	if got := s.Escolhas().User; got != "ana" {
		t.Errorf("usuário %q, queria ana", got)
	}
}

// A sugestão é quem executou o sudo ou o pkexec (ou o dono da sessão), se
// existir na máquina e não for o root.
func TestUsuarioSugeridoPelaMaquina(t *testing.T) {
	casos := []struct {
		nome     string
		env      map[string]string
		comandos map[string]string
		want     string
	}{
		{"sudo", map[string]string{"SUDO_USER": "ana"}, map[string]string{"id -u -- ana": "1000\n"}, "ana"},
		{"sudo de quem não existe", map[string]string{"SUDO_USER": "ana"}, nil, ""},
		{"root no sudo, pkexec", map[string]string{"SUDO_USER": "root", "PKEXEC_UID": "1001"},
			map[string]string{"id -u -- root": "0\n", "id -nu 1001": "bia\n", "id -u -- bia": "1001\n"}, "bia"},
		{"logname", nil, map[string]string{"logname": "caio\n", "id -u -- caio": "1002\n"}, "caio"},
	}
	for _, cc := range casos {
		s := perguntando(t, cenario{maquina: maquina{comandos: cc.comandos}, env: cc.env, preparo: sessao.Preparo{Interativo: true}})

		p, _ := s.Proxima()

		if p.Tipo != sessao.PerguntaUsuario || p.Usuario.Sugestao != cc.want {
			t.Errorf("%s: pergunta %v, sugestão %q; queria %q", cc.nome, p.Tipo, p.Usuario.Sugestao, cc.want)
		}
	}
}

// O usuário respondido precisa existir na máquina; senão a pergunta
// continua pendente.
func TestUsuarioRespondidoPrecisaExistir(t *testing.T) {
	s := perguntando(t, cenario{maquina: maquina{comandos: map[string]string{"id -u -- ana": "1000\n"}}, preparo: sessao.Preparo{Interativo: true}})

	p, _ := s.Proxima()
	if p.Tipo != sessao.PerguntaUsuario {
		t.Fatalf("primeira pergunta %v, queria a do usuário", p.Tipo)
	}
	err := s.Responder(sessao.Resposta{Usuario: "bia"})
	if err == nil || err.Error() != "usuário 'bia' não existe neste sistema" {
		t.Errorf("erro %v, queria que bia não existe", err)
	}
	if p, _ := s.Proxima(); p.Tipo != sessao.PerguntaUsuario {
		t.Errorf("depois do erro, a pergunta é %v", p.Tipo)
	}
	if err := s.Responder(sessao.Resposta{Usuario: "ana"}); err != nil || s.Escolhas().User != "ana" {
		t.Errorf("erro %v, usuário %q", err, s.Escolhas().User)
	}
}

// Sem conseguir rodar o id, a resposta não vale, mas o erro é a falha ao
// rodá-lo, e não que o usuário não existe.
func TestUsuarioRespondidoSemComoConferir(t *testing.T) {
	semID := &exec.Error{Name: "id", Err: exec.ErrNotFound}
	s := perguntando(t, cenario{maquina: maquina{erros: map[string]error{"id -u -- bia": semID}}, preparo: sessao.Preparo{Interativo: true}})

	s.Proxima()
	err := s.Responder(sessao.Resposta{Usuario: "bia"})

	if !errors.Is(err, exec.ErrNotFound) || strings.Contains(fmt.Sprint(err), "não existe") {
		t.Errorf("erro %v, queria a falha ao rodar o id", err)
	}
	if p, _ := s.Proxima(); p.Tipo != sessao.PerguntaUsuario {
		t.Errorf("depois do erro, a pergunta é %v", p.Tipo)
	}
}

// O --user passa pela mesma conferência do usuário respondido.
func TestConferirUsuarioDoUser(t *testing.T) {
	semID := &exec.Error{Name: "id", Err: exec.ErrNotFound}
	m := maquina{comandos: map[string]string{"id -u -- ana": "1000\n"}, erros: map[string]error{"id -u -- caio": semID}}
	casos := []struct {
		usuario string
		want    string
	}{
		{"ana", ""},
		{"bia", "usuário 'bia' não existe neste sistema"},
		{"caio", semID.Error()},
	}
	for _, c := range casos {
		err := sessao.ConferirUsuario(m, c.usuario)
		if got := fmt.Sprint(err); (c.want == "" && err != nil) || (c.want != "" && got != c.want) {
			t.Errorf("%s: erro %v, queria %q", c.usuario, err, c.want)
		}
	}
}

// Sem terminal e sem --user, a execução não segue.
func TestUsuarioSemTerminalImpede(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{}})
	var r respondedor

	if !r.responderTodas(t, s) {
		t.Fatalf("seguiu sem usuário: %v", r.tipos())
	}
	want := []string{"Sem terminal interativo: informe o usuário com --user NOME."}
	if len(r.recebidas) != 0 || !slices.Equal(textosDe(r.vistos), want) || r.vistos[0].Level != runlog.Error {
		t.Errorf("perguntas %v, avisos %q; queria só %q (erro)", r.tipos(), textosDe(r.vistos), want)
	}
}

// naoTestada é um Ubuntu mais novo que os testados.
func naoTestada() *sysinfo.Info {
	return &sysinfo.Info{Familia: sysinfo.Ubuntu, NaoTestada: true, Testadas: []string{"24.04"}}
}

func TestVersaoNaoTestada(t *testing.T) {
	casos := []struct {
		nome      string
		dryRun    bool
		preparo   sessao.Preparo
		perguntar bool
		impede    bool
		aviso     string
	}{
		{"terminal", false, sessao.Preparo{Interativo: true}, true, false, ""},
		{"terminal com --yes", false, sessao.Preparo{Interativo: true, SemConfirmacao: true}, true, false, ""},
		{"dry-run", true, sessao.Preparo{}, false, false, ""},
		{"--allow-untested-version", false, sessao.Preparo{VersaoAceita: true}, false, false, ""},
		{"sem terminal com --yes", false, sessao.Preparo{SemConfirmacao: true}, false, false,
			"--yes sem terminal interativo: seguindo na versão não testada, por sua conta e risco."},
		{"sem terminal", false, sessao.Preparo{}, false, true,
			"Sem terminal interativo: para seguir numa versão não testada, use --allow-untested-version (ou --yes)."},
	}
	for _, cc := range casos {
		cc.preparo.Usuario = "ana"
		s := perguntando(t, cenario{sys: naoTestada(), dryRun: cc.dryRun, preparo: cc.preparo})
		r := respondedor{respostas: map[sessao.TipoPergunta]sessao.Resposta{sessao.PerguntaVersaoNaoTestada: {Sim: true}}}

		impedida := r.responderTodas(t, s)

		_, ok := r.pergunta(sessao.PerguntaVersaoNaoTestada)
		avisou := cc.aviso != "" && slices.Contains(textosDe(r.vistos), cc.aviso)
		if ok != cc.perguntar || impedida != cc.impede || avisou != (cc.aviso != "") {
			t.Errorf("%s: perguntou %v, impedida %v, avisos %q", cc.nome, ok, impedida, textosDe(r.vistos))
		}
	}
}

func TestOfertaDeAtualizacao(t *testing.T) {
	novidade := "Nova versão disponível: v5.1.0 (você está na v5.0.0)."
	casos := []struct {
		nome      string
		dryRun    bool
		preparo   sessao.Preparo
		perguntar bool
		aviso     runlog.Entry
	}{
		{"terminal", false, sessao.Preparo{Interativo: true}, true, runlog.Entry{}},
		{"dry-run", true, sessao.Preparo{Interativo: true}, false, runlog.Entry{Level: runlog.Info, Text: novidade + " Execute sem --dry-run para atualizar."}},
		{"--yes", false, sessao.Preparo{Interativo: true, SemConfirmacao: true}, false, runlog.Entry{Level: runlog.Warn, Text: novidade + " Execute de forma interativa para atualizar."}},
		{"sem terminal", false, sessao.Preparo{}, false, runlog.Entry{Level: runlog.Warn, Text: novidade + " Execute de forma interativa para atualizar."}},
	}
	for _, cc := range casos {
		cc.preparo.Usuario, cc.preparo.Versao, cc.preparo.NovaVersao = "ana", "v5.0.0", "v5.1.0"
		s := perguntando(t, cenario{dryRun: cc.dryRun, preparo: cc.preparo})
		var r respondedor

		r.responderTodas(t, s)

		p, ok := r.pergunta(sessao.PerguntaAtualizacao)
		avisou := len(r.vistos) > 0 && r.vistos[0] == cc.aviso
		if ok != cc.perguntar || (ok && (p.Atualizacao.Versao != "v5.1.0" || p.Atualizacao.Novidade != novidade)) || avisou != (cc.aviso.Text != "") {
			t.Errorf("%s: perguntou %v, versão %q, avisos %v", cc.nome, ok, p.Atualizacao.Versao, r.vistos)
		}
	}
}

func TestSemVersaoNovaNaoOfereceAtualizacao(t *testing.T) {
	s := perguntando(t, cenario{preparo: sessao.Preparo{Usuario: "ana", Interativo: true, Versao: "v5.0.0"}})
	var r respondedor

	r.responderTodas(t, s)

	if _, ok := r.pergunta(sessao.PerguntaAtualizacao); ok {
		t.Errorf("ofereceu atualização sem versão nova: %v", r.tipos())
	}
}

// A ordem é atualização, versão não testada, usuário, identidade do Git,
// papel de parede, extensões e confirmação.
func TestOrdemDasPerguntas(t *testing.T) {
	s := perguntando(t, cenario{
		sys:         naoTestada(),
		mods:        append(desktop(), modGit...),
		maquina:     maquina{comandos: map[string]string{"id -u -- ana": "1000\n", "gnome-shell --version": "GNOME Shell 48\n"}},
		verificacao: &verificacaoFalsa{incompativeis: incompativeis},
		preparo:     sessao.Preparo{Interativo: true, Versao: "v5.0.0", NovaVersao: "v5.1.0", PapeisDeParede: fundos},
	})
	r := respondedor{respostas: map[sessao.TipoPergunta]sessao.Resposta{
		sessao.PerguntaUsuario:       {Usuario: "ana"},
		sessao.PerguntaPapelDeParede: {PapelDeParede: fundos[0]},
	}}

	r.responderTodas(t, s)

	want := []sessao.TipoPergunta{
		sessao.PerguntaAtualizacao, sessao.PerguntaVersaoNaoTestada, sessao.PerguntaUsuario,
		sessao.PerguntaIdentidadeGit, sessao.PerguntaPapelDeParede, sessao.PerguntaExtensoes, sessao.PerguntaConfirmacao,
	}
	if !slices.Equal(r.tipos(), want) {
		t.Errorf("perguntas %v, queria %v", r.tipos(), want)
	}
}

// Antes de a seleção ser confirmada (o checklist da TUI), a sessão só faz
// as perguntas que não dependem dela.
func TestPerguntasDaSelecaoEsperamAConfirmacao(t *testing.T) {
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{Familia: sysinfo.Ubuntu},
		Modulos: desktop(),
		Host:    comShell("48"),
		Getenv:  func(string) string { return "" },
		Preparo: sessao.Preparo{Usuario: "ana", Interativo: true, PapeisDeParede: fundos},
	})
	s.MarcarTodos()

	if _, ok := s.Proxima(); ok || s.Impedida() {
		t.Fatalf("perguntou antes da confirmação da seleção (impedida %v)", s.Impedida())
	}
	s.SelecaoConfirmada()
	if p, ok := s.Proxima(); !ok || p.Tipo != sessao.PerguntaPapelDeParede {
		t.Errorf("depois da confirmação: pergunta %v (ok %v), queria a do papel de parede", p.Tipo, ok)
	}
}

// Ao confirmar o checklist de novo (a TUI volta da confirmação para ele),
// as perguntas que dependem da seleção são recalculadas: o papel de parede
// marcado de novo volta a ser perguntado, e as extensões não se repetem nem
// são verificadas outra vez.
func TestSelecaoConfirmadaRecalculaAsPerguntas(t *testing.T) {
	v := &verificacaoFalsa{incompativeis: incompativeis}
	s := perguntando(t, cenario{maquina: comShell("48"), verificacao: v, preparo: sessao.Preparo{Usuario: "ana", Interativo: true, PapeisDeParede: fundos}})
	responder := func(tipo sessao.TipoPergunta, r sessao.Resposta) {
		t.Helper()
		if p, ok := s.Proxima(); !ok || p.Tipo != tipo {
			t.Fatalf("próxima pergunta %v (ok %v), queria %v", p.Tipo, ok, tipo)
		}
		if err := s.Responder(r); err != nil {
			t.Fatal(err)
		}
	}
	responder(sessao.PerguntaPapelDeParede, sessao.Resposta{})
	responder(sessao.PerguntaExtensoes, sessao.Resposta{Extensoes: []string{"b@y"}})
	if p, _ := s.Proxima(); p.Tipo != sessao.PerguntaConfirmacao {
		t.Fatalf("próxima pergunta %v, queria a confirmação", p.Tipo)
	}

	s.Marcar("papel_parede")
	s.SelecaoConfirmada()

	responder(sessao.PerguntaPapelDeParede, sessao.Resposta{PapelDeParede: fundos[1]})
	responder(sessao.PerguntaExtensoes, sessao.Resposta{Extensoes: []string{"b@y"}})
	p, ok := s.Proxima()
	if !ok || p.Tipo != sessao.PerguntaConfirmacao || !slices.Contains(ids(p.Confirmacao.Modulos), "papel_parede") {
		t.Fatalf("confirmação %+v (ok %v), queria com o papel de parede", p, ok)
	}
	if esc := s.Escolhas(); esc.Wallpaper != fundos[1] || !slices.Equal(esc.ForcarExtensoes, []string{"b@y"}) {
		t.Errorf("escolhas %+v", esc)
	}
	if v.chamadas != 1 {
		t.Errorf("verificou as extensões %d vezes, queria 1", v.chamadas)
	}
}
