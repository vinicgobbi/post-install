package kde

import "github.com/vinicgobbi/post-install/internal/core"

// scriptAtalhos grava os atalhos do Spectacle no kglobalshortcutsrc
// (grupo [services][org.kde.spectacle.desktop] do Plasma 6; vários atalhos
// para a mesma ação são separados por tabulação). A captura de região mantém
// o padrão (Meta+Shift+Print) e ganha o Meta+Shift+S. O seletor de emojis
// (plasma-emojier) fica com o Meta+. e mantém o atalho alternativo padrão.
//
// Bordas da tela: no Plasma 6, só o canto superior esquerdo vem ativo (abre
// a Visão geral); BorderActivate=9 é "nenhuma borda" no KWin. As ações dos
// cantos ([ElectricBorders]) também ficam em None, caso alguma tenha sido
// ligada. O
// reconfigure aplica na hora, se o KWin estiver rodando.
const scriptAtalhos = `set -e
kwriteconfig6 --file kglobalshortcutsrc --group services --group org.kde.spectacle.desktop --key RectangularRegionScreenShot "$(printf 'Meta+Shift+Print\tMeta+Shift+S')"
kwriteconfig6 --file kglobalshortcutsrc --group services --group org.kde.spectacle.desktop --key RecordRegion "Meta+Shift+R"
kwriteconfig6 --file kglobalshortcutsrc --group services --group org.kde.plasma.emojier.desktop --key _launch "$(printf 'Meta+.\tMeta+Ctrl+Alt+Shift+Space')"
kwriteconfig6 --file plasmaparc --group General --key VolumeStep 2
kwriteconfig6 --file kwinrc --group Effect-overview --key BorderActivate 9
kwriteconfig6 --file kwinrc --group Effect-overview --key TouchBorderActivate 9
for canto in Top TopRight Right BottomRight Bottom BottomLeft Left TopLeft; do
	kwriteconfig6 --file kwinrc --group ElectricBorders --key "$canto" None
done
dbus-send --session --dest=org.kde.KWin /KWin org.kde.KWin.reconfigure 2>/dev/null || true
`

// Atalhos dá ao Spectacle os atalhos que o GNOME tem: Meta+Shift+S (região)
// e Meta+Shift+R (gravação); o Print continua com ele. O volume muda de 2 em
// 2%, como o volume-step do atalhos.dconf, Meta+. abre o seletor de emojis e
// as bordas da tela (cantos ativos) ficam desligadas. spectacle é o pacote
// do Spectacle na distribuição.
func Atalhos(spectacle string) core.Module {
	return core.Module{
		ID:    "atalhos_gnome",
		Grupo: core.GrupoGNOME,
		Title: "Atalhos do KDE",
		Desc:  "Meta+Shift+S captura uma região e Meta+Shift+R grava uma região com o Spectacle (o Print continua com o Spectacle), Meta+. abre o seletor de emojis, volume de 2 em 2% e bordas da tela desativadas",
		Run:   func(c *core.Ctx) error { return aplicarAtalhos(c, spectacle) },
	}
}

func aplicarAtalhos(c *core.Ctx, spectacle string) error {
	c.Log.Infof("Configurando os atalhos do Spectacle...")
	if err := step(
		func() error { return c.Pacotes.Instalar(c, nil, spectacle) },
		func() error { return c.AsUser(scriptAtalhos) },
	); err != nil {
		return err
	}
	c.Log.Successf("Atalhos do KDE aplicados (Meta+Shift+S, Meta+Shift+R, Meta+. para emojis, volume de 2 em 2%% e bordas da tela desativadas); valem a partir do próximo login.")
	return nil
}
