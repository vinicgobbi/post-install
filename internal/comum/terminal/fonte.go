package terminal

import (
	"fmt"

	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/core"
)

// A Nerd Font do módulo shell: os ícones do "ls" (eza --icons, nos aliases
// do autor) são glifos dela. Basta estar instalada: o fontconfig a usa para
// os glifos que faltarem na fonte do terminal.
const (
	repoNerdFonts  = "ryanoasis/nerd-fonts"
	assetNerdFont  = "FiraCode.tar.xz"
	pastaNerdFont  = "FiraCode"
	scriptNerdFont = `set -e
dir="$HOME/.local/share/fonts/` + pastaNerdFont + `"
mkdir -p "$dir"
tar -xJf %s -C "$dir"
if command -v fc-cache >/dev/null 2>&1; then fc-cache -f "$dir" >/dev/null; fi
`
)

// InstalarNerdFont baixa a FiraCode Nerd Font da última release das Nerd
// Fonts (SHA-256 conferido) e a instala em ~/.local/share/fonts. Só no
// host: quem desenha os glifos é o terminal dele, inclusive para a box.
// Sem ela o shell funciona, só os ícones do ls viram quadrados: uma falha
// vira aviso.
func InstalarNerdFont(c *core.Ctx) {
	if err := instalarNerdFont(c); err != nil {
		c.Log.Warnf("Não foi possível instalar a FiraCode Nerd Font (os ícones do ls ficam sem desenho): %v", err)
	}
}

func instalarNerdFont(c *core.Ctx) error {
	a, err := release.UltimoAsset(c, repoNerdFonts, func(n string) bool { return n == assetNerdFont })
	if err != nil {
		return err
	}
	dest := c.Temp(a.Name)
	if err := release.Baixar(c, a, dest); err != nil {
		return err
	}
	// O arquivo baixado é do root; o usuário o extrai na pasta dele.
	if err := c.AsUser(fmt.Sprintf(scriptNerdFont, shQuote(dest))); err != nil {
		return err
	}
	c.Log.Successf("FiraCode Nerd Font instalada em ~/.local/share/fonts/%s.", pastaNerdFont)
	return nil
}
