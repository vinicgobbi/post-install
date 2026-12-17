package pacotes

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/runner"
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
	curto := strings.Join(append([]string{"apt-get"}, args...), " ")
	var ec *runner.ErroComando
	if errors.As(err, &ec) && c.Ctx.Err() == nil {
		return &runner.ErroComando{Desc: curto, Err: ec.Err, Saida: ec.Saida}
	}
	causa := errors.Unwrap(err)
	if err == nil || c.Ctx.Err() != nil || causa == nil {
		return err
	}
	return fmt.Errorf("%s: %w", curto, causa)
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

// Quantas vezes e de quanto em quanto tempo o update é repetido quando um
// espelho está no meio da sincronização: até uns 5 minutos, o bastante para
// a maioria das sincronizações terminar.
const (
	tentativasEspelho = 6
	esperaEspelho     = time.Minute
)

// sinaisEspelho são os textos com que o apt-get update (com LC_ALL=C)
// avisa que um arquivo do espelho não bate com o Release, o que acontece
// quando o espelho está no meio da sincronização.
var sinaisEspelho = []string{"Mirror sync in progress", "Hash Sum mismatch"}

// AtualizarListas roda o apt-get update. Se ele falhar com o lock das listas
// ocupado por outro programa, ou com um espelho no meio da sincronização,
// espera e tenta de novo. O LC_ALL=C deixa as mensagens do apt em inglês,
// para reconhecer a do espelho.
func AtualizarListas(c *core.Ctx) error {
	return atualizarListas(c,
		func() error { return AptGetEnv(c, []string{"LC_ALL=C"}, "update") },
		func() bool { return listasTravadas(c) },
		func(d time.Duration) error { return esperar(c, d) },
	)
}

// atualizarListas é o AtualizarListas com o comando, a consulta do lock e a
// espera trocáveis nos testes. Cada motivo tem a sua conta de tentativas.
func atualizarListas(c *core.Ctx, update func() error, travadas func() bool, esperar func(time.Duration) error) error {
	lock, espelho := 0, 0
	for {
		err := update()
		if err == nil || c.Ctx.Err() != nil {
			return err
		}
		var espera time.Duration
		switch {
		case travadas():
			if lock++; lock == tentativasListas {
				return err
			}
			if lock == 1 {
				c.Log.Infof("Outro programa está atualizando as listas do apt (ex.: a atualização automática); aguardando até %d minutos...", int((time.Duration(tentativasListas) * esperaListas).Minutes()))
			}
			espera = esperaListas
		case espelhoSincronizando(err):
			if espelho++; espelho == tentativasEspelho {
				return err
			}
			c.Log.Warnf("Um espelho do apt está no meio da sincronização; tentando de novo em %d s (%d de %d)...", int(esperaEspelho.Seconds()), espelho+1, tentativasEspelho)
			espera = esperaEspelho
		default:
			return err
		}
		if err := esperar(espera); err != nil {
			return err
		}
	}
}

// espelhoSincronizando diz se a saída do apt-get update que falhou avisa que
// um espelho está no meio da sincronização.
func espelhoSincronizando(err error) bool {
	var ec *runner.ErroComando
	if !errors.As(err, &ec) {
		return false
	}
	for _, sinal := range sinaisEspelho {
		if strings.Contains(ec.Saida, sinal) {
			return true
		}
	}
	return false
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
