package main

import (
	"bufio"
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/plain"
	"github.com/vinicgobbi/post-install/internal/plataforma"
	"github.com/vinicgobbi/post-install/internal/sessao"
)

// selecionar faz a seleção inicial de uma sessão com todos os módulos de
// todas as distribuições e devolve os IDs marcados e os avisos.
func selecionar(t *testing.T, pedido sessao.SelecaoInicial) (marcados, avisos []string, err error) {
	t.Helper()
	all := plataforma.Todos()
	var conhecidos []string
	for _, m := range all {
		conhecidos = append(conhecidos, m.ID)
	}
	s := sessao.Nova(sessao.Config{Modulos: all, Conhecidos: conhecidos})
	avisos, err = s.SelecionarInicial(pedido)
	for _, m := range s.Selecionados() {
		marcados = append(marcados, m.ID)
	}
	return marcados, avisos, err
}

// Com a entrada encerrada (Ctrl+D) na pergunta do usuário, promptUser
// devolve em vez de sair com os.Exit, que pularia os defer (o WorkDir e os
// logs).
func TestPromptUserEntradaEncerrada(t *testing.T) {
	antigo := stdin
	defer func() { stdin = antigo }()
	stdin = bufio.NewReader(strings.NewReader(""))
	var buf bytes.Buffer
	if u, ok := promptUser(&plain.Printer{W: &buf}, "", func(string) error { return nil }); ok || u != "" {
		t.Errorf("promptUser = %q, %v; esperado vazio e falso", u, ok)
	}
}

// O comando para repetir mantém as opções da execução, troca o --modules e
// o --skip pelos módulos que não terminaram e acrescenta o --user escolhido
// na pergunta.
func TestMontarRepetir(t *testing.T) {
	casos := []struct {
		args []string
		user string
		want string
	}{
		{nil, "ana", "sudo /opt/pi/post-install --user ana --modules go,node"},
		{[]string{"--no-tui", "--modules", "go,mise,node", "--yes"}, "ana", "sudo /opt/pi/post-install --no-tui --yes --user ana --modules go,node"},
		{[]string{"-skip=flatpaks_jogos", "--user", "bia", "--wallpaper", "praia azul.jpg"}, "bia", "sudo /opt/pi/post-install --user bia --wallpaper 'praia azul.jpg' --modules go,node"},
		{[]string{"--user=bia", "--modules=go"}, "bia", "sudo /opt/pi/post-install --user=bia --modules go,node"},
	}
	for _, cc := range casos {
		if got := montarRepetir("/opt/pi/post-install", cc.args, cc.user, []string{"go", "node"}); got != cc.want {
			t.Errorf("montarRepetir(%q) = %q, esperado %q", cc.args, got, cc.want)
		}
	}
	if got := comandoRepetir("ana", nil); got != "" {
		t.Errorf("sem módulos a repetir: %q", got)
	}
}

// O modo texto só usa cores num terminal e sem o NO_COLOR.
func TestUsarCor(t *testing.T) {
	for _, cc := range []struct {
		terminal bool
		noColor  string
		want     bool
	}{{true, "", true}, {true, "1", false}, {true, "0", false}, {false, "", false}} {
		if got := usarCor(cc.terminal, cc.noColor); got != cc.want {
			t.Errorf("usarCor(%v, %q) = %v", cc.terminal, cc.noColor, got)
		}
	}
}

// Os IDs renomeados continuam valendo em --modules e --skip, com um aviso.
func TestIDsAntigos(t *testing.T) {
	all := plataforma.Todos()
	idx := map[string]int{}
	for i, m := range all {
		idx[m.ID] = i
	}
	for antigo, novo := range core.IDsAntigos {
		if _, ok := idx[novo]; !ok {
			t.Errorf("o ID novo %q (de %q) não existe", novo, antigo)
			continue
		}
		if _, ok := idx[antigo]; ok {
			t.Errorf("o ID antigo %q ainda é de um módulo", antigo)
		}
		marcados, avisos, err := selecionar(t, sessao.SelecaoInicial{Perfil: core.PerfilEssencial, Modulos: antigo})
		if err != nil || !slices.Contains(marcados, novo) || len(avisos) != 1 {
			t.Errorf("--modules %s: err = %v, %s marcado = %v, avisos = %q", antigo, err, novo, slices.Contains(marcados, novo), avisos)
		}
		marcados, _, err = selecionar(t, sessao.SelecaoInicial{Perfil: core.PerfilCompleto, Pular: antigo})
		if err != nil || slices.Contains(marcados, novo) {
			t.Errorf("--skip %s: err = %v, %s marcado = %v", antigo, err, novo, slices.Contains(marcados, novo))
		}
	}
}

// Com os módulos de verdade: sem --modules, o perfil decide; com ele, só
// os módulos dados.
func TestSelecaoInicialPerfil(t *testing.T) {
	ids, _, err := selecionar(t, sessao.SelecaoInicial{Perfil: core.PerfilEssencial})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"atualizacao", "ferramentas", "flatpaks", "papel_parede", "limpeza"} {
		if !slices.Contains(ids, id) {
			t.Errorf("essencial sem %s: %v", id, ids)
		}
	}
	for _, id := range []string{"go", "tailscale", "shell", "remover_libreoffice", "menu_apps"} {
		if slices.Contains(ids, id) {
			t.Errorf("essencial com %s: %v", id, ids)
		}
	}
	if ids, _, _ := selecionar(t, sessao.SelecaoInicial{Perfil: core.PerfilDev, Pular: "go"}); !slices.Contains(ids, "mise") || slices.Contains(ids, "go") || slices.Contains(ids, "deploy_dev") {
		t.Errorf("dev com --skip go: %v", ids)
	}
	if ids, _, _ := selecionar(t, sessao.SelecaoInicial{Perfil: core.PerfilEssencial, Modulos: "shell,go"}); !slices.Equal(ids, []string{"shell", "go"}) {
		t.Errorf("--modules ignora o perfil: %v", ids)
	}
}

// A pasta de configuração: a dada, a Config/ ao lado do binário ou, sem
// ela, a GNOME/ das versões até a 4.0.0.
func TestPastaConfig(t *testing.T) {
	for _, cc := range []struct {
		nome   string
		dada   string
		pastas []string
		want   string
		legada bool
	}{
		{"pacote novo", "", []string{"/p/Config", "/p/GNOME"}, "/p/Config", false},
		{"atualizado por uma versão antiga", "", []string{"/p/GNOME"}, "/p/GNOME", true},
		{"sem nenhuma", "", nil, "/p/Config", false},
		{"dada no formato novo", "/x", []string{"/x", "/x/gnome"}, "/x", false},
		{"dada no formato antigo", "/x", []string{"/x"}, "/x", true},
		{"dada que não existe", "/x", nil, "/x", false},
	} {
		ehPasta := func(p string) bool { return slices.Contains(cc.pastas, p) }
		dir, legada := pastaConfig("/p", cc.dada, ehPasta)
		if dir != cc.want || legada != cc.legada {
			t.Errorf("%s: (%q, %v), esperado (%q, %v)", cc.nome, dir, legada, cc.want, cc.legada)
		}
	}
}
