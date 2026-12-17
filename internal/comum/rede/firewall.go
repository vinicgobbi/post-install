package rede

import "github.com/vinicgobbi/post-install/internal/core"

// Ufw é o módulo do firewall com o ufw e uma interface gráfica: o gufw ou,
// com plasma, o plasma-firewall (o módulo de firewall das Configurações do
// Plasma, que usa o ufw). Não ativa o firewall nem cria regras.
func Ufw(plasma bool) core.Module {
	return core.Module{
		ID:    "firewall",
		Grupo: core.GrupoRede,
		Title: "Firewall (ufw)",
		Desc:  "Instala o ufw e uma interface gráfica: o gufw (no Kubuntu, o plasma-firewall, das Configurações do Plasma); não ativa o firewall nem cria regras",
		Run: func(c *core.Ctx) error {
			gui := "gufw"
			if plasma {
				gui = "plasma-firewall"
			}
			c.Log.Infof("Instalando o ufw e o %s...", gui)
			if err := c.Pacotes.Instalar(c, nil, "ufw", gui); err != nil {
				return err
			}
			c.Log.Successf("ufw e %s instalados.", gui)
			return nil
		},
	}
}
