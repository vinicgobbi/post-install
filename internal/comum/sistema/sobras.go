package sistema

import (
	"fmt"

	"github.com/vinicgobbi/post-install/internal/core"
)

// SudoersAUR é o sudoers que as versões anteriores criavam durante a
// instalação do AUR (o pacman sem senha para o usuário, para o paru). Não é
// mais criado, mas pode ter sobrado de uma execução interrompida: veja
// LimparSobras.
const SudoersAUR = "/etc/sudoers.d/90-post-install-aur"

// sobras são arquivos que o programa cria só durante um passo e remove no
// fim dele, mas que ficam para trás se a execução morrer no meio (terminal
// fechado, SIGKILL, queda de energia): o defer não roda.
var sobras = []struct{ caminho, motivo string }{
	{SudoersAUR, "liberava o pacman sem senha para o usuário durante a instalação do AUR"},
}

// LimparSobras remove, no início de cada execução, o que uma execução
// anterior interrompida pode ter deixado no sistema. Vale em toda
// distribuição: a máquina pode ter rodado uma versão anterior, e o que sobrou
// não depende de qual módulo vai rodar agora.
func LimparSobras(c *core.Ctx) error {
	for _, s := range sobras {
		if !c.FileExists(s.caminho) {
			continue
		}
		c.Log.Warnf("Removendo %s, que sobrou de uma execução interrompida (%s).", s.caminho, s.motivo)
		if err := c.RemoveAll(s.caminho); err != nil {
			return fmt.Errorf("não foi possível remover %s: %w", s.caminho, err)
		}
	}
	return nil
}
