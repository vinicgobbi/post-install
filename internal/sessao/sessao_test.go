package sessao_test

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// maquina é uma máquina falsa só com os arquivos e as consultas dados.
type maquina struct {
	arquivos fstest.MapFS
	// comandos é a saída de cada consulta que dá certo, pela linha de
	// comando ("id -u -- ana"); as demais falham.
	comandos map[string]string
	// erros é o erro de cada consulta que não chega a rodar, pela linha de
	// comando (ex.: o binário não existe).
	erros map[string]error
}

func (m maquina) Consultar(name string, args []string) ([]byte, []byte, error) {
	linha := strings.Join(append([]string{name}, args...), " ")
	if out, ok := m.comandos[linha]; ok {
		return []byte(out), nil, nil
	}
	if err, ok := m.erros[linha]; ok {
		return nil, nil, err
	}
	return nil, nil, errors.New("sem resposta na máquina falsa")
}
func (m maquina) LookPath(name string) (string, error) { return "", exec.ErrNotFound }
func (m maquina) FS() fs.FS                            { return m.arquivos }
func (m maquina) Transport() http.RoundTripper         { return nil }

// registro guarda o log da execução, uma linha por entrada.
type registro struct {
	mu     sync.Mutex
	linhas []string
}

func (r *registro) logger(t *testing.T) *runlog.Logger {
	t.Helper()
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	log.SetSink(func(e runlog.Entry) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.linhas = append(r.linhas, e.Text)
	})
	return log
}

// posicao devolve o índice da primeira linha que contém trecho (-1 = nenhuma).
func (r *registro) posicao(trecho string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, l := range r.linhas {
		if strings.Contains(l, trecho) {
			return i
		}
	}
	return -1
}

// modulo é um módulo de teste com o título "Módulo <id>".
func modulo(id string, run func(c *core.Ctx) error, deps ...string) core.Module {
	return core.Module{ID: id, Title: "Módulo " + id, Deps: deps, Run: run}
}

// nada é o Run de um módulo que sempre conclui.
func nada(*core.Ctx) error { return nil }

// novaSessao é uma sessão em dry-run, numa máquina falsa com os arquivos dados.
func novaSessao(t *testing.T, reg *registro, arquivos fstest.MapFS) *sessao.Sessao {
	t.Helper()
	return sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{Familia: sysinfo.Ubuntu},
		Distro:  core.Distro{Nome: "teste"},
		Log:     reg.logger(t),
		DryRun:  true,
		WorkDir: "/tmp/post-install-teste",
		Host:    maquina{arquivos: arquivos},
	})
}

func TestLimpaSobrasAntesDosModulos(t *testing.T) {
	var reg registro
	s := novaSessao(t, &reg, fstest.MapFS{
		strings.TrimPrefix(sistema.SudoersAUR, "/"): {Data: []byte("ana ALL=(ALL) NOPASSWD: /usr/bin/pacman\n")},
	})

	s.Executar(context.Background(), core.Escolhas{User: "ana"}, []core.Module{modulo("a", nada)}, func(any) {})

	sobra, passo := reg.posicao("Removendo "+sistema.SudoersAUR), reg.posicao("Módulo a")
	if sobra < 0 {
		t.Fatalf("a sobra %s não foi removida; log: %q", sistema.SudoersAUR, reg.linhas)
	}
	if passo < 0 || sobra > passo {
		t.Errorf("a sobra foi removida na linha %d, depois do módulo (linha %d)", sobra, passo)
	}
}

func TestExecutaPeloEngine(t *testing.T) {
	var reg registro
	s := novaSessao(t, &reg, fstest.MapFS{})
	mods := []core.Module{
		modulo("base", func(*core.Ctx) error { return errors.New("quebrou") }),
		modulo("depende", nada, "base"),
		modulo("solto", nada),
	}
	var eventos []any

	res := s.Executar(context.Background(), core.Escolhas{User: "ana"}, mods, func(ev any) { eventos = append(eventos, ev) })

	want := []engine.Status{engine.Failed, engine.Skipped, engine.Done}
	if len(res) != len(want) {
		t.Fatalf("%d resultados, queria %d", len(res), len(want))
	}
	for i, st := range want {
		if res[i].Status != st {
			t.Errorf("%s: status %v, queria %v", res[i].Module.ID, res[i].Status, st)
		}
	}
	// A repetição roda de novo o que falhou e o que foi pulado por causa dele.
	if got := engine.NaoConcluidos(res); !slices.Equal(got, []string{"base", "depende"}) {
		t.Errorf("a repetição rodaria %q, queria [base depende]", got)
	}
	if len(eventos) == 0 {
		t.Fatal("nenhum evento chegou")
	}
	if fim, ok := eventos[len(eventos)-1].(engine.FinishedEvent); !ok || len(fim.Results) != len(mods) {
		t.Errorf("o último evento não é o fim da execução: %#v", eventos[len(eventos)-1])
	}
}

// pacotesFalsos marca de onde veio o gerenciador de pacotes.
type pacotesFalsos struct{ nome string }

func (pacotesFalsos) Instalar(*core.Ctx, []string, ...string) error { return nil }
func (pacotesFalsos) Instalado(*core.Ctx, string) bool              { return false }

func TestContextoLevaEscolhasEDistro(t *testing.T) {
	var reg registro
	s := sessao.Nova(sessao.Config{
		Sys:       &sysinfo.Info{Familia: sysinfo.Fedora},
		Distro:    core.Distro{Nome: "teste", Pacotes: pacotesFalsos{"dnf"}},
		Log:       reg.logger(t),
		DryRun:    true,
		WorkDir:   "/tmp/post-install-teste",
		ConfigDir: "/opt/post-install/Config",
		Host:      maquina{arquivos: fstest.MapFS{}},
	})
	mods := []core.Module{modulo("a", nada)}
	ctx, cancelar := context.WithCancel(context.Background())

	c := s.Contexto(ctx, core.Escolhas{User: "ana", Wallpaper: "/fundos/praia.jpg", ForcarExtensoes: []string{"x@y"}}, mods)

	if c.User != "ana" || c.Wallpaper != "/fundos/praia.jpg" || len(c.ForcarExtensoes) != 1 {
		t.Errorf("escolhas não chegaram: usuário %q, papel de parede %q, extensões %q", c.User, c.Wallpaper, c.ForcarExtensoes)
	}
	if p, ok := c.Pacotes.(pacotesFalsos); !ok || p.nome != "dnf" {
		t.Errorf("Pacotes = %#v, queria o da distro", c.Pacotes)
	}
	if c.Sys.Familia != sysinfo.Fedora || c.ConfigDir != "/opt/post-install/Config" || !c.DryRun {
		t.Errorf("configuração da sessão não chegou: família %v, ConfigDir %q, dry-run %v", c.Sys.Familia, c.ConfigDir, c.DryRun)
	}
	if len(c.Selecionados) != 1 || c.Selecionados[0].ID != "a" {
		t.Errorf("Selecionados = %v", c.Selecionados)
	}
	cancelar()
	if c.Runner.Ctx.Err() == nil {
		t.Error("o contexto dos módulos não foi cancelado junto")
	}
}

// catalogo são módulos de teste de vários grupos: "go" e "mise" de
// desenvolvimento (go depende de mise), "tailscale" de rede, "shell" com
// cuidado e "atualizacao" e "limpeza" de sistema.
func catalogo() []core.Module {
	return []core.Module{
		{ID: "atualizacao", Title: "Atualização", Grupo: core.GrupoSistema},
		{ID: "mise", Title: "Mise", Grupo: core.GrupoDesenvolvimento},
		{ID: "go", Title: "Go", Grupo: core.GrupoDesenvolvimento, Deps: []string{"mise"}},
		{ID: "tailscale", Title: "Tailscale", Grupo: core.GrupoRede},
		{ID: "shell", Title: "Zsh e dotfiles", Grupo: core.GrupoTerminal},
		{ID: "limpeza", Title: "Limpeza", Grupo: core.GrupoSistema},
	}
}

// sessaoCom é uma sessão com os módulos mods disponíveis, sem nenhum
// marcado.
func sessaoCom(t *testing.T, mods []core.Module) *sessao.Sessao {
	t.Helper()
	return selecionada(t, mods, sessao.Inicial{}, sessao.Preparo{})
}

// selecionada é a sessão com os módulos mods disponíveis, a seleção inicial
// ini e o preparo pr.
func selecionada(t *testing.T, mods []core.Module, ini sessao.Inicial, pr sessao.Preparo) *sessao.Sessao {
	t.Helper()
	var reg registro
	return sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{Familia: sysinfo.Ubuntu},
		Distro:  core.Distro{Nome: "teste"},
		Log:     reg.logger(t),
		DryRun:  true,
		WorkDir: "/tmp/post-install-teste",
		Host:    maquina{arquivos: fstest.MapFS{}},
		Modulos: mods,
		Inicial: ini,
		Preparo: pr,
	})
}

// selecionando faz a seleção inicial pedida sobre os módulos mods (conhecidos,
// mais os IDs extras, conhecidos só em outras distribuições) e devolve a
// sessão com ela, os avisos e o erro.
func selecionando(t *testing.T, mods []core.Module, pedido sessao.SelecaoInicial, extras ...string) (*sessao.Sessao, []string, error) {
	t.Helper()
	ini, avisos, err := sessao.SelecionarInicial(mods, append(ids(mods), extras...), pedido)
	return selecionada(t, mods, ini, sessao.Preparo{}), avisos, err
}

// ids são os IDs dos módulos mods, na ordem.
func ids(mods []core.Module) []string {
	var out []string
	for _, m := range mods {
		out = append(out, m.ID)
	}
	return out
}

func TestSelecaoInicialPeloPerfil(t *testing.T) {
	casos := []struct {
		perfil core.Perfil
		want   []string
	}{
		{core.PerfilEssencial, []string{"atualizacao", "limpeza"}},
		{core.PerfilDev, []string{"atualizacao", "mise", "go", "limpeza"}},
		{core.PerfilCompleto, []string{"atualizacao", "mise", "go", "tailscale", "shell", "limpeza"}},
	}
	for _, cc := range casos {
		s, avisos, err := selecionando(t, catalogo(), sessao.SelecaoInicial{Perfil: cc.perfil})
		if err != nil || len(avisos) != 0 {
			t.Errorf("perfil %s: avisos %q, erro %v", cc.perfil, avisos, err)
		}
		if got := ids(s.Selecionados()); !slices.Equal(got, cc.want) {
			t.Errorf("perfil %s: marcados %q, queria %q", cc.perfil, got, cc.want)
		}
	}
}

func TestSelecaoInicialPelasFlags(t *testing.T) {
	casos := []struct {
		nome   string
		pedido sessao.SelecaoInicial
		want   []string
		avisos []string
	}{
		{"--modules ignora o perfil", sessao.SelecaoInicial{Perfil: core.PerfilEssencial, Modulos: "shell, go"}, []string{"go", "shell"}, nil},
		{"--skip desmarca do perfil", sessao.SelecaoInicial{Perfil: core.PerfilDev, Pular: "go"}, []string{"atualizacao", "mise", "limpeza"}, nil},
		{"--modules e --skip", sessao.SelecaoInicial{Perfil: core.PerfilEssencial, Modulos: "go,tailscale", Pular: "tailscale"}, []string{"go"}, nil},
		{"--perfil dado com --modules", sessao.SelecaoInicial{Perfil: core.PerfilDev, PerfilDado: true, Modulos: "limpeza"}, []string{"limpeza"},
			[]string{"Com --modules, o --perfil é ignorado: só os módulos dados ficam marcados."}},
		{"ID de outra distribuição", sessao.SelecaoInicial{Perfil: core.PerfilEssencial, Modulos: "go,camadas"}, []string{"go"},
			[]string{`Módulo "camadas" não está disponível neste sistema: ignorado.`}},
		{"só IDs de outra distribuição não caem no perfil", sessao.SelecaoInicial{Perfil: core.PerfilEssencial, Modulos: "camadas"}, nil,
			[]string{`Módulo "camadas" não está disponível neste sistema: ignorado.`}},
	}
	for _, cc := range casos {
		s, avisos, err := selecionando(t, catalogo(), cc.pedido, "camadas")
		if err != nil {
			t.Errorf("%s: erro %v", cc.nome, err)
			continue
		}
		if !slices.Equal(avisos, cc.avisos) {
			t.Errorf("%s: avisos %q, queria %q", cc.nome, avisos, cc.avisos)
		}
		if got := ids(s.Selecionados()); !slices.Equal(got, cc.want) {
			t.Errorf("%s: marcados %q, queria %q", cc.nome, got, cc.want)
		}
	}
}

func TestSelecaoInicialComIDDesconhecido(t *testing.T) {
	for _, pedido := range []sessao.SelecaoInicial{{Modulos: "go,nao_existe"}, {Pular: "nao_existe"}} {
		_, _, err := selecionando(t, catalogo(), pedido)
		if err == nil || !strings.Contains(err.Error(), `módulo desconhecido: "nao_existe"`) {
			t.Errorf("%+v: erro %v, queria módulo desconhecido", pedido, err)
		}
	}
}

// Os IDs renomeados continuam valendo em --modules e --skip, com um aviso.
func TestSelecaoInicialComIDAntigo(t *testing.T) {
	mods := append(catalogo(), core.Module{ID: "extensoes", Title: "Extensões", Grupo: core.GrupoDesktop})
	aviso := `O módulo "extensoes_gnome" agora se chama "extensoes"; o nome antigo continua valendo.`

	s, avisos, err := selecionando(t, mods, sessao.SelecaoInicial{Modulos: "extensoes_gnome"})
	if err != nil || !slices.Equal(avisos, []string{aviso}) || !slices.Equal(ids(s.Selecionados()), []string{"extensoes"}) {
		t.Errorf("--modules: marcados %q, avisos %q, erro %v", ids(s.Selecionados()), avisos, err)
	}

	s, avisos, err = selecionando(t, mods, sessao.SelecaoInicial{Perfil: core.PerfilCompleto, Pular: "extensoes_gnome"})
	if err != nil || !slices.Equal(avisos, []string{aviso}) || slices.Contains(ids(s.Selecionados()), "extensoes") {
		t.Errorf("--skip: marcados %q, avisos %q, erro %v", ids(s.Selecionados()), avisos, err)
	}
}

// O podman deu lugar ao docker fora do Silverblue: o --modules só avisa, e o
// --skip pula o docker. Onde o podman existe, nada muda.
func TestSelecaoInicialComPodman(t *testing.T) {
	docker := core.Module{ID: "docker", Title: "Docker", Grupo: core.GrupoDesenvolvimento}
	podman := core.Module{ID: "podman", Title: "Podman", Grupo: core.GrupoDesenvolvimento}
	comDocker := append(catalogo(), docker)

	s, avisos, err := selecionando(t, comDocker, sessao.SelecaoInicial{Perfil: core.PerfilDev, Modulos: "podman"}, "podman")
	aviso := `O módulo "podman" deu lugar ao "docker" neste sistema e foi ignorado; para instalar o "docker", use --modules docker.`
	if err != nil || !slices.Equal(avisos, []string{aviso}) || len(s.Selecionados()) != 0 {
		t.Errorf("--modules: marcados %q, avisos %q, erro %v", ids(s.Selecionados()), avisos, err)
	}

	s, avisos, err = selecionando(t, comDocker, sessao.SelecaoInicial{Perfil: core.PerfilDev, Pular: "podman"}, "podman")
	aviso = `O módulo "podman" deu lugar ao "docker" neste sistema: pulando o "docker".`
	if got := ids(s.Selecionados()); err != nil || !slices.Equal(avisos, []string{aviso}) || slices.Contains(got, "docker") || !slices.Contains(got, "go") {
		t.Errorf("--skip: marcados %q, avisos %q, erro %v", got, avisos, err)
	}

	s, avisos, err = selecionando(t, append(catalogo(), podman), sessao.SelecaoInicial{Modulos: "podman"}, "docker")
	if got := ids(s.Selecionados()); err != nil || len(avisos) != 0 || !slices.Equal(got, []string{"podman"}) {
		t.Errorf("no Silverblue: marcados %q, avisos %q, erro %v", got, avisos, err)
	}
}

// cadeia são três módulos em que "app" depende de "lib" e "lib" de "base".
func cadeia() []core.Module {
	return []core.Module{
		{ID: "base", Title: "Base"},
		{ID: "lib", Title: "Lib", Deps: []string{"base"}},
		{ID: "app", Title: "App", Deps: []string{"lib"}},
		{ID: "solto", Title: "Solto"},
	}
}

func TestMarcarPuxaAsDependencias(t *testing.T) {
	s := sessaoCom(t, cadeia())

	puxados := s.Marcar("app")

	if !slices.Equal(puxados, []string{"Lib", "Base"}) {
		t.Errorf("marcados junto: %q, queria [Lib Base]", puxados)
	}
	if got := ids(s.Selecionados()); !slices.Equal(got, []string{"base", "lib", "app"}) {
		t.Errorf("marcados %q", got)
	}
	if !s.Marcado("app") || s.Marcado("solto") {
		t.Errorf("Marcado: app %v, solto %v", s.Marcado("app"), s.Marcado("solto"))
	}
	if puxados := s.Marcar("lib"); len(puxados) != 0 {
		t.Errorf("com as dependências já marcadas, marcou junto %q", puxados)
	}
}

func TestDesmarcarDerrubaOsDependentes(t *testing.T) {
	s := sessaoCom(t, cadeia())
	s.MarcarTodos()

	derrubados := s.Desmarcar("base")

	if !slices.Equal(derrubados, []string{"Lib", "App"}) {
		t.Errorf("desmarcados junto: %q, queria [Lib App]", derrubados)
	}
	if got := ids(s.Selecionados()); !slices.Equal(got, []string{"solto"}) {
		t.Errorf("marcados %q", got)
	}
	s.DesmarcarTodos()
	if got := s.Selecionados(); len(got) != 0 {
		t.Errorf("DesmarcarTodos deixou %q", ids(got))
	}
}

// Uma seleção vinda de --modules pode deixar dependências de fora: a
// confirmação (decidida sem perguntar, sem terminal) as marca, com um aviso
// cada; confirmada de novo, já não há o que avisar.
func TestConfirmacaoCompletaAsDependencias(t *testing.T) {
	ini, _, err := sessao.SelecionarInicial(cadeia(), ids(cadeia()), sessao.SelecaoInicial{Modulos: "app"})
	if err != nil {
		t.Fatal(err)
	}
	s := selecionada(t, cadeia(), ini, sessao.Preparo{Usuario: "ana"})
	s.SelecaoConfirmada()

	_, ok := s.Proxima()

	want := []string{
		"'App' depende de 'Lib': selecionando automaticamente.",
		"'App' depende de 'Base': selecionando automaticamente.",
	}
	if avisos := textosDe(s.Avisos()); ok || !slices.Equal(avisos, want) {
		t.Errorf("perguntou %v, avisos %q; queria só os avisos %q", ok, avisos, want)
	}
	if got := ids(s.Selecionados()); !slices.Equal(got, []string{"base", "lib", "app"}) {
		t.Errorf("marcados %q", got)
	}
	s.SelecaoConfirmada()
	s.Proxima()
	if avisos := s.Avisos(); len(avisos) != 0 {
		t.Errorf("com tudo resolvido, avisou %q", textosDe(avisos))
	}
}

// Com --perfil dado e --modules, o aviso do perfil aparece mesmo que um ID
// seja desconhecido, como antes de a seleção vir para a sessão.
func TestSelecaoInicialComErroMantemAvisoDoPerfil(t *testing.T) {
	_, avisos, err := selecionando(t, catalogo(), sessao.SelecaoInicial{Perfil: core.PerfilDev, PerfilDado: true, Modulos: "apps_gnome,nao_existe"})
	want := []string{"Com --modules, o --perfil é ignorado: só os módulos dados ficam marcados."}
	if err == nil || !slices.Equal(avisos, want) {
		t.Errorf("avisos %q, erro %v; queria %q e erro", avisos, err, want)
	}
}

// repetindo executa, numa sessão com a linha de comando args e o --user
// usuario, os módulos go (que falha), node (que depende dele) e mise (que
// conclui), e devolve o comando para repetir o que não terminou.
func repetindo(t *testing.T, args []string, usuario string) string {
	t.Helper()
	var reg registro
	mods := []core.Module{
		modulo("mise", nada),
		modulo("go", func(*core.Ctx) error { return errors.New("quebrou") }),
		modulo("node", nada, "go"),
	}
	s := sessao.Nova(sessao.Config{
		Sys:        &sysinfo.Info{Familia: sysinfo.Ubuntu},
		Distro:     core.Distro{Nome: "teste"},
		DryRun:     true,
		Host:       maquina{arquivos: fstest.MapFS{}, comandos: map[string]string{"id -u -- " + usuario: "1000\n"}},
		Log:        reg.logger(t),
		WorkDir:    "/tmp/post-install-teste",
		Modulos:    mods,
		Executavel: "/opt/pi/post-install",
		Argumentos: args,
		Preparo:    sessao.Preparo{Usuario: usuario},
	})
	s.MarcarTodos()
	res := s.Executar(context.Background(), s.Escolhas(), s.Selecionados(), func(any) {})
	return s.Repetir(res)
}

// O comando para repetir roda de novo o que falhou e o que foi pulado por
// causa disso, com as opções da execução: troca o --modules e o --skip
// pelos módulos que não terminaram e acrescenta o --user escolhido.
func TestRepetirOQueNaoTerminou(t *testing.T) {
	casos := []struct {
		args    []string
		usuario string
		want    string
	}{
		{nil, "ana", "sudo /opt/pi/post-install --user ana --modules go,node"},
		{[]string{"--no-tui", "--modules", "go,mise,node", "--yes"}, "ana", "sudo /opt/pi/post-install --no-tui --yes --user ana --modules go,node"},
		{[]string{"-skip=flatpaks_jogos", "--user", "bia", "--wallpaper", "praia azul.jpg"}, "bia", "sudo /opt/pi/post-install --user bia --wallpaper 'praia azul.jpg' --modules go,node"},
		{[]string{"--user=bia", "--modules=go"}, "bia", "sudo /opt/pi/post-install --user=bia --modules go,node"},
	}
	for _, c := range casos {
		if got := repetindo(t, c.args, c.usuario); got != c.want {
			t.Errorf("args %q: repetir %q, queria %q", c.args, got, c.want)
		}
	}
}

// Sem nada que não terminou, não há o que repetir.
func TestRepetirSemFalhasNaoMostraComando(t *testing.T) {
	var reg registro
	s := sessao.Nova(sessao.Config{Sys: &sysinfo.Info{}, Log: reg.logger(t), DryRun: true, Host: maquina{arquivos: fstest.MapFS{}},
		Executavel: "/opt/pi/post-install", Preparo: sessao.Preparo{Usuario: "ana"}})

	res := s.Executar(context.Background(), s.Escolhas(), []core.Module{modulo("a", nada)}, func(any) {})

	if got := s.Repetir(res); got != "" {
		t.Errorf("sem falhas, repetir %q", got)
	}
}
