package plataforma

import (
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// VerificarExtensoes é a verificação das extensões do GNOME que a sessão
// recebe (sessao.Config.VerificarExtensoes): consulta, pelo runner dado, as
// extensões da lista sem versão para o GNOME Shell da máquina. Só existe no
// GNOME (nil nos outros desktops: o módulo extensoes do Cinnamon são
// applets, sem o que verificar). Fica aqui para o main não importar o
// desktop.
func VerificarExtensoes(sys *sysinfo.Info, lista string) func(r *runner.Runner) (string, []core.ExtensaoIncompativel, error) {
	if sys.Desktop != sysinfo.GNOME {
		return nil
	}
	return func(r *runner.Runner) (string, []core.ExtensaoIncompativel, error) {
		shell, infos, err := gnome.VerificarExtensoes(r, lista)
		var exts []core.ExtensaoIncompativel
		for _, e := range infos {
			exts = append(exts, core.ExtensaoIncompativel{UUID: e.UUID, MaiorShell: e.MaiorShell})
		}
		return shell, exts, err
	}
}
