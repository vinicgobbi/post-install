// Package config guarda as listas compartilhadas entre módulos.
package config

// Discord é o app do Discord no Flathub (veja flatpak.RichPresence).
const Discord = "com.discordapp.Discord"

// Flatpaks é a lista padrão de aplicativos.
var Flatpaks = []string{
	"com.getpostman.Postman", "com.github.tchx84.Flatseal",
	"com.mattjakeman.ExtensionManager",
	"com.obsproject.Studio", Discord,
	"io.dbeaver.DBeaverCommunity", "io.ente.auth", "io.github.flattool.Ignition", "io.github.flattool.Warehouse",
	"io.missioncenter.MissionCenter", "it.mijorus.gearlever", "md.obsidian.Obsidian",
	"org.filezillaproject.Filezilla", "org.gaphor.Gaphor", "org.gnome.Boxes",
	"org.libreoffice.LibreOffice", "org.onlyoffice.desktopeditors", "org.qbittorrent.qBittorrent",
	"org.remmina.Remmina", "org.telegram.desktop", "org.videolan.VLC", "me.iepure.devtoolbox",
	"com.rtosta.zapzap", "be.alexandervanhee.gradia", "org.gnome.Snapshot",
	"org.gnome.Weather", "net.blip.Blip",
}

// FlatpakRef é um app publicado fora do Flathub, instalado pelo .flatpakref
// do projeto.
type FlatpakRef struct{ ID, Nome, URL string }

// FlatpaksRef são os apps instalados junto com a lista padrão, só para o
// usuário (veja flatpak.InstalarRefs).
var FlatpaksRef = []FlatpakRef{
	{ID: "io.github.nolight132.sonora", Nome: "Sonora", URL: "https://sonorahq.github.io/sonora/sonora.flatpakref"},
}

var FlatpaksJogos = []string{
	"com.heroicgameslauncher.hgl", "com.valvesoftware.Steam",
	"com.vysp3r.ProtonPlus", "org.prismlauncher.PrismLauncher",
}
