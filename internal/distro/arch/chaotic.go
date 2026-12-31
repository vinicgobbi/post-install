package arch

import (
	"fmt"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

const (
	idChaotic = "chaotic_aur"

	pacmanConf = "/etc/pacman.conf"
	// bancoChaotic existe depois da primeira sincronização do repositório.
	bancoChaotic = "/var/lib/pacman/sync/chaotic-aur.db"
	secaoChaotic = "[chaotic-aur]\nInclude = /etc/pacman.d/chaotic-mirrorlist\n"
	urlChaotic   = "https://cdn-mirror.chaotic.cx/chaotic-aur/"
	chaveChaotic = "https://keyserver.ubuntu.com/pks/lookup?op=get&options=mr&search=0x" + repo.FprChaoticAUR
)

// ChaoticAUR configura o repositório Chaotic-AUR (pacotes do AUR já
// compilados), como em https://aur.chaotic.cx/docs.
func ChaoticAUR() core.Module {
	return core.Module{
		ID:    idChaotic,
		Grupo: core.GrupoSistema,
		Title: "Chaotic-AUR",
		Desc:  "Configura o repositório Chaotic-AUR (pacotes do AUR já compilados por terceiros), com a chave conferida pelo fingerprint, e atualiza o sistema",
		Run:   configurarChaotic,
	}
}

// configurarChaotic só faz o que falta: já configurado e sincronizado, não
// altera nada.
func configurarChaotic(c *core.Ctx) error {
	b, err := c.ReadFile(pacmanConf)
	if err != nil {
		return err
	}
	conf := string(b)
	temChaves, temMirrors := c.Pacotes.Instalado(c, "chaotic-keyring"), c.Pacotes.Instalado(c, "chaotic-mirrorlist")
	temSecao := temSecaoChaotic(conf)
	if temChaves && temMirrors && temSecao && c.FileExists(bancoChaotic) {
		c.Log.Infof("O Chaotic-AUR já está configurado.")
		return nil
	}
	c.Log.Infof("Configurando o Chaotic-AUR...")
	if !temChaves {
		if err := confiarChaveChaotic(c); err != nil {
			return err
		}
	}
	// O keyring antes: ele traz as chaves que assinam os outros pacotes. Pela
	// URL, o pacman exige a assinatura (a de um arquivo local é opcional).
	for _, p := range []struct {
		nome string
		tem  bool
	}{{"chaotic-keyring", temChaves}, {"chaotic-mirrorlist", temMirrors}} {
		if p.tem {
			continue
		}
		if err := c.Run("pacman", "-U", "--needed", "--noconfirm", urlChaotic+p.nome+".pkg.tar.zst"); err != nil {
			return err
		}
	}
	// Só depois dos pacotes: a seção inclui a lista de mirrors, e sem ela o
	// pacman nem abre.
	if !temSecao {
		if err := c.WriteFile(pacmanConf, comSecaoChaotic(conf), 0o644); err != nil {
			return err
		}
	}
	// Sincroniza junto com a atualização completa: só com o -Sy, o próximo
	// pacote instalado deixaria o sistema parcialmente atualizado.
	if err := c.Run("pacman", "-Syu", "--noconfirm"); err != nil {
		return fmt.Errorf("sincronizando o Chaotic-AUR: %w", err)
	}
	c.Log.Successf("Chaotic-AUR configurado.")
	return nil
}

// confiarChaveChaotic põe a chave primária do Chaotic-AUR no chaveiro do
// pacman e a assina localmente, só depois de conferir o fingerprint.
func confiarChaveChaotic(c *core.Ctx) error {
	tmp := c.Temp("chaotic-aur.asc")
	if err := c.Download(chaveChaotic, tmp); err != nil {
		return err
	}
	if err := c.VerifyKey(tmp, repo.FprChaoticAUR); err != nil {
		return err
	}
	if err := c.Run("pacman-key", "--add", tmp); err != nil {
		return err
	}
	return c.Run("pacman-key", "--lsign-key", repo.FprChaoticAUR)
}

// temSecaoChaotic diz se o pacman.conf já tem a seção do Chaotic-AUR (uma
// comentada não conta).
func temSecaoChaotic(conf string) bool {
	for _, l := range strings.Split(conf, "\n") {
		if strings.TrimSpace(l) == "[chaotic-aur]" {
			return true
		}
	}
	return false
}

// comSecaoChaotic acrescenta a seção no fim, sem mexer no resto: os
// repositórios oficiais, que vêm antes, têm prioridade.
func comSecaoChaotic(conf string) string {
	if conf != "" && !strings.HasSuffix(conf, "\n") {
		conf += "\n"
	}
	return conf + "\n" + secaoChaotic
}
