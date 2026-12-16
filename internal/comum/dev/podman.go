// Package dev tem as peças dos módulos de desenvolvimento que mais de uma
// distribuição usa.
package dev

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

// ConfigurarPodman dá ao usuário as faixas de subuid/subgid e faz os nomes
// curtos de imagem virem do Docker Hub.
func ConfigurarPodman(c *core.Ctx) error {
	err := step(
		func() error { return garantirSubIDs(c, "/etc/subuid") },
		func() error { return garantirSubIDs(c, "/etc/subgid") },
		func() error { return c.MkdirAll("/etc/containers/registries.conf.d", 0o755) },
		func() error {
			return c.WriteFile("/etc/containers/registries.conf.d/50-post-install.conf",
				"# Nomes curtos de imagem (ex.: \"nginx\", comuns em compose.yaml) vêm do Docker Hub — post-install\n"+
					"unqualified-search-registries = [\"docker.io\"]\n", 0o644)
		},
	)
	if err != nil {
		return err
	}
	// Aplica as faixas novas a um armazenamento que já exista.
	if err := c.AsUser(`podman system migrate`); err != nil {
		c.Log.Warnf("Falha no 'podman system migrate': %v", err)
	}
	return nil
}

// tamanhoSubID é o tamanho padrão de faixa do useradd (SUB_UID_COUNT).
const tamanhoSubID = 65536

// garantirSubIDs dá ao usuário uma faixa em /etc/subuid ou /etc/subgid. O
// adduser já faz isso para contas locais; contas de domínio (AD/LDAP) não
// passam por ele e ficam sem faixa, e o usermod não as altera.
func garantirSubIDs(c *core.Ctx, arquivo string) error {
	uid, err := c.Output("id", "-u", c.User)
	if err != nil {
		return err
	}
	conteudo, err := c.ReadFile(arquivo)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	linha, falta := faixaSubID(string(conteudo), c.User, strings.TrimSpace(uid))
	if !falta {
		return nil
	}
	c.Log.Infof("Criando a faixa de IDs subordinados de %s em %s (%s).", c.User, arquivo, strings.TrimSpace(linha))
	return c.AppendFile(arquivo, linha)
}

// faixaSubID devolve a linha a acrescentar ao /etc/subuid (ou subgid) e se ela
// falta: o usuário (por nome ou UID) sem faixa recebe a primeira livre depois
// das existentes, começando em 100000 como o useradd. Num arquivo que não
// termina com quebra de linha, a linha começa com uma, para não grudar na
// última (o que tiraria a faixa do outro usuário).
func faixaSubID(conteudo, user, uid string) (string, bool) {
	inicio := 100000
	for _, l := range strings.Split(conteudo, "\n") {
		campos := strings.Split(strings.TrimSpace(l), ":")
		if len(campos) != 3 {
			continue
		}
		if campos[0] == user || campos[0] == uid {
			return "", false
		}
		ini, err1 := strconv.Atoi(campos[1])
		n, err2 := strconv.Atoi(campos[2])
		if err1 == nil && err2 == nil && ini+n > inicio {
			inicio = ini + n
		}
	}
	linha := fmt.Sprintf("%s:%d:%d\n", user, inicio, tamanhoSubID)
	if conteudo != "" && !strings.HasSuffix(conteudo, "\n") {
		linha = "\n" + linha
	}
	return linha, true
}

func InstalarPodman(c *core.Ctx, pkgs ...string) error {
	c.Log.Infof("Instalando o Podman e o podman-compose...")
	if err := c.Pacotes.Instalar(c, nil, pkgs...); err != nil {
		return err
	}
	if err := ConfigurarPodman(c); err != nil {
		return err
	}
	c.Log.Successf("Podman e podman-compose instalados para %s (rootless).", c.User)
	return nil
}
