package dev

import (
	"fmt"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/core"
)

// PacotesDockerCE são os pacotes dos repositórios oficiais do Docker (apt e
// dnf): o Engine, a CLI, o containerd, o Buildx e o Compose v2.
var PacotesDockerCE = []string{"docker-ce", "docker-ce-cli", "containerd.io", "docker-buildx-plugin", "docker-compose-plugin"}

// Docker é o que muda na instalação do Docker entre as distribuições.
type Docker struct {
	// Repositorio configura o repositório de onde vêm os Pacotes (nil = já
	// estão nos da distribuição).
	Repositorio func(c *core.Ctx) error
	// Pacotes são os do Docker Engine, do Buildx e do Compose.
	Pacotes []string
	// Conflitos são os pacotes que impedem a instalação dos Pacotes: os que
	// estiverem instalados são removidos.
	Conflitos []string
	// Instalado diz se um dos Conflitos está instalado (nil = o do
	// gerenciador de pacotes).
	Instalado func(c *core.Ctx, pkg string) bool
	// Remover é o comando que remove pacotes, sem apagar os dados deles.
	Remover []string
	// Manter é o comando que marca um pacote como instalado pelo usuário.
	Manter []string
}

// InstalarDocker instala o Docker, inicia o serviço e põe o usuário no grupo
// docker. O /var/lib/docker e o /var/lib/containerd nunca são apagados, e o
// Podman, se houver, continua instalado.
func InstalarDocker(c *core.Ctx, d Docker) error {
	c.Log.Infof("Instalando o Docker Engine, o Buildx e o Compose...")
	err := step(
		// O repositório vem antes da remoção: se ele falhar, a máquina não
		// fica sem o Docker que já tinha.
		func() error {
			if d.Repositorio == nil {
				return nil
			}
			return d.Repositorio(c)
		},
		func() error { return removerConflitosDocker(c, d) },
		func() error { return c.Pacotes.Instalar(c, nil, d.Pacotes...) },
		func() error { return iniciarDocker(c) },
		func() error {
			// Os pacotes criam o grupo. Sem ele, o AdicionarAoGrupo não faria
			// nada, e o módulo terminaria sem o usuário poder usar o Docker.
			if !c.DryRun && !c.Probe("getent", "group", "docker") {
				return fmt.Errorf("o grupo docker não existe depois da instalação")
			}
			return usuario.AdicionarAoGrupo(c, "docker")
		},
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Docker instalado. '%s' foi adicionado ao grupo docker, que equivale a acesso root: saia da sessão e entre de novo para usar o docker sem sudo.", c.User)
	return nil
}

// removerConflitosDocker remove os pacotes conflitantes instalados.
func removerConflitosDocker(c *core.Ctx, d Docker) error {
	instalado := d.Instalado
	if instalado == nil {
		instalado = c.Pacotes.Instalado
	}
	var pkgs []string
	for _, p := range d.Conflitos {
		if instalado(c, p) {
			pkgs = append(pkgs, p)
		}
	}
	if len(pkgs) == 0 {
		return nil
	}
	// O Podman que veio só como dependência do podman-docker ficaria órfão, e
	// a remoção (no dnf) ou o módulo limpeza o desinstalaria.
	if slices.Contains(pkgs, "podman-docker") && instalado(c, "podman") {
		if err := c.Run(d.Manter[0], append(slices.Clone(d.Manter[1:]), "podman")...); err != nil {
			return err
		}
	}
	c.Log.Infof("Removendo os pacotes que conflitam com o Docker: %s (as imagens, os containers e os volumes ficam).", strings.Join(pkgs, ", "))
	return c.Run(d.Remover[0], append(slices.Clone(d.Remover[1:]), pkgs...)...)
}

// iniciarDocker habilita e inicia o serviço. Se ele não iniciar porque o
// kernel em uso foi atualizado (no Arch, os módulos do anterior saem do disco
// na hora, e o Docker não carrega os de rede), só avisa: já habilitado, ele
// inicia no próximo boot. Qualquer outra falha é erro.
func iniciarDocker(c *core.Ctx) error {
	err := c.Run("systemctl", "enable", "--now", "docker")
	if err == nil || c.Ctx.Err() != nil {
		return err
	}
	kernel, errKernel := c.Output("uname", "-r")
	kernel = strings.TrimSpace(kernel)
	if errKernel != nil || kernel == "" || c.FileExists("/usr/lib/modules/"+kernel) ||
		!c.Probe("systemctl", "is-enabled", "--quiet", "docker") {
		return err
	}
	c.Log.Warnf("O Docker foi habilitado, mas não iniciou: o kernel em uso (%s) foi atualizado, e os módulos dele não estão mais no disco. Reinicie a máquina para ele iniciar.", kernel)
	return nil
}
