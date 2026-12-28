package mint

import (
	"strconv"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// scriptPtyxis põe o Ptyxis como terminal padrão do Cinnamon. O Nemo, o
// Ctrl+Alt+T e o Alt+F2 leem o exec e aceitam argumentos nele. O Nemo abre o
// terminal com a pasta como diretório atual, e o "-d ." a passa ao Ptyxis:
// sem o -d, quando não há janela aberta, ele restaura a sessão anterior e
// ignora a pasta.
const scriptPtyxis = `gsettings set org.cinnamon.desktop.default-applications.terminal exec 'ptyxis --new-window -d .'
gsettings set org.cinnamon.desktop.default-applications.terminal exec-arg "'--'"`

// Ptyxis instala o Ptyxis e o põe no lugar do Velocitty como terminal padrão
// do Cinnamon, inclusive no "Abrir no terminal" do Nemo. O Velocitty continua
// instalado.
func Ptyxis() core.Module {
	return core.Module{
		ID:         "ptyxis",
		Grupo:      core.GrupoDesktop,
		Title:      "Ptyxis como terminal padrão",
		Desc:       "Instala o Ptyxis e o põe como terminal padrão do Cinnamon, no lugar do Velocitty (que continua instalado): 'Abrir no terminal' do Nemo e Ctrl+Alt+T",
		Disponivel: ptyxisDisponivel,
		Run: func(c *core.Ctx) error {
			if err := pacotes.Garantir(c, "ptyxis", "ptyxis"); err != nil {
				return err
			}
			if err := c.AsUser("set -e\n" + usuario.BackupDconf("/org/cinnamon/desktop/applications/terminal/") + scriptPtyxis); err != nil {
				return err
			}
			c.Log.Successf("Ptyxis definido como terminal padrão do Cinnamon.")
			return nil
		},
	}
}

// ptyxisDisponivel diz se a base do Mint tem o pacote do Ptyxis: das LTS, só
// da 26.04 em diante (Mint 27).
func ptyxisDisponivel(sys *sysinfo.Info) bool {
	maior, _, _ := strings.Cut(sys.UbuntuVersion, ".")
	ano, err := strconv.Atoi(maior)
	return err == nil && ano >= 26
}
