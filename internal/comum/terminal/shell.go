// Package terminal tem as peças dos módulos de terminal que mais de uma
// distribuição usa: as ferramentas, o Zsh e os dotfiles.
package terminal

import (
	"fmt"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// ConfigurarShell instala os pacotes, põe o Zsh como shell padrão e aplica
// os dotfiles.
func ConfigurarShell(c *core.Ctx, dotfiles repo.Pin, pkgs ...string) error {
	c.Log.Infof("Configurando o Zsh e os dotfiles para %s...", c.User)
	if err := c.Pacotes.Instalar(c, nil, pkgs...); err != nil {
		return err
	}

	// chsh só aceita contas presentes de fato em /etc/passwd; contas de
	// domínio (AD/LDAP via sssd/winbind) resolvem por NSS, mas não estão
	// no arquivo. A resolução restrita à fonte "files" distingue os casos.
	if c.Probe("getent", "-s", "files", "passwd", c.User) {
		zsh, err := c.LookPath("zsh")
		if err != nil {
			return fmt.Errorf("zsh não encontrado: %w", err)
		}
		if err := c.Run("chsh", "-s", zsh, c.User); err != nil {
			return err
		}
	} else {
		c.Log.Warnf("'%s' é uma conta de domínio (AD/LDAP), não local: pulando 'chsh' (não dá para trocar o shell padrão por aqui nesse caso).", c.User)
	}

	if err := c.AsUser(ScriptDotfiles(dotfiles)); err != nil {
		return err
	}
	c.Log.Successf("Zsh e dotfiles configurados para %s.", c.User)
	return nil
}

// ScriptDotfiles aplica os dotfiles (commit fixado) como o usuário.
func ScriptDotfiles(dotfiles repo.Pin) string {
	return "set -e\ndir=$(mktemp -d)\ntrap 'rm -rf \"$dir\"' EXIT\n" +
		repo.ClonarFixado(dotfiles.Repo, dotfiles.Commit, `"$dir"`) +
		`bash "$dir/bootstrap.sh"` + "\n"
}

// Shell é o módulo do Zsh e dos dotfiles; pkgs são os pacotes que cada
// distribuição precisa (o Fedora acrescenta o util-linux, que traz o chsh).
func Shell(dotfiles repo.Pin, pkgs ...string) core.Module {
	return core.Module{
		ID:    "shell",
		Grupo: core.GrupoTerminal,
		Title: "Zsh e dotfiles",
		Desc:  "Zsh como shell padrão e os dotfiles pessoais (Oh My Zsh, plugins, tema, fontes e configurações)",
		Run: func(c *core.Ctx) error {
			return ConfigurarShell(c, dotfiles, pkgs...)
		},
	}
}
