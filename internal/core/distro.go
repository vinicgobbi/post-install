package core

import "github.com/vinicgobbi/post-install/internal/sysinfo"

// Distro é uma distribuição suportada: como reconhecê-la no sistema
// detectado e o que roda nela.
type Distro struct {
	// Nome identifica a distribuição nas mensagens e nos testes.
	Nome string
	// Reconhece diz se o sistema detectado é esta distribuição. Só uma
	// distribuição pode reconhecer cada sistema.
	Reconhece func(sys *sysinfo.Info) bool
	// Desktops são os ambientes gráficos suportados nela.
	Desktops []sysinfo.Desktop
	// Modulos são os módulos com o desktop dado, na ordem de execução, sem
	// olhar a versão nem a arquitetura (veja ModulosPara).
	Modulos func(d sysinfo.Desktop) []Module
	// Pacotes é o gerenciador de pacotes (o Ctx.Pacotes).
	Pacotes Pacotes
	// PrepararGrupo, se houver, é o Ctx.PrepararGrupo.
	PrepararGrupo func(c *Ctx, grupo string) error
}

// ModulosPara são os módulos que funcionam no sistema, na ordem de execução:
// os do desktop dele, sem os que não estão disponíveis na versão ou na
// arquitetura (Module.Disponivel).
func (d Distro) ModulosPara(sys *sysinfo.Info) []Module {
	var out []Module
	for _, m := range d.Modulos(sys.Desktop) {
		if m.Disponivel == nil || m.Disponivel(sys) {
			out = append(out, m)
		}
	}
	return out
}
