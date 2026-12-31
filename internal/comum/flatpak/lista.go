package flatpak

import (
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// InstalarLista garante o Flatpak e o Flathub e instala os apps e os de fora
// do Flathub (config.FlatpaksRef), sem mexer na loja de apps da distribuição.
func InstalarLista(c *core.Ctx, apps []string) error {
	c.Log.Infof("Configurando Flatpak e instalando apps...")
	if err := step(
		func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
		func() error { return Flathub(c) },
		func() error { return Instalar(c, apps...) },
		func() error { return InstalarRefs(c, config.FlatpaksRef...) },
		func() error { RichPresence(c); return nil },
	); err != nil {
		return err
	}
	c.Log.Successf("Aplicativos Flatpak instalados.")
	return nil
}

// Jogos é o módulo dos Flatpaks de jogos; flathub é o cadastro do Flathub da
// distribuição.
func Jogos(flathub func(*core.Ctx) error) core.Module {
	return core.Module{
		ID:    "flatpaks_jogos",
		Grupo: core.GrupoAplicativos,
		Title: "Flatpaks de jogos",
		Desc:  "Steam, Heroic Games Launcher, ProtonPlus e PrismLauncher",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando Flatpaks de jogos...")
			if err := step(
				func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
				func() error { return flathub(c) },
				func() error { return Instalar(c, config.FlatpaksJogos...) },
			); err != nil {
				return err
			}
			c.Log.Successf("Flatpaks de jogos instalados.")
			return nil
		},
	}
}
