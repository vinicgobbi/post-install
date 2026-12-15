// Package pacotes implementa o core.Pacotes de cada gerenciador: apt, dnf,
// pacman e o host do Silverblue, em que os pacotes vêm das camadas do
// rpm-ostree e aqui só são conferidos.
package pacotes

import (
	"fmt"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Apt é o gerenciador do Ubuntu e derivados.
type Apt struct{}

func (Apt) Instalar(c *core.Ctx, env []string, pkgs ...string) error {
	return c.RunEnv(env, "apt", append([]string{"install", "-y"}, pkgs...)...)
}

func (Apt) Instalado(c *core.Ctx, pkg string) bool { return c.Probe("dpkg", "-s", pkg) }

// Dnf é o gerenciador do Fedora (e da box do Silverblue).
type Dnf struct{}

func (Dnf) Instalar(c *core.Ctx, env []string, pkgs ...string) error {
	return c.RunEnv(env, "dnf", append([]string{"install", "-y"}, pkgs...)...)
}

func (Dnf) Instalado(c *core.Ctx, pkg string) bool { return c.Probe("rpm", "-q", pkg) }

// Pacman é o gerenciador do Arch (só os repositórios oficiais; o AUR é à
// parte).
type Pacman struct{}

func (Pacman) Instalar(c *core.Ctx, env []string, pkgs ...string) error {
	return c.RunEnv(env, "pacman", append([]string{"-S", "--needed", "--noconfirm"}, pkgs...)...)
}

func (Pacman) Instalado(c *core.Ctx, pkg string) bool { return c.Probe("pacman", "-Q", pkg) }

// Camadas é o host do Silverblue: os pacotes já devem ter vindo da imagem ou
// do módulo camadas (rpm-ostree), então Instalar só confere.
type Camadas struct{}

func (Camadas) Instalar(c *core.Ctx, _ []string, pkgs ...string) error {
	if c.DryRun {
		c.Log.Infof("[dry-run] conferir no host (da imagem ou das camadas): %s", strings.Join(pkgs, " "))
		return nil
	}
	var faltam []string
	for _, p := range pkgs {
		if strings.Contains(p, "/") {
			return fmt.Errorf("no Silverblue não dá para instalar %s direto no host", p)
		}
		if !(Camadas{}).Instalado(c, p) {
			faltam = append(faltam, p)
		}
	}
	if len(faltam) > 0 {
		return fmt.Errorf("faltam no host os pacotes %s: no Silverblue eles entram pelo módulo 'camadas' (rpm-ostree)", strings.Join(faltam, ", "))
	}
	return nil
}

func (Camadas) Instalado(c *core.Ctx, pkg string) bool { return c.Probe("rpm", "-q", pkg) }

// DaFamilia é o gerenciador da família, enquanto as distribuições ainda não
// escolhem o próprio.
func DaFamilia(f sysinfo.Familia) core.Pacotes {
	switch f {
	case sysinfo.Fedora:
		return Dnf{}
	case sysinfo.FedoraAtomico:
		return Camadas{}
	case sysinfo.Arch:
		return Pacman{}
	}
	return Apt{}
}
