package cachyos

import "github.com/vinicgobbi/post-install/internal/core"

// FirefoxThunderbird instala o Firefox e o Thunderbird.
func FirefoxThunderbird() core.Module {
	return core.Module{
		ID:    "firefox_thunderbird",
		Grupo: core.GrupoAplicativos,
		Title: "Firefox e Thunderbird",
		Desc:  "Firefox e Thunderbird pelos pacotes dos repositórios oficiais",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Firefox e o Thunderbird...")
			if err := c.Pacotes.Instalar(c, nil, "firefox", "thunderbird"); err != nil {
				return err
			}
			c.Log.Successf("Firefox e Thunderbird instalados pelos repositórios oficiais.")
			return nil
		},
	}
}
