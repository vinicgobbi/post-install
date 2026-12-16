package modules

import (
	_ "embed"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/desktop/cinnamon"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
)

var temasYaru = comVariantes(ubuntu.TemasYaru(), Module{
	Arch:       comoVariante(cachyos.TemasYaru()),
	KDE:        &Variante{Indisponivel: true},
	Fedora:     comoVariante(fedora.TemasYaru()),
	Silverblue: &Variante{Camadas: []string{"yaru-icon-theme", "adw-gtk3-theme"}},
	// O Mint e o Zorin têm a identidade visual deles (Mint-Y e os temas do
	// Zorin): o post-install não mexe no tema nem nos ícones.
	Mint:  &Variante{Indisponivel: true},
	Zorin: &Variante{Indisponivel: true},
})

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
