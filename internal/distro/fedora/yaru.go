package fedora

import (
	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
)

// scriptIconesAdwGtk3 aplica os ícones Yaru-dark e o adw-gtk3-dark (escuro,
// combinando com os ícones) como o usuário, e põe os botões de minimizar e
// maximizar ao lado do de fechar (o padrão do Fedora é "appmenu:close").
const scriptIconesAdwGtk3 = `gsettings set org.gnome.desktop.interface icon-theme "Yaru-dark"
gsettings set org.gnome.desktop.interface gtk-theme "adw-gtk3-dark"
gsettings set org.gnome.desktop.wm.preferences button-layout "` + gnome.LayoutBotoes + `"
`

func aplicarYaruAdwGtk3(c *core.Ctx) error {
	c.Log.Infof("Instalando os ícones Yaru e o tema adw-gtk3...")
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, "yaru-icon-theme", "adw-gtk3-theme") },
		func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
		func() error { return flatpak.FlathubCompleto(c) },
		func() error {
			return flatpak.Instalar(c, "org.gtk.Gtk3theme.adw-gtk3", "org.gtk.Gtk3theme.adw-gtk3-dark")
		},
		func() error { return c.AsUser(scriptIconesAdwGtk3) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Ícones Yaru-dark, tema adw-gtk3-dark (nos apps Flatpak, a partir da próxima abertura de cada app) e botões de minimizar e maximizar aplicados.")
	return nil
}

// TemasYaru aplica os ícones Yaru e o tema adw-gtk3.
//
// No Fedora, só os ícones são do Yaru; o tema segue o libadwaita, com o
// adw-gtk3 (o visual do libadwaita para os apps GTK 3) no sistema e nos
// Flatpaks, pelo Flathub. Os ícones do sistema os Flatpaks já enxergam.
// O GNOME puro também só mostra o botão de fechar nas janelas: os de
// minimizar e maximizar voltam, como no Ubuntu.
func TemasYaru() core.Module {
	return core.Module{
		ID:    "temas_yaru",
		Grupo: core.GrupoDesktop,
		Title: "Ícones Yaru, tema adw-gtk3 e botões das janelas",
		Desc:  "Ícones Yaru (Yaru-dark) e o tema adw-gtk3-dark (o visual do libadwaita nos apps GTK 3), também nos apps Flatpak, e os botões de minimizar e maximizar nas janelas",
		Run:   aplicarYaruAdwGtk3,
	}
}
