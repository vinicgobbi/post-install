// Package appimage instala AppImages das releases do GitHub para o usuário.
package appimage

import (
	"fmt"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// script instala um AppImage baixado (%[1]s) como
// ~/Applications/<ID>.AppImage (%[2]s) e cria o atalho do menu a partir do
// .desktop e do ícone de dentro dele. O --appimage-extract não precisa do
// FUSE.
const script = `set -e
dir="$HOME/Applications"
app="$dir/%[2]s.AppImage"
mkdir -p "$dir" "$HOME/.local/share/applications" "$HOME/.local/share/icons"
install -m 0755 %[1]s "$app"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
"$app" --appimage-extract >/dev/null
desk=$(ls squashfs-root/*.desktop 2>/dev/null | head -n 1)
if [ -z "$desk" ]; then
  echo "O AppImage não traz um .desktop: atalho não criado."
  exit 0
fi
icone="$HOME/.local/share/icons/%[2]s.png"
if head -c 256 squashfs-root/.DirIcon 2>/dev/null | grep -q '<svg'; then
  icone="$HOME/.local/share/icons/%[2]s.svg"
fi
cp -L squashfs-root/.DirIcon "$icone" 2>/dev/null || icone=%[2]s
sed -e "s|^Exec=[^ ]*|Exec=$app|" -e "s|^Icon=.*|Icon=$icone|" -e '/^TryExec=/d' \
  "$desk" > "$HOME/.local/share/applications/%[2]s.desktop"
update-desktop-database "$HOME/.local/share/applications" 2>/dev/null || true
`

// Instalar baixa o AppImage da última release do app, conferindo o
// SHA-256 publicado pelo GitHub, e o instala para o usuário.
func Instalar(c *core.Ctx, app config.AppImage) error {
	c.Log.Infof("Instalando o %s (última release de %s)...", app.Nome, app.Repo)
	a, err := release.UltimoAsset(c, app.Repo, func(n string) bool {
		return strings.HasPrefix(n, app.ID+"-") && strings.HasSuffix(n, app.Sufixo)
	})
	if err != nil {
		return err
	}
	dest := c.Temp(a.Name)
	if err := release.Baixar(c, a, dest); err != nil {
		return err
	}
	// O arquivo baixado é do root; o usuário o copia para a pasta dele.
	if err := c.AsUser(fmt.Sprintf(script, shQuote(dest), app.ID)); err != nil {
		return err
	}
	c.Log.Successf("%s instalado em ~/Applications/%s.AppImage.", app.Nome, app.ID)
	return nil
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// AppImages é o módulo dos AppImages da lista (config.AppImages).
func AppImages() core.Module {
	return core.Module{
		ID:    "appimages",
		Grupo: core.GrupoAplicativos,
		Title: "AppImages",
		Desc:  "ArtCraft Launcher, da última release no GitHub (SHA-256 conferido), em ~/Applications e com atalho no menu de apps",
		// O FUSE 2 que os AppImages usam vem com as ferramentas de terminal.
		Deps: []string{"ferramentas"},
		Run: func(c *core.Ctx) error {
			for _, app := range config.AppImages {
				if err := Instalar(c, app); err != nil {
					return err
				}
			}
			c.Log.Successf("AppImages instalados.")
			return nil
		},
	}
}
