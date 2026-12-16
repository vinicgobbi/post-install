package silverblue

import (
	"github.com/vinicgobbi/post-install/internal/comum/sistema"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Atualizacao baixa a atualização do sistema: o rpm-ostree prepara um
// deployment novo, que vale no próximo boot. Os Flatpaks vão junto.
func Atualizacao() core.Module {
	return core.Module{
		ID:    "atualizacao",
		Grupo: core.GrupoSistema,
		Title: "Atualizar sistema",
		Desc:  "Baixa a atualização do sistema (rpm-ostree upgrade, vale a partir do próximo boot) e atualiza os Flatpaks",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Atualizando o sistema (rpm-ostree) e os Flatpaks...")
			err := step(
				func() error { return c.Run("rpm-ostree", "upgrade") },
				func() error { return c.Run("flatpak", "update", "-y") },
			)
			if err != nil {
				return err
			}
			c.Log.Successf("Flatpaks atualizados; a atualização do sistema vale a partir do próximo boot.")
			return nil
		},
	}
}

// Limpeza remove os runtimes Flatpak sem uso e limpa o cache do rpm-ostree
// (e o do dnf, na box).
func Limpeza() core.Module {
	return core.Module{
		ID:    "limpeza",
		Grupo: core.GrupoFinalizacao,
		Title: "Limpeza final",
		Desc:  "Remove os runtimes Flatpak sem uso e limpa o cache do rpm-ostree (e o do dnf, na box " + NomeBox + ")",
		Run: func(c *core.Ctx) error {
			if TemBox(c) {
				if err := NaBox(c).Run("dnf", "clean", "all"); err != nil {
					c.Log.Warnf("Não foi possível limpar o cache do dnf na box %s: %v", NomeBox, err)
				}
			}
			return sistema.Limpar(c, []string{"flatpak", "uninstall", "--unused", "-y"}, []string{"rpm-ostree", "cleanup", "-m"},
				"Reinicie a máquina para entrar no sistema atualizado pelo rpm-ostree e aplicar as mudanças de grupo.")
		},
	}
}
