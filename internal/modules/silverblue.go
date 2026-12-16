package modules

import (
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
)

// Os módulos só do Silverblue: veja o pacote distro/silverblue.
var (
	camadas = soNoSilverblue(silverblue.Camadas())
	boxDev  = soNoSilverblue(silverblue.BoxDev())
)

// soNoSilverblue é o módulo m, disponível só no Silverblue.
func soNoSilverblue(m Module) Module {
	base := m
	base.Run, base.Camadas, base.PrepararCamadas = nil, nil, nil
	base.Silverblue = comoVarianteSilverblue(m)
	return base
}

// comoVarianteSilverblue usa o módulo do Silverblue como variante, com as
// camadas dele.
func comoVarianteSilverblue(m Module) *Variante {
	v := comoVariante(m)
	v.Camadas, v.PrepararCamadas = m.Camadas, m.PrepararCamadas
	return v
}
