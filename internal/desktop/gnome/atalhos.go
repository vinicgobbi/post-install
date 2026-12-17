package gnome

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Gradia é o app de captura de tela dos atalhos do GNOME.
const Gradia = "be.alexandervanhee.gradia"

// aplicarAtalhos carrega o arquivo arq de Config/ no caminho do dconf dado,
// depois de garantir o app de captura que os atalhos chamam.
func aplicarAtalhos(c *core.Ctx, arquivo, caminho, desktop string, garantirCaptura func(*core.Ctx) error) error {
	conf := c.Config(arquivo)
	if !c.FileExists(conf) {
		c.Log.Warnf("%s não encontrado: pulando atalhos.", conf)
		return nil
	}
	if err := garantirCaptura(c); err != nil {
		return err
	}
	if err := c.AsUser("set -e\n" + usuario.BackupDconf(caminho) + "dconf load " + caminho + " < " + shQuote(conf)); err != nil {
		return err
	}
	c.Log.Successf("Atalhos do %s aplicados.", desktop)
	return nil
}

// garantirGradia instala o Gradia, que os atalhos do GNOME chamam no Print.
func garantirGradia(c *core.Ctx, flathub func(*core.Ctx) error) error {
	return flatpak.Garantir(c, Gradia, "Gradia", flathub)
}

// Atalhos aplica Config/gnome/atalhos.dconf, com o Gradia na captura de tela.
// flathub cadastra o Flathub, de onde vem o Gradia (veja flatpak.Garantir).
func Atalhos(flathub func(*core.Ctx) error) core.Module {
	return core.Module{
		ID:    "atalhos",
		Grupo: core.GrupoDesktop,
		Title: "Atalhos do GNOME",
		Desc:  "Aplica Config/gnome/atalhos.dconf: Print e Shift+Super+S abrem o Gradia, gravação de tela em Shift+Super+R e volume de 2 em 2%",
		Run: func(c *core.Ctx) error {
			return aplicarAtalhos(c, core.ArqAtalhosGNOME, "/org/gnome/", "GNOME", func(c *core.Ctx) error { return garantirGradia(c, flathub) })
		},
	}
}
