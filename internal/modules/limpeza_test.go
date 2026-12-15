package modules

import (
	"context"
	"errors"
	"testing"

	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// Depois do Ctrl+C, o contexto da execução está cancelado e nenhum comando
// roda; os de c.limpeza() precisam rodar mesmo assim (ex.: voltar o
// plasmashell), sem mexer no Ctx original.
func TestLimpezaIgnoraCancelamento(t *testing.T) {
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := &Ctx{Runner: &runner.Runner{Ctx: ctx, Log: log}}

	if err := c.Run("true"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run com o contexto cancelado = %v, esperado context.Canceled", err)
	}
	cl, fim := c.limpeza()
	defer fim()
	if err := cl.Run("true"); err != nil {
		t.Fatalf("Run na limpeza = %v, esperado nil", err)
	}
	if _, ok := cl.Runner.Ctx.Deadline(); !ok {
		t.Error("o contexto da limpeza não tem prazo")
	}
	if c.Runner.Ctx != ctx || cl.Runner == c.Runner {
		t.Error("c.limpeza() alterou o Ctx original")
	}
}
