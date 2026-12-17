package cinnamon

import (
	"github.com/vinicgobbi/post-install/internal/comum/projetos"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Nemo: o gerenciador de arquivos do Mint não carrega as extensões em
// Python do Nautilus, então as mesmas opções viram ações do Nemo (arquivos
// .nemo_action do usuário). É o nautilus do Cinnamon.
func Nemo() core.Module {
	return core.Module{
		ID:    "nautilus",
		Grupo: core.GrupoDesktop,
		Title: "Nemo: VSCode, copiar caminho e Projetos",
		Desc:  "Adiciona 'Abrir com o VSCode' e 'Copiar caminho' ao menu de contexto do Nemo (ações do Nemo) e cria a pasta Projetos (diretório XDG e favorito na barra lateral)",
		Run:   instalarAcoesNemo,
	}
}

// scriptAcoesNemo grava as ações do usuário em ~/.local/share/nemo/actions:
// abrir a seleção (ou, clicando no fundo, a pasta atual) no VSCode e copiar
// os caminhos da seleção, um por linha, com o wl-copy no Wayland ou o xclip
// no X11. Quote=double: o Nemo põe cada caminho entre aspas no Exec.
const scriptAcoesNemo = `set -e
dir="$HOME/.local/share/nemo/actions"
mkdir -p "$dir"
cat > "$dir/post-install-vscode.nemo_action" <<'ACAO'
[Nemo Action]
Name=Abrir com o VSCode
Comment=Abre os itens selecionados no Visual Studio Code
Exec=code %F
Icon-Name=vscode
Selection=notnone
Extensions=any;
Quote=double
Dependencies=code;
ACAO
cat > "$dir/post-install-vscode-pasta.nemo_action" <<'ACAO'
[Nemo Action]
Name=Abrir com o VSCode
Comment=Abre a pasta atual no Visual Studio Code
Exec=code %P
Icon-Name=vscode
Selection=none
Extensions=any;
Quote=double
Dependencies=code;
ACAO
cat > "$dir/post-install-copiar-caminho.sh" <<'ACAO'
#!/bin/sh
# Copia os caminhos recebidos, um por linha (ação do Nemo do post-install).
if [ -n "${WAYLAND_DISPLAY:-}" ] && command -v wl-copy >/dev/null 2>&1; then
    printf '%s\n' "$@" | head -c -1 | wl-copy
else
    printf '%s\n' "$@" | head -c -1 | xclip -selection clipboard
fi
ACAO
chmod 0755 "$dir/post-install-copiar-caminho.sh"
cat > "$dir/post-install-copiar-caminho.nemo_action" <<ACAO
[Nemo Action]
Name=Copiar caminho
Comment=Copia o caminho dos itens selecionados
Exec=$dir/post-install-copiar-caminho.sh %F
Icon-Name=edit-copy
Selection=notnone
Extensions=any;
Quote=double
ACAO
`

func instalarAcoesNemo(c *core.Ctx) error {
	c.Log.Infof("Adicionando as ações do VSCode e de copiar caminho ao Nemo...")
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, "wl-clipboard", "xclip") },
		func() error { return c.AsUser(scriptAcoesNemo) },
		func() error { return c.AsUser(projetos.Script) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Ações do Nemo instaladas e pasta de projetos criada.")
	return nil
}
