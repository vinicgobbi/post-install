// Package silverblue é o Fedora Silverblue: o /usr é só leitura e não há
// dnf no host. Os módulos seguem três caminhos, nesta ordem de preferência:
//
//   - apps gráficos pelo Flatpak;
//   - ferramentas de terminal e de desenvolvimento numa distrobox Fedora
//     (NomeBox), com home própria para não misturar a configuração dela com
//     a do host; os módulos marcados com Box rodam lá dentro com o código do
//     Fedora (veja NaBox);
//   - o que precisa do host (daemons, udev, extensões do Nautilus) em camadas
//     do rpm-ostree, juntadas numa transação só pelo módulo camadas.
package silverblue

import (
	"slices"

	"github.com/vinicgobbi/post-install/internal/comum/pacotes"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// NomeBox é a distrobox de desenvolvimento.
const NomeBox = "dev"

// imagemBox é a imagem da box, na mesma versão do Fedora do host: os binários
// compilados lá dentro usam as mesmas bibliotecas.
const imagemBox = "registry.fedoraproject.org/fedora-toolbox:"

// HomeBox é a home da box, relativa à home do usuário no host.
const HomeBox = ".local/share/distrobox/" + NomeBox

// NaBox devolve o Ctx que trabalha dentro da box de desenvolvimento, como um
// Fedora (para as variantes do Fedora valerem lá dentro).
func NaBox(c *core.Ctx) *core.Ctx { return c.NaBox(NomeBox, sysinfo.Fedora, pacotes.Dnf{}) }

// TemBox diz se a box de desenvolvimento existe ou vai ser criada nesta
// execução (módulos que configuram o host e, se houver, também a box).
func TemBox(c *core.Ctx) bool {
	if slices.ContainsFunc(c.Selecionados, func(m core.Module) bool { return m.ID == "box_dev" }) {
		return true
	}
	_, err := c.NoHost().OutputAsUser("podman container exists " + NomeBox)
	return err == nil
}
