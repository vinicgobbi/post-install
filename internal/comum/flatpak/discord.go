package flatpak

import (
	"github.com/vinicgobbi/post-install/internal/config"
	"github.com/vinicgobbi/post-install/internal/core"
)

// scriptRichPresence deixa o socket do Discord do Flatpak no caminho padrão
// ($XDG_RUNTIME_DIR/discord-ipc-0), em que os programas de fora do Flatpak o
// procuram. O $XDG_RUNTIME_DIR some no logout: quem recria o link a cada
// login é o systemd-tmpfiles do usuário.
//
// Fora da sessão (sem o systemd do usuário rodando), o link que o "enable"
// criaria é feito à mão, e o do socket fica para o próximo login. O "L" não
// troca um discord-ipc-0 que já exista.
//
// https://github.com/flathub/com.discordapp.Discord/wiki/Rich-Precense-(discord-rpc)
const scriptRichPresence = `set -e
conf="$HOME/.config/user-tmpfiles.d/discord-rpc.conf"
mkdir -p "$(dirname "$conf")"
echo 'L %t/discord-ipc-0 - - - - app/` + config.Discord + `/discord-ipc-0' > "$conf"
if ! systemctl --user enable systemd-tmpfiles-setup.service 2>/dev/null; then
  dir="$HOME/.config/systemd/user/basic.target.wants"
  mkdir -p "$dir"
  ln -sf /usr/lib/systemd/user/systemd-tmpfiles-setup.service "$dir/systemd-tmpfiles-setup.service"
fi
if [ -n "${XDG_RUNTIME_DIR:-}" ]; then
  systemd-tmpfiles --user --create "$conf"
fi
`

// RichPresence faz o Rich Presence do Discord do Flatpak funcionar com os
// programas de fora dele (editores, jogos nativos...). É um complemento: se
// falhar, só avisa.
func RichPresence(c *core.Ctx) {
	c.Log.Infof("Configurando o Rich Presence do Discord para %s...", c.User)
	if err := c.AsUser(scriptRichPresence); err != nil {
		c.Log.Warnf("Não foi possível configurar o Rich Presence do Discord: %v", err)
	}
}
