package dev

import (
	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/core"
)

// DeployDev é o módulo do deploy-dev. Ele se instala sozinho (install copia
// para ~/.local/bin e põe a pasta no PATH) e depois se atualiza sozinho a
// partir das releases.
func DeployDev() core.Module {
	return core.Module{
		ID:    "deploy_dev",
		Grupo: core.GrupoDesenvolvimento,
		Title: "deploy-dev",
		Desc:  "CLI do deploy-tools que gera e valida o workflow de deploy dos projetos (github.com/vinicgobbi/deploy-tools)",
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o deploy-dev (última release do deploy-tools)...")
			const repo = "vinicgobbi/deploy-tools"
			bin, err := release.UltimoAsset(c, repo, func(n string) bool { return n == "deploy-dev-linux-amd64" })
			if err != nil {
				return err
			}
			sum, err := release.UltimoAsset(c, repo, func(n string) bool { return n == "deploy-dev-linux-amd64.sha256" })
			if err != nil {
				return err
			}
			dest := c.Temp("deploy-dev-linux-amd64")
			if err := release.Baixar(c, bin, dest); err != nil {
				return err
			}
			if !c.DryRun {
				if err := release.ConferirSHA256(c, sum.URL, dest); err != nil {
					return err
				}
			}
			// O binário baixado é do root; o usuário copia para um temporário
			// dele para poder marcar como executável.
			if err := c.AsUser(`set -e
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
install -m 0755 ` + shQuote(dest) + ` "$dir/deploy-dev"
"$dir/deploy-dev" install --add-to-path
`); err != nil {
				return err
			}
			c.Log.Successf("deploy-dev instalado em ~/.local/bin para %s.", c.User)
			return nil
		},
	}
}
