package modules

import "github.com/vinicgobbi/post-install/internal/desktop/gnome"

var extensoesGnome = comVariantes(gnome.Extensoes(), Module{
	Arch:   &Variante{},
	KDE:    &Variante{Indisponivel: true},
	Fedora: &Variante{},
	// O make é das extensões instaladas do repositório git (make install).
	Silverblue: &Variante{Camadas: []string{"make"}},
	// As extensões do GNOME Shell não rodam no Cinnamon: os equivalentes das
	// de lock keys e do GSConnect são applets da Cinnamon Spices (veja
	// cinnamon_applets.go).
	Mint: appletsMint,
})

// existe informa se o caminho existe na máquina lida por a.
func existe(a arquivos, path string) bool {
	_, err := a.Stat(path)
	return err == nil
}
