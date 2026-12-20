package openlogi

import (
	"fmt"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

// IDConfig é o módulo que aplica a configuração do OpenLogi do autor.
const IDConfig = "openlogi_config"

// Onde o OpenLogi lê a configuração. O Flatpak não tem acesso à home do
// host (o manifesto não pede --filesystem): a pasta de configuração dele
// fica dentro de ~/.var/app.
const (
	destinoNativo  = `$HOME/.config/openlogi/config.toml`
	destinoFlatpak = `$HOME/.var/app/` + AppID + `/config/openlogi/config.toml`
)

// pararNativo e retomarNativo param o agente, se estiver rodando, antes da
// cópia e o ligam de novo depois: rodando, ele guarda a configuração que
// tem em memória e desfaria a cópia.
const (
	pararNativo = `ativo=0
if systemctl --user is-active --quiet ` + Servico + ` 2>/dev/null; then
  systemctl --user stop ` + Servico + `
  ativo=1
fi
`
	retomarNativo = `if [ "$ativo" = 1 ]; then
  systemctl --user start ` + Servico + `
fi
`
)

// pararFlatpak fecha o OpenLogi do Flatpak, se estiver aberto. No Flatpak
// não há serviço para religar: o app volta no próximo login (ou ao abri-lo).
const pararFlatpak = `if flatpak ps --columns=application 2>/dev/null | grep -qx ` + AppID + `; then
  flatpak kill ` + AppID + `
  echo "OpenLogi fechado para trocar a configuração: ele volta no próximo login."
fi
`

// scriptConfig copia ORIGEM para DESTINO. Igual, não faz nada (nem para o
// agente); diferente, guarda o anterior num backup datado.
const scriptConfig = `set -e
src=%[1]s
dst="%[2]s"
if [ -e "$dst" ] && cmp -s "$src" "$dst"; then
  echo "A configuração do OpenLogi já é a do autor."
  exit 0
fi
%[3]smkdir -p "$(dirname "$dst")"
if [ -e "$dst" ]; then
  bak="$dst.bak-$(date +%%Y%%m%%d-%%H%%M%%S)"
  mv "$dst" "$bak"
  echo "Backup da configuração anterior: $bak"
fi
cp "$src" "$dst"
%[4]s`

// ScriptConfig aplica, como o usuário, a configuração em origem: no
// OpenLogi do Flatpak ou no do pacote nativo.
func ScriptConfig(origem string, flatpak bool) string {
	destino, parar, retomar := destinoNativo, pararNativo, retomarNativo
	if flatpak {
		destino, parar, retomar = destinoFlatpak, pararFlatpak, ""
	}
	return fmt.Sprintf(scriptConfig, shQuote(origem), destino, parar, retomar)
}

// AplicarConfig copia Config/comum/openlogi/config.toml para a configuração
// do OpenLogi do usuário. Ela vale para o mouse do autor: os dispositivos
// ficam pelo número de série.
func AplicarConfig(c *core.Ctx, flatpak bool) error {
	origem := c.Config(core.ArqOpenLogi)
	if !c.FileExists(origem) {
		c.Log.Warnf("%s não existe: pulando a configuração do OpenLogi.", origem)
		return nil
	}
	c.Log.Infof("Aplicando a configuração do OpenLogi de %s...", origem)
	if err := c.AsUser(ScriptConfig(origem, flatpak)); err != nil {
		return err
	}
	c.Log.Successf("Configuração do OpenLogi aplicada.")
	return nil
}

// ModuloConfig é o módulo da configuração do OpenLogi do autor, depois do
// módulo openlogi; flatpak diz se o OpenLogi da distribuição é o Flatpak.
func ModuloConfig(flatpak bool) core.Module {
	return core.Module{
		ID:    IDConfig,
		Grupo: core.GrupoAplicativos,
		Title: "Configuração do OpenLogi (do autor)",
		Desc:  "Troca a configuração do OpenLogi pela de Config/comum/openlogi (botões, roda lateral e anel de ações do mouse do autor), com backup da anterior",
		Deps:  []string{"openlogi"},
		Run:   func(c *core.Ctx) error { return AplicarConfig(c, flatpak) },
	}
}

// shQuote protege um valor para uso dentro de um script de shell.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
