package modules

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
)

var atualizacao = Module{
	ID:    "atualizacao",
	Grupo: GrupoSistema,
	Title: "Atualizar sistema",
	Desc:  "Roda o upgrade completo de pacotes do sistema",
	Run: func(c *Ctx) error {
		c.Log.Infof("Atualizando pacotes do sistema...")
		err := step(
			func() error { return c.Run("apt", "update") },
			func() error { return c.Run("apt", "upgrade", "-y") },
		)
		if err != nil {
			return err
		}
		c.Log.Successf("Sistema atualizado.")
		return nil
	},
	Arch: &Variante{
		Run: func(c *Ctx) error {
			c.Log.Infof("Atualizando pacotes do sistema...")
			if err := c.Run("pacman", "-Syu", "--noconfirm"); err != nil {
				return err
			}
			c.Log.Successf("Sistema atualizado.")
			return nil
		},
	},
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			c.Log.Infof("Atualizando pacotes do sistema...")
			if err := c.Run("dnf", "upgrade", "--refresh", "-y"); err != nil {
				return err
			}
			c.Log.Successf("Sistema atualizado.")
			return nil
		},
	},
	// O rpm-ostree prepara um deployment novo, que vale no próximo boot.
	Silverblue: &Variante{
		Desc: "Baixa a atualização do sistema (rpm-ostree upgrade, vale a partir do próximo boot) e atualiza os Flatpaks",
		Run: func(c *Ctx) error {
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
	},
}

var limpeza = Module{
	ID:    "limpeza",
	Grupo: GrupoFinalizacao,
	Title: "Limpeza final",
	Desc:  "Remove pacotes órfãos e limpa o cache do APT",
	Run: func(c *Ctx) error {
		return limpar(c, []string{"apt", "autoremove", "-y"}, []string{"apt", "clean"})
	},
	// "pacman -Qdtq" sai com erro quando não há órfãos.
	Arch: &Variante{
		Desc: "Remove pacotes órfãos e limpa o cache do pacman",
		Run: func(c *Ctx) error {
			var orfaos []string
			if out, err := c.Output("pacman", "-Qdtq"); err == nil && strings.TrimSpace(out) != "" {
				orfaos = append([]string{"pacman", "-Rns", "--noconfirm"}, strings.Fields(out)...)
			}
			return limpar(c, orfaos, []string{"pacman", "-Sc", "--noconfirm"})
		},
	},
	Fedora: &Variante{
		Desc: "Remove pacotes órfãos e limpa o cache do dnf",
		Run: func(c *Ctx) error {
			return limpar(c, []string{"dnf", "autoremove", "-y"}, []string{"dnf", "clean", "all"})
		},
	},
	Silverblue: &Variante{
		Desc: "Remove os runtimes Flatpak sem uso e limpa o cache do rpm-ostree (e o do dnf, na box " + silverblue.NomeBox + ")",
		Run: func(c *Ctx) error {
			if silverblue.TemBox(c) {
				if err := silverblue.NaBox(c).Run("dnf", "clean", "all"); err != nil {
					c.Log.Warnf("Não foi possível limpar o cache do dnf na box %s: %v", silverblue.NomeBox, err)
				}
			}
			return limpar(c, []string{"flatpak", "uninstall", "--unused", "-y"}, []string{"rpm-ostree", "cleanup", "-m"})
		},
	},
}

// limpar remove os órfãos (orfaos nil = nada a remover), limpa o cache do
// gerenciador de pacotes e o diretório de trabalho desta execução.
func limpar(c *Ctx, orfaos, cache []string) error {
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
	c.Log.Successf("Instalação finalizada com sucesso!")
	if ehAtomico(c) {
		c.Log.Infof("Reinicie a máquina para entrar no sistema atualizado pelo rpm-ostree e aplicar as mudanças de grupo.")
		return nil
	}
	c.Log.Infof("Recomenda-se reiniciar a máquina para aplicar as mudanças de grupo e kernel.")
	return nil
}
