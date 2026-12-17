package fedora

import "github.com/vinicgobbi/post-install/internal/core"

// FirefoxThunderbird instala o Firefox e o Thunderbird.
//
// No Fedora os dois já são RPM dos repositórios oficiais (sem snap): o
// Firefox vem no Workstation, e o Thunderbird só falta instalar.
func FirefoxThunderbird() core.Module {
	return core.Module{
		ID:    "firefox_thunderbird",
		Grupo: core.GrupoAplicativos,
		Title: "Firefox e Thunderbird",
		Desc:  "Firefox e Thunderbird pelos pacotes RPM do Fedora",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Firefox e o Thunderbird (RPM do Fedora)...")
			if err := c.Pacotes.Instalar(c, nil, "firefox", "thunderbird"); err != nil {
				return err
			}
			c.Log.Successf("Firefox e Thunderbird instalados pelos pacotes do Fedora.")
			return nil
		},
	}
}
