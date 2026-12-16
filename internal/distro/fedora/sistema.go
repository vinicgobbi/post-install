// Package fedora é o Fedora Workstation (e o Fedora KDE): dnf e os .repo, e a
// base do que roda na distrobox do Silverblue.
package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Atualizacao roda o upgrade completo dos pacotes.
func Atualizacao() core.Module {
	return core.Module{
		ID:    "atualizacao",
		Grupo: core.GrupoSistema,
		Title: "Atualizar sistema",
		Desc:  "Roda o upgrade completo de pacotes do sistema",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Atualizando pacotes do sistema...")
			if err := c.Run("dnf", "upgrade", "--refresh", "-y"); err != nil {
				return err
			}
			c.Log.Successf("Sistema atualizado.")
			return nil
		},
	}
}

// Limpeza remove os órfãos e limpa o cache do dnf.
func Limpeza() core.Module {
	return core.Module{
		ID:    "limpeza",
		Grupo: core.GrupoFinalizacao,
		Title: "Limpeza final",
		Desc:  "Remove pacotes órfãos e limpa o cache do dnf",
		Run: func(c *core.Ctx) error {
			return sistema.Limpar(c, []string{"dnf", "autoremove", "-y"}, []string{"dnf", "clean", "all"}, sistema.ReiniciarGrupos)
		},
	}
}
