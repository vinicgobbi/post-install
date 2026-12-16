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
