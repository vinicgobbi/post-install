// Package ubuntu é o Ubuntu (e o Kubuntu): apt, os repositórios .list e
// .sources, e a base do Linux Mint e do Zorin OS.
package ubuntu

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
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
			err := step(
				func() error { return pacotes.AtualizarListas(c) },
				func() error { return pacotes.AptGet(c, "upgrade", "-y", "--with-new-pkgs") },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("Sistema atualizado.")
			return nil
		},
	}
}

// Limpeza remove os órfãos e limpa o cache do APT.
func Limpeza() core.Module {
	return core.Module{
		ID:    "limpeza",
		Grupo: core.GrupoFinalizacao,
		Title: "Limpeza final",
		Desc:  "Remove pacotes órfãos e limpa o cache do APT",
		Run: func(c *core.Ctx) error {
			return sistema.Limpar(c, pacotes.ComandoAptGet("autoremove", "-y"), pacotes.ComandoAptGet("clean"), sistema.ReiniciarGrupos)
		},
	}
}
