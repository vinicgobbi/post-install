// Package plataforma escolhe, entre as distribuições suportadas (Todas), a
// do sistema detectado, e junta os módulos de todas para validar os IDs de
// --modules e --skip.
package plataforma

import (
	"fmt"
	"slices"

	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

// Para devolve a distribuição que reconhece o sistema (só uma pode).
func Para(sys *sysinfo.Info) (core.Distro, error) {
	var achadas []core.Distro
	for _, d := range Todas() {
		if d.Reconhece(sys) {
			achadas = append(achadas, d)
		}
	}
	switch len(achadas) {
	case 1:
		return achadas[0], nil
	case 0:
		return core.Distro{}, fmt.Errorf("nenhuma distribuição suportada reconhece %s", sys.PrettyName)
	}
	return core.Distro{}, fmt.Errorf("mais de uma distribuição reconhece %s: %s e %s", sys.PrettyName, achadas[0].Nome, achadas[1].Nome)
}

// Modulos são os módulos do sistema, na ordem de execução.
func Modulos(sys *sysinfo.Info) ([]core.Module, error) {
	d, err := Para(sys)
	if err != nil {
		return nil, err
	}
	return d.Modulos(sys.Desktop), nil
}

// Todos são os módulos de todas as distribuições e desktops, cada ID uma vez
// (com os dados da primeira em que aparece), na ordem de execução: um módulo
// que falte na lista entra antes do que vem depois dele na distribuição de
// onde veio.
func Todos() []core.Module {
	var out []core.Module
	for _, d := range Todas() {
		for _, desk := range d.Desktops {
			lista := d.Modulos(desk)
			for i, m := range lista {
				if slices.ContainsFunc(out, func(o core.Module) bool { return o.ID == m.ID }) {
					continue
				}
				pos := len(out)
				for _, seg := range lista[i+1:] {
					if j := slices.IndexFunc(out, func(o core.Module) bool { return o.ID == seg.ID }); j >= 0 {
						pos = j
						break
					}
				}
				out = slices.Insert(out, pos, m)
			}
		}
	}
	return out
}
