package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/plain"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// maquinaVazia é uma máquina falsa sem arquivos, em que toda consulta falha.
type maquinaVazia struct{}

func (maquinaVazia) Consultar(string, []string) ([]byte, []byte, error) {
	return nil, nil, errors.New("sem resposta na máquina falsa")
}
func (maquinaVazia) LookPath(string) (string, error) { return "", exec.ErrNotFound }
func (maquinaVazia) FS() fs.FS                       { return fstest.MapFS{} }
func (maquinaVazia) Transport() http.RoundTripper    { return nil }

// modoTexto roda o modo texto com a sessão preparada com pr (papel de
// parede e extensões marcados, com o GNOME Shell 48 e as extensões
// incompatíveis exts) e a entrada dada; devolve o código de saída,
// o que saiu (sem a linha do sistema detectado), as escolhas e os módulos
// que chegaram à execução (nil = não executou).
func modoTexto(t *testing.T, pr sessao.Preparo, exts []sessao.Extensao, entrada string) (code int, saida string, esc core.Escolhas, mods []string) {
	t.Helper()
	antigo := stdin
	defer func() { stdin = antigo }()
	stdin = bufio.NewReader(strings.NewReader(entrada))
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	s := sessao.Nova(sessao.Config{
		Sys:     &sysinfo.Info{},
		Log:     log,
		DryRun:  true,
		Host:    maquinaVazia{},
		Modulos: []core.Module{{ID: "papel_parede", Title: "Papel de parede"}, {ID: "extensoes", Title: "Extensões"}},
		Getenv:  func(string) string { return "" },
		VerificarExtensoes: func(*runner.Runner) (string, []sessao.Extensao, error) {
			return "48", exts, nil
		},
		Preparo: pr,
	})
	s.MarcarTodos()
	var buf bytes.Buffer
	start := func(_ context.Context, e core.Escolhas, ms []core.Module, _ func(any)) []engine.Result {
		esc = e
		mods = []string{}
		for _, m := range ms {
			mods = append(mods, m.ID)
		}
		return nil
	}
	code = runPlain(&sysinfo.Info{}, s, nil, &plain.Printer{W: &buf}, start)
	_, saida, _ = strings.Cut(buf.String(), "\n")
	return code, saida, esc, mods
}

var fundosTeste = []string{"/fundos/praia.jpg", "/fundos/serra.jpg"}

// Sem terminal, as perguntas sem flag viram os mesmos avisos de antes.
func TestModoTextoSemTerminal(t *testing.T) {
	code, saida, esc, mods := modoTexto(t, sessao.Preparo{
		Usuario: "ana", PapeisDeParede: fundosTeste,
	}, []sessao.Extensao{{UUID: "a@x", MaiorShell: "45"}}, "")

	want := `[!] Sem terminal interativo e sem --wallpaper: o papel de parede não será alterado.
[*] Verificando a compatibilidade das extensões do GNOME...
[!] Extensões sem versão compatível com o GNOME Shell 48: não serão instaladas automaticamente.
[!]   - a@x (suporta até o GNOME 45); use --force-extensions para instalar mesmo assim.
[!] Entrada não é um terminal interativo: executando todos os módulos (exceto os de --skip).
[*] Módulos selecionados:
  - Papel de parede
  - Extensões
`
	if code != 0 || saida != want {
		t.Errorf("código %d, saída:\n%s\nqueria:\n%s", code, saida, want)
	}
	if esc.User != "ana" || esc.Wallpaper != "" || len(esc.ForcarExtensoes) != 0 || strings.Join(mods, ",") != "papel_parede,extensoes" {
		t.Errorf("escolhas %+v, módulos %q", esc, mods)
	}
}

func TestModoTextoSemTerminalESemUsuario(t *testing.T) {
	code, saida, _, mods := modoTexto(t, sessao.Preparo{}, nil, "")

	want := "[-] Sem terminal interativo: informe o usuário com --user NOME.\n"
	if code != 1 || saida != want || mods != nil {
		t.Errorf("código %d, executou %q, saída:\n%s\nqueria:\n%s", code, mods, saida, want)
	}
}

// No terminal, "não alterar" o papel de parede o tira da execução.
func TestModoTextoNoTerminal(t *testing.T) {
	code, saida, esc, mods := modoTexto(t, sessao.Preparo{
		Usuario: "ana", Interativo: true, PapeisDeParede: fundosTeste,
	}, []sessao.Extensao{{UUID: "a@x", MaiorShell: "45"}}, "0\ns\ns\n")

	want := `[?] Qual papel de parede deseja aplicar?
  1) praia.jpg
  2) serra.jpg
  0) Não alterar o papel de parede
[?] Número: [*] Verificando a compatibilidade das extensões do GNOME...
[!] Extensões sem versão compatível com o GNOME Shell 48: não serão instaladas automaticamente.
[*] Módulos selecionados:
  - Extensões
`
	if code != 0 || saida != want {
		t.Errorf("código %d, saída:\n%s\nqueria:\n%s", code, saida, want)
	}
	if esc.Wallpaper != "" || strings.Join(esc.ForcarExtensoes, ",") != "a@x" || strings.Join(mods, ",") != "extensoes" {
		t.Errorf("escolhas %+v, módulos %q", esc, mods)
	}
}

// No modo texto, Enter mantém o valor atual, uma resposta inválida repete a
// pergunta, e sem nome (ou com o fim da entrada) nada muda.
func TestPromptIdentidadeGit(t *testing.T) {
	atual := core.IdentidadeGit{Nome: "Ana", Email: "ana@exemplo.test"}
	casos := map[string]struct {
		atual   core.IdentidadeGit
		entrada string
		want    core.IdentidadeGit
	}{
		"mantém":         {atual, "\n\n", atual},
		"troca o e-mail": {atual, "\nnova@exemplo.test\n", core.IdentidadeGit{Nome: "Ana", Email: "nova@exemplo.test"}},
		"não configura":  {core.IdentidadeGit{}, "\n", core.IdentidadeGit{}},
		"repete":         {core.IdentidadeGit{}, "Ana\nana\nAna\nana@exemplo.test\n", atual},
		"fim da entrada": {atual, "Bia\n", core.IdentidadeGit{}},
	}
	antigo := stdin
	defer func() { stdin = antigo }()
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			stdin = bufio.NewReader(strings.NewReader(c.entrada))
			var got core.IdentidadeGit
			promptIdentidadeGit(&plain.Printer{W: &bytes.Buffer{}}, c.atual, func(id core.IdentidadeGit) error {
				got = id
				return id.Conferir()
			})
			if got != c.want {
				t.Errorf("identidade %q, queria %q", got, c.want)
			}
		})
	}
}
