package cachyos

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Mirrors reordena as listas de mirrors do Arch e do CachyOS pela velocidade
// medida nesta rede, com o cachyos-rate-mirrors que o CachyOS traz.
func Mirrors() core.Module {
	return core.Module{
		ID:    "mirrors",
		Grupo: core.GrupoSistema,
		Title: "Otimizar mirrors",
		Desc:  "Reordena os mirrors do Arch e do CachyOS pela velocidade medida nesta rede (cachyos-rate-mirrors)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Classificando os mirrors do Arch e do CachyOS (cachyos-rate-mirrors)...")
			err := step(
				func() error { return pacotes.Garantir(c, "cachyos-rate-mirrors", "cachyos-rate-mirrors") },
				func() error { return c.Run("cachyos-rate-mirrors") },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("Mirrors do pacman reordenados pela velocidade medida agora.")
			return nil
		},
	}
}
