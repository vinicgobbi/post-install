// Package appimage instala AppImages das releases do GitHub para o usuário.
package appimage

import (
	"fmt"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// script instala um AppImage baixado (%[1]s) como o Gear Lever o integraria,
// para o app aparecer nele: o arquivo <arquivo>.appimage (%[2]s) na pasta de
// AppImages, o ícone em .icons/ e o atalho do menu com o TryExec, por onde o
// Gear Lever reconhece os apps. A pasta é a configurada no Gear Lever ou, sem
// configuração, a padrão dele. Não usa o "--integrate" do Gear Lever porque
// ele põe a versão no nome do app e, repetido, cria outra cópia. O
// --appimage-extract não precisa do FUSE.
//
// No fim, tira o que as versões anteriores deste módulo criavam com o ID do app
// (%[3]s), para o app não ficar duplicado no menu. %[4]s é o nome do app.
const script = `set -e
conf="$HOME/.var/app/it.mijorus.gearlever/config/glib-2.0/settings/keyfile"
dir=$(sed -n "s/^appimages-default-folder='\(.*\)'$/\1/p" "$conf" 2>/dev/null | tail -n 1) || true
dir=${dir:-"~/AppImages"}
case $dir in "~"*) dir="$HOME${dir#?}" ;; esac
app="$dir/%[2]s.appimage"
menu="$HOME/.local/share/applications"
atalho="$menu/%[2]s.desktop"
limpar_antigo() {
  if grep -qsF "Exec=$HOME/Applications/%[3]s.AppImage" "$menu/%[3]s.desktop"; then
    rm -f "$menu/%[3]s.desktop" "$HOME/.local/share/icons/%[3]s.png" "$HOME/.local/share/icons/%[3]s.svg"
    rm -f "$HOME/Applications/%[3]s.AppImage"
  fi
  update-desktop-database "$menu" 2>/dev/null || true
}
if cmp -s %[1]s "$app" && grep -qsxF "TryExec=$app" "$atalho"; then
  echo "$app já está na última versão."
  limpar_antigo
  exit 0
fi
mkdir -p "$dir/.icons" "$menu"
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
icone="$dir/.icons/%[2]s"
exe=$app
case $app in *" "*) exe="\"$app\"" ;; esac
cp -L squashfs-root/.DirIcon "$icone" 2>/dev/null || icone=applications-other
sed -e '/^TryExec=/d' -e '/^X-AppImage-Name=/d' \
  -e "s|^Exec=[^ ]*|Exec=env DESKTOPINTEGRATION=1 $exe|" -e "s|^Icon=.*|Icon=$icone|" \
  -e "s|^\[Desktop Entry\]|&\nTryExec=$app\nX-AppImage-Name=%[4]s|" "$desk" > "$atalho"
limpar_antigo
`

// arquivo é o nome que o Gear Lever dá ao arquivo de um app: o nome dele em
// minúsculas, com _ no lugar dos espaços.
func arquivo(nome string) string {
	return strings.ReplaceAll(strings.ToLower(nome), " ", "_")
}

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
	if err := c.AsUser(fmt.Sprintf(script, shQuote(dest), arquivo(app.Nome), app.ID, app.Nome)); err != nil {
		return err
	}
	c.Log.Successf("%s instalado (%s.appimage, na pasta do Gear Lever).", app.Nome, arquivo(app.Nome))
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
		Desc:  "ArtCraft Launcher, da última release no GitHub (SHA-256 conferido), na pasta do Gear Lever (~/AppImages, se ele não tiver outra configurada) e com atalho no menu de apps",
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
