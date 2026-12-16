package pacotes

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/vinicgobbi/post-install/internal/core"
)

// opcoesApt valem em todo apt-get:
//   - espera até 10 minutos pelo lock do dpkg, em vez de falhar na hora: logo
//     depois da instalação do sistema, o unattended-upgrades costuma estar
//     rodando;
//   - numa atualização, mantém sem perguntar o arquivo de configuração que o
//     usuário alterou (confold) e aceita o do pacote se ele não foi alterado
//     (confdef). Sem terminal, a pergunta do dpkg pararia o upgrade.
//
// O apt-get, e não o apt, porque a interface do apt não é estável em scripts
// (ele mesmo avisa).
var opcoesApt = []string{
	"-o", "DPkg::Lock::Timeout=600",
	"-o", "Dpkg::Options::=--force-confdef",
	"-o", "Dpkg::Options::=--force-confold",
}

// AptGet roda o apt-get com as opções fixas (veja opcoesApt).
func AptGet(c *core.Ctx, args ...string) error {
	return AptGetEnv(c, nil, args...)
}

// AptGetEnv é AptGet com variáveis de ambiente extras (ex.: ACCEPT_EULA=Y).
// O erro mostra o comando sem as opções fixas, que encheriam a linha do
// resumo (o log mostra o comando inteiro).
func AptGetEnv(c *core.Ctx, env []string, args ...string) error {
	cmd := ComandoAptGet(args...)
	err := c.RunEnv(env, cmd[0], cmd[1:]...)
	causa := errors.Unwrap(err)
	if err == nil || c.Ctx.Err() != nil || causa == nil {
		return err
	}
	return fmt.Errorf("%s: %w", strings.Join(append([]string{"apt-get"}, args...), " "), causa)
}

// ComandoAptGet é a linha do apt-get com as opções fixas e os args dados,
// para quem recebe o comando como lista (ex.: sistema.Limpar).
func ComandoAptGet(args ...string) []string {
	return append(append([]string{"apt-get"}, opcoesApt...), args...)
}

// listasLock é o lock que o apt-get update segura. O DPkg::Lock::Timeout não
// vale para ele (conferido no apt 2.8 e no 3.2): o update falha na hora se o
// apt-daily estiver atualizando as listas.
const listasLock = "/var/lib/apt/lists/lock"

// Quantas vezes e de quanto em quanto tempo o update é repetido enquanto o
// lock das listas estiver ocupado: até 10 minutos, como o do dpkg.
const (
	tentativasListas = 60
	esperaListas     = 10 * time.Second
)

// AtualizarListas roda o apt-get update. Se ele falhar com o lock das listas
// ocupado por outro programa, espera e tenta de novo.
func AtualizarListas(c *core.Ctx) error {
	return atualizarListas(c,
		func() error { return AptGet(c, "update") },
		func() bool { return listasTravadas(c) },
		func() error { return esperar(c, esperaListas) },
	)
}

// atualizarListas é o AtualizarListas com o comando, a consulta do lock e a
// espera trocáveis nos testes.
func atualizarListas(c *core.Ctx, update func() error, travadas func() bool, esperar func() error) error {
	for i := 1; ; i++ {
		err := update()
		if err == nil || c.Ctx.Err() != nil || i == tentativasListas || !travadas() {
			return err
		}
		if i == 1 {
			c.Log.Infof("Outro programa está atualizando as listas do apt (ex.: a atualização automática); aguardando até %d minutos...", int((time.Duration(tentativasListas) * esperaListas).Minutes()))
		}
		if err := esperar(); err != nil {
			return err
		}
	}
}

// listasTravadas diz se algum processo segura o lock das listas do apt. O
// lslocks é do util-linux, essencial no Ubuntu e derivados.
func listasTravadas(c *core.Ctx) bool {
	out, err := c.Output("lslocks", "--noheadings", "--output", "PATH")
	if err != nil {
		return false
	}
	return slices.Contains(strings.Fields(out), listasLock)
}

// esperar dorme por d, ou até o cancelamento da execução.
func esperar(c *core.Ctx, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-c.Ctx.Done():
		return c.Ctx.Err()
	case <-t.C:
		return nil
	}
}
