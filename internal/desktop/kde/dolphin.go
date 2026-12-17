package kde

import (
	"github.com/vinicgobbi/post-install/internal/comum/projetos"
	"github.com/vinicgobbi/post-install/internal/core"
)

// scriptServiceMenus grava os service menus do usuário em
// ~/.local/share/kio/servicemenus (o Plasma 6 só carrega os executáveis):
// abrir no VSCode e copiar os caminhos, um por linha, com o wl-copy no
// Wayland ou o xclip no X11 (por um script auxiliar, como no Nemo).
const scriptServiceMenus = `set -e
menus="$HOME/.local/share/kio/servicemenus"
aux="$HOME/.local/share/post-install"
mkdir -p "$menus" "$aux"
cat > "$aux/copiar-caminho.sh" <<'ACAO'
#!/bin/sh
# Copia os caminhos recebidos, um por linha (service menu do post-install).
if [ -n "${WAYLAND_DISPLAY:-}" ] && command -v wl-copy >/dev/null 2>&1; then
    printf '%s\n' "$@" | head -c -1 | wl-copy
else
    printf '%s\n' "$@" | head -c -1 | xclip -selection clipboard
fi
ACAO
chmod 0755 "$aux/copiar-caminho.sh"
cat > "$menus/post-install-vscode.desktop" <<'ACAO'
[Desktop Entry]
Type=Service
MimeType=all/all;
Actions=abrirVSCode

[Desktop Action abrirVSCode]
Name=Abrir com o VSCode
Icon=visual-studio-code
Exec=code %F
ACAO
cat > "$menus/post-install-copiar-caminho.desktop" <<ACAO
[Desktop Entry]
Type=Service
MimeType=all/all;
Actions=copiarCaminho

[Desktop Action copiarCaminho]
Name=Copiar caminho
Icon=edit-copy
Exec=$aux/copiar-caminho.sh %F
ACAO
chmod 0755 "$menus/post-install-vscode.desktop" "$menus/post-install-copiar-caminho.desktop"
`

// Dolphin adiciona ao Dolphin as mesmas opções que o Nautilus ganha (abrir
// com o VSCode e copiar caminho), como service menus, e cria a pasta de
// projetos. É o nautilus do KDE.
func Dolphin() core.Module {
	return core.Module{
		ID:    "nautilus",
		Grupo: core.GrupoDesktop,
		Title: "Dolphin: VSCode, copiar caminho e Projetos",
		Desc:  "Adiciona 'Abrir com o VSCode' e 'Copiar caminho' ao menu de contexto do Dolphin (service menus) e cria a pasta Projetos (diretório XDG)",
		Run:   instalarServiceMenus,
	}
}

func instalarServiceMenus(c *core.Ctx) error {
	c.Log.Infof("Adicionando as ações do VSCode e de copiar caminho ao Dolphin...")
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, "wl-clipboard", "xclip") },
		func() error { return c.AsUser(scriptServiceMenus) },
		func() error { return c.AsUser(projetos.Script) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Service menus do Dolphin instalados e pasta de projetos criada.")
	return nil
}
