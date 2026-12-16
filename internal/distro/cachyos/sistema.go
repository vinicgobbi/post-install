// Package cachyos é o CachyOS (família Arch): pacman e o AUR.
package cachyos

import (
	"strings"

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
			if err := c.Run("pacman", "-Syu", "--noconfirm"); err != nil {
				return err
			}
			c.Log.Successf("Sistema atualizado.")
			return nil
		},
	}
}

// Limpeza remove os órfãos e limpa o cache do pacman. O "pacman -Qdtq" sai
// com erro quando não há órfãos.
func Limpeza() core.Module {
	return core.Module{
		ID:    "limpeza",
		Grupo: core.GrupoFinalizacao,
		Title: "Limpeza final",
		Desc:  "Remove pacotes órfãos e limpa o cache do pacman",
		Run: func(c *core.Ctx) error {
			var orfaos []string
			if out, err := c.Output("pacman", "-Qdtq"); err == nil && strings.TrimSpace(out) != "" {
				orfaos = append([]string{"pacman", "-Rns", "--noconfirm"}, strings.Fields(out)...)
			}
			return sistema.Limpar(c, orfaos, []string{"pacman", "-Sc", "--noconfirm"}, sistema.ReiniciarGrupos)
		},
	}
}
