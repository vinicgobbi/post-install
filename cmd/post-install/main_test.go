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
)

func TestInitialSelection(t *testing.T) {
	all := plataforma.Todos()
	// Uma distribuição onde só "go" e "mise" existem.
	var parcial []core.Module
	for _, m := range all {
		if m.ID == "go" || m.ID == "mise" {
			parcial = append(parcial, m)
		}
	}

	sel, avisos, err := initialSelection(all, "", "")
	if err != nil || len(avisos) != 0 || slices.Contains(sel, false) {
		t.Errorf("sem flags: todos marcados, sem avisos (sel %v, avisos %v, err %v)", sel, avisos, err)
	}

	sel, avisos, err = initialSelection(parcial, "go,podman", "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sel, []bool{false, true}) && !slices.Equal(sel, []bool{true, false}) {
		t.Errorf("só o go deveria ficar marcado: %v", sel)
	}
	if len(avisos) != 1 {
		t.Errorf("podman indisponível deveria gerar um aviso: %v", avisos)
	}

	if _, _, err := initialSelection(parcial, "", "nao_existe"); err == nil {
		t.Error("um ID que não existe em nenhuma distribuição deveria ser erro")
	}
}

// Com a entrada encerrada (Ctrl+D) na pergunta do usuário, promptUser
// devolve em vez de sair com os.Exit, que pularia os defer (o WorkDir e os
// logs).
func TestPromptUserEntradaEncerrada(t *testing.T) {
	antigo := stdin
	defer func() { stdin = antigo }()
	stdin = bufio.NewReader(strings.NewReader(""))
	var buf bytes.Buffer
	if u, ok := promptUser(&plain.Printer{W: &buf}, ""); ok || u != "" {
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
		sel, avisos, err := initialSelection(all, antigo, "")
		if err != nil || !sel[idx[novo]] || len(avisos) != 1 {
			t.Errorf("--modules %s: err = %v, %s marcado = %v, avisos = %q", antigo, err, novo, sel[idx[novo]], avisos)
		}
		sel, _, err = initialSelection(all, "", antigo)
		if err != nil || sel[idx[novo]] {
			t.Errorf("--skip %s: err = %v, %s marcado = %v", antigo, err, novo, sel[idx[novo]])
		}
	}
}
