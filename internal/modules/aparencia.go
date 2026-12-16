package modules

import (
	_ "embed"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/desktop/cinnamon"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
)

// O Flatpak não expõe o /usr do host, então os apps Flatpak só enxergam os
// temas publicados no Flathub (org.gtk.Gtk3theme.*), onde faltam as
// variantes de cor do Yaru. O script embutido mantém uma cópia dos temas em
// yaruFlatpakDir (sincronizada por um hook do APT a cada atualização), que é
// exposta a todos os apps; os links em ~/.local/share/themes fazem o GTK de
// dentro do sandbox encontrá-la pelo xdg-data/themes.
const (
	yaruFlatpakDir    = "/var/lib/yaru-flatpak/themes"
	yaruFlatpakScript = "/usr/local/sbin/yaru-flatpak-sync"
	yaruFlatpakHook   = "/etc/apt/apt.conf.d/99yaru-flatpak"
)

//go:embed yaru-flatpak-sync.sh
var yaruFlatpakSync string

const yaruFlatpakHookConf = `// Sincroniza os temas Yaru com a cópia que os apps Flatpak enxergam — post-install
DPkg::Post-Invoke { "if [ -x ` + yaruFlatpakScript + ` ]; then ` + yaruFlatpakScript + ` || true; fi"; };
`

// scriptLinksYaru liga cada tema da cópia em ~/.local/share/themes, sem
// mexer em temas de mesmo nome que o usuário tenha posto ali de verdade, e
// aplica os ícones Yaru-dark.
const scriptLinksYaru = `mkdir -p "$HOME/.local/share/themes"
for tema in ` + yaruFlatpakDir + `/Yaru*; do
    [ -d "$tema" ] || continue
    link="$HOME/.local/share/themes/$(basename "$tema")"
    if [ -L "$link" ] || [ ! -e "$link" ]; then
        ln -sfn "$tema" "$link"
    fi
done
gsettings set org.gnome.desktop.interface icon-theme "Yaru-dark" 2>/dev/null || true
`

var temasYaru = Module{
	ID:    "temas_yaru",
	Grupo: GrupoGNOME,
	Title: "Temas Yaru (com Flatpak)",
	Desc:  "Temas e ícones Yaru (ícones em Yaru-dark) e um hook do APT que sincroniza todas as variantes do tema com os apps Flatpak",
	Run:   instalarYaru,
	// O CachyOS mantém o tema dele (nada de Yaru nem adw-gtk3). No GNOME, só
	// os botões de minimizar e maximizar, se ainda não estiverem; no KDE, o
	// Plasma já os mostra.
	Arch: &Variante{
		Title: "Botões das janelas",
		Desc:  "Ativa os botões de minimizar e maximizar nas janelas do GNOME, se ainda não estiverem (o tema do CachyOS não muda)",
		Run:   gnome.AtivarBotoesJanela,
	},
	KDE: &Variante{Indisponivel: true},
	// No Fedora, só os ícones são do Yaru; o tema segue o libadwaita, com o
	// adw-gtk3 (o visual do libadwaita para os apps GTK 3) no sistema e nos
	// Flatpaks, pelo Flathub. Os ícones do sistema os Flatpaks já enxergam.
	// O GNOME puro também só mostra o botão de fechar nas janelas: os de
	// minimizar e maximizar voltam, como no Ubuntu.
	Fedora: &Variante{
		Title: "Ícones Yaru, tema adw-gtk3 e botões das janelas",
		Desc:  "Ícones Yaru (Yaru-dark) e o tema adw-gtk3-dark (o visual do libadwaita nos apps GTK 3), também nos apps Flatpak, e os botões de minimizar e maximizar nas janelas",
		Run:   aplicarYaruAdwGtk3,
	},
	Silverblue: &Variante{Camadas: []string{"yaru-icon-theme", "adw-gtk3-theme"}},
	// O Mint e o Zorin têm a identidade visual deles (Mint-Y e os temas do
	// Zorin): o post-install não mexe no tema nem nos ícones.
	Mint:  &Variante{Indisponivel: true},
	Zorin: &Variante{Indisponivel: true},
}

// instalarYaru instala os temas Yaru e os sincroniza com os Flatpaks.
func instalarYaru(c *Ctx) error {
	c.Log.Infof("Instalando os temas e ícones Yaru...")
	err := step(
		func() error { return install(c, "yaru-theme-gtk", "yaru-theme-icon", "flatpak") },
		func() error { return c.WriteFile(yaruFlatpakScript, yaruFlatpakSync, 0o755) },
		func() error { return c.WriteFile(yaruFlatpakHook, yaruFlatpakHookConf, 0o644) },
		func() error { return c.Run(yaruFlatpakScript, "--force") },
		func() error {
			return c.Run("flatpak", "override", "--system",
				"--filesystem=xdg-data/themes:ro", "--filesystem="+yaruFlatpakDir+":ro")
		},
		func() error { return c.AsUser(scriptLinksYaru) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Temas e ícones Yaru instalados; as variantes do tema passam a valer nos apps Flatpak (GTK 3) a partir da próxima abertura de cada app.")
	return nil
}

// scriptIconesAdwGtk3 aplica os ícones Yaru-dark e o adw-gtk3-dark (escuro,
// combinando com os ícones) como o usuário, e põe os botões de minimizar e
// maximizar ao lado do de fechar (o padrão do Fedora é "appmenu:close").
const scriptIconesAdwGtk3 = `gsettings set org.gnome.desktop.interface icon-theme "Yaru-dark"
gsettings set org.gnome.desktop.interface gtk-theme "adw-gtk3-dark"
gsettings set org.gnome.desktop.wm.preferences button-layout "` + gnome.LayoutBotoes + `"
`

func aplicarYaruAdwGtk3(c *Ctx) error {
	c.Log.Infof("Instalando os ícones Yaru e o tema adw-gtk3...")
	err := step(
		func() error { return install(c, "yaru-icon-theme", "adw-gtk3-theme") },
		func() error { return pacotes.Garantir(c, "flatpak", "flatpak") },
		func() error { return garantirFlathub(c) },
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

// pacotesNautilusFedora são as dependências das extensões do Nautilus.
var pacotesNautilusFedora = []string{"nautilus-python", "python3-gobject", "wl-clipboard", "xclip", "git"}

// opcoesNautilus são as extensões do Nautilus com as dependências dadas.
func opcoesNautilus(pacotes ...string) gnome.OpcoesNautilus {
	return gnome.OpcoesNautilus{
		Pacotes:       pacotes,
		VSCode:        repo.Pin{Repo: vscodeNautilusRepo, Commit: vscodeNautilusCommit},
		CopiarCaminho: repo.Pin{Repo: copypathRepo, Commit: copypathCommit},
	}
}

var nautilus = comVariantes(gnome.Nautilus(opcoesNautilus("python3-nautilus", "python3-gi", "wl-clipboard", "xclip", "git")), Module{
	Arch: comoVariante(gnome.Nautilus(opcoesNautilus("python-nautilus", "python-gobject", "wl-clipboard", "xclip", "git"))),
	// O gerenciador de arquivos do KDE é o Dolphin: as mesmas opções viram
	// service menus.
	KDE:    comoVariante(kde.Dolphin()),
	Fedora: comoVariante(gnome.Nautilus(opcoesNautilus(pacotesNautilusFedora...))),
	// O "code" do host é o VSCode exportado da box (módulo vscode).
	Silverblue: &Variante{Camadas: pacotesNautilusFedora},
	Mint:       comoVariante(cinnamon.Nemo()),
})
