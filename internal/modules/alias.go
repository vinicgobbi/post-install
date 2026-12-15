package modules

import "github.com/vinicgobbi/post-install/internal/core"

// Os tipos e os grupos vêm do pacote core; os nomes de sempre continuam
// valendo aqui e para quem importa modules.
type (
	Module   = core.Module
	Variante = core.Variante
	Ctx      = core.Ctx
	Escolhas = core.Escolhas
)

const (
	GrupoSistema         = core.GrupoSistema
	GrupoTerminal        = core.GrupoTerminal
	GrupoAplicativos     = core.GrupoAplicativos
	GrupoDesenvolvimento = core.GrupoDesenvolvimento
	GrupoRede            = core.GrupoRede
	GrupoGNOME           = core.GrupoGNOME
	GrupoFinalizacao     = core.GrupoFinalizacao
)
