package cachyos

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
)

// TemasYaru só ativa os botões das janelas.
//
// O CachyOS mantém o tema dele (nada de Yaru nem adw-gtk3). No GNOME, só
// os botões de minimizar e maximizar, se ainda não estiverem; no KDE, o
// Plasma já os mostra.
func TemasYaru() core.Module {
	return core.Module{
		ID:    "temas_yaru",
		Grupo: core.GrupoDesktop,
		Title: "Botões das janelas",
		Desc:  "Ativa os botões de minimizar e maximizar nas janelas do GNOME, se ainda não estiverem (o tema do CachyOS não muda)",
		Run:   gnome.AtivarBotoesJanela,
	}
}
