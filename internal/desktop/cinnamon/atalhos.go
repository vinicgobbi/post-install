package cinnamon

import (
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Atalhos aplica Config/cinnamon/atalhos.dconf. O Cinnamon guarda os atalhos
// em outro lugar e em outro formato que o GNOME (o binding é uma lista), daí
// o arquivo próprio. A captura é do Flameshot no X11: no Cinnamon, o portal
// ignora o modo interativo do Gradia e devolve a tela inteira. No Wayland,
// os atalhos caem na captura padrão do Cinnamon.
func Atalhos() core.Module {
	return core.Module{
		ID:    "atalhos",
		Grupo: core.GrupoDesktop,
		Title: "Atalhos do Cinnamon",
		Desc:  "Aplica Config/cinnamon/atalhos.dconf: Print e Shift+Super+S abrem o Flameshot no X11 (no Wayland, a captura padrão do Cinnamon) e Super+L bloqueia a tela",
		Run:   aplicarAtalhos,
	}
}

// aplicarAtalhos carrega o arquivo de Config/ no dconf do Cinnamon, depois
// de garantir o Flameshot, que os atalhos chamam.
func aplicarAtalhos(c *core.Ctx) error {
	conf := c.Config(core.ArqAtalhosCinnamon)
	if !c.FileExists(conf) {
		c.Log.Warnf("%s não encontrado: pulando atalhos.", conf)
		return nil
	}
	if err := garantir(c, "flameshot", "flameshot"); err != nil {
		return err
	}
	if err := c.AsUser("set -e\n" + usuario.BackupDconf("/org/cinnamon/") + "dconf load /org/cinnamon/ < " + shQuote(conf)); err != nil {
		return err
	}
	c.Log.Successf("Atalhos do Cinnamon aplicados.")
	return nil
}
