package plataforma

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// VerificarExtensoes é a verificação das extensões do GNOME que a sessão
// recebe (sessao.Config.VerificarExtensoes): consulta, pelo runner dado, as
// extensões da lista sem versão para o GNOME Shell da máquina. Fica aqui
// para o main não importar o desktop.
func VerificarExtensoes(lista string) func(r *runner.Runner) (string, []core.ExtensaoIncompativel, error) {
	return func(r *runner.Runner) (string, []core.ExtensaoIncompativel, error) {
		shell, infos, err := gnome.VerificarExtensoes(r, lista)
		var exts []core.ExtensaoIncompativel
		for _, e := range infos {
			exts = append(exts, core.ExtensaoIncompativel{UUID: e.UUID, MaiorShell: e.MaiorShell})
		}
		return shell, exts, err
	}
}
