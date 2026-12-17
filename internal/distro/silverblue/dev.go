package silverblue

import "github.com/vinicgobbi/post-install/internal/core"

// Podman instala o Podman e o podman-compose, rootless.
//
// O Podman já vem na imagem do Silverblue.
func Podman() core.Module {
	return core.Module{
		ID:    "podman",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Podman",
		Desc:  "Configura o Podman que vem no Silverblue (rootless: faixas de subuid/subgid, se faltarem, e imagens sem registry do Docker Hub) e, na box " + NomeBox + ", o podman-compose usando o Podman do host",
		Run:   ConfigurarPodman,
	}
}
