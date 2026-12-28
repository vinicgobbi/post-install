// Package gf75 instala o GF75 (iluminação RGB do teclado Epomaker x Aula F75)
// pelo pacote nativo das releases do GitHub.
package gf75

import (
	"strconv"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/release"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Repo é o repositório do GF75 no GitHub.
const Repo = "vinicgobbi/gf75"

// Modulo instala o GF75 pelo pacote com a extensão sufixo (.deb ou .rpm). O
// pacote traz a regra UDEV (com uaccess) e recarrega o udev.
func Modulo(sufixo string) core.Module {
	return core.Module{
		ID:         "gf75",
		Grupo:      core.GrupoAplicativos,
		Title:      "GF75 (teclado Aula F75)",
		Desc:       "Instala o GF75 (" + sufixo + " da última release, SHA-256 conferido), que controla a iluminação do teclado Epomaker x Aula F75, com a regra UDEV",
		Disponivel: disponivel,
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o GF75 (última release de %s)...", Repo)
			a, err := release.UltimoAsset(c, Repo, func(n string) bool { return asset(n, sufixo) })
			if err != nil {
				return err
			}
			pkg := c.Temp(a.Name)
			if err := release.Baixar(c, a, pkg); err != nil {
				return err
			}
			if err := c.Pacotes.Instalar(c, nil, pkg); err != nil {
				return err
			}
			c.Log.Successf("GF75 instalado.")
			c.Log.Infof("Se o teclado já estiver no cabo USB, desconecte e reconecte para o GF75 ter acesso a ele.")
			return nil
		},
	}
}

// disponivel diz se os pacotes do GF75 servem ao sistema: só há x86_64, e a
// libadwaita 1.5 que eles exigem existe do Ubuntu 24.04 em diante (no Mint e
// no Zorin, vale a versão da base). Todo Fedora suportado a tem.
func disponivel(sys *sysinfo.Info) bool {
	if sys.Arch != "amd64" {
		return false
	}
	if sys.Familia != sysinfo.Ubuntu {
		return true
	}
	maior, _, _ := strings.Cut(sys.UbuntuVersion, ".")
	ano, err := strconv.Atoi(maior)
	return err == nil && ano >= 24
}

// asset diz se name é o pacote x86_64 com a extensão sufixo (ex.:
// gf75_0.8.1_amd64.deb ou gf75-0.8.1-1.x86_64.rpm).
func asset(name, sufixo string) bool {
	return strings.HasPrefix(name, "gf75") &&
		(strings.HasSuffix(name, "_amd64"+sufixo) || strings.HasSuffix(name, ".x86_64"+sufixo))
}
