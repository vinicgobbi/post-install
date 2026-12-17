// Package sistema tem o que os módulos de sistema de todas as distribuições
// fazem igual.
package sistema

import "github.com/vinicgobbi/post-install/internal/core"

// ReiniciarGrupos é o aviso de reinício no fim da execução, para as
// distribuições que aplicam as mudanças na hora.
const ReiniciarGrupos = "Recomenda-se reiniciar a máquina para aplicar as mudanças de grupo e kernel."

// Limpar remove os órfãos (orfaos nil = nada a remover), limpa o cache do
// gerenciador de pacotes e o diretório de trabalho desta execução, e termina
// com o aviso de reinício.
func Limpar(c *core.Ctx, orfaos, cache []string, reiniciar string) error {
	c.Log.Infof("Limpando o sistema...")
	err := step(
		func() error {
			if len(orfaos) == 0 {
				return nil
			}
			return c.Run(orfaos[0], orfaos[1:]...)
		},
		func() error { return c.Run(cache[0], cache[1:]...) },
	)
	if err != nil {
		return err
	}

	// Os clones feitos como usuário usam mktemp e se apagam sozinhos; aqui
	// só sobra o diretório de trabalho desta execução (o main também o
	// remove ao sair, isto só libera o espaço mais cedo).
	if err := c.RemoveAll(c.WorkDir); err != nil {
		c.Log.Warnf("Não foi possível remover %s: %v", c.WorkDir, err)
	}
	// O resultado da execução inteira fica com o resumo do engine: a limpeza
	// roda mesmo quando um módulo anterior falhou.
	c.Log.Successf("Limpeza concluída.")
	c.Log.Infof("%s", reiniciar)
	return nil
}

// step encadeia passos, parando no primeiro erro (como o "set -e" do bash).
func step(fns ...func() error) error {
	for _, fn := range fns {
		if err := fn(); err != nil {
			return err
		}
	}
	return nil
}
