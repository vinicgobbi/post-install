package silverblue

import "github.com/vinicgobbi/post-install/internal/core"

// FirefoxThunderbird instala o Firefox e o Thunderbird.
//
// O Firefox vem na imagem do Silverblue (RPM); o Thunderbird, não.
func FirefoxThunderbird() core.Module {
	return core.Module{
		ID:    "firefox_thunderbird",
		Grupo: core.GrupoAplicativos,
		Title: "Firefox e Thunderbird",
		Desc:  "Thunderbird pelo Flatpak (o Firefox já vem na imagem do Silverblue; sem ele, também pelo Flatpak)",
		Run: func(c *core.Ctx) error {
			if c.Pacotes.Instalado(c, "firefox") {
				c.Log.Infof("O Firefox já vem na imagem do Silverblue.")
				return InstalarFlatpaks(c, "Thunderbird", "org.mozilla.Thunderbird")
			}
			return InstalarFlatpaks(c, "Firefox e Thunderbird", "org.mozilla.firefox", "org.mozilla.Thunderbird")
		},
	}
}
