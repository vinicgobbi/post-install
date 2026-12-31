package arch

import (
	"errors"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

const mirrorlist = "/etc/pacman.d/mirrorlist"

// Mirrors escolhe, com o reflector, os mirrors HTTPS em dia mais rápidos
// nesta rede.
func Mirrors() core.Module {
	return core.Module{
		ID:    "mirrors",
		Grupo: core.GrupoSistema,
		Title: "Otimizar mirrors",
		Desc:  "Escolhe os mirrors do Arch em dia, com HTTPS, e os ordena pela velocidade medida nesta rede (reflector)",
		Run:   otimizarMirrors,
	}
}

func otimizarMirrors(c *core.Ctx) error {
	if !c.Exists("reflector") {
		// Numa instalação de dias atrás, o pacote da lista antiga já pode ter
		// saído dos mirrors: instala junto com a atualização (nunca só o -Sy).
		if err := c.Run("pacman", "-Syu", "--needed", "--noconfirm", "reflector"); err != nil {
			return err
		}
	}
	c.Log.Infof("Classificando os mirrors do Arch (reflector)...")
	tmp := c.Temp("mirrorlist")
	if err := c.Run("reflector", "--protocol", "https", "--age", "12", "--latest", "20", "--sort", "rate", "--save", tmp); err != nil {
		return err
	}
	if c.DryRun {
		c.Log.Infof("[dry-run] escrever %s com os mirrors de %s", mirrorlist, tmp)
		return nil
	}
	nova, err := c.ReadFile(tmp)
	if err != nil {
		return err
	}
	servidores := servidoresDe(string(nova))
	if len(servidores) == 0 {
		return errors.New("o reflector não achou nenhum mirror: a lista atual fica")
	}
	atual, err := c.ReadFile(mirrorlist)
	if err == nil && slices.Equal(servidoresDe(string(atual)), servidores) {
		c.Log.Infof("Os mirrors atuais já são os mais rápidos.")
		return nil
	}
	if err := c.WriteFile(mirrorlist, string(nova), 0o644); err != nil {
		return err
	}
	c.Log.Successf("Mirrors do pacman reordenados pela velocidade medida agora.")
	return nil
}

// servidoresDe são as linhas "Server = ..." ativas, na ordem (o reflector
// grava a data num comentário, que muda a cada execução).
func servidoresDe(lista string) []string {
	var out []string
	for _, l := range strings.Split(lista, "\n") {
		if k, v, ok := strings.Cut(l, "="); ok && strings.TrimSpace(k) == "Server" {
			out = append(out, strings.TrimSpace(v))
		}
	}
	return out
}
