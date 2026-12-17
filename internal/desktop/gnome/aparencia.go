package gnome

import (
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/projetos"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// LayoutBotoes põe os botões de minimizar e maximizar ao lado do de fechar.
const LayoutBotoes = "appmenu:minimize,maximize,close"

// AtivarBotoesJanela só mexe no button-layout se ele ainda não tiver os dois
// botões (o usuário pode ter um layout próprio).
func AtivarBotoesJanela(c *core.Ctx) error {
	atual, _ := c.OutputAsUser("gsettings get org.gnome.desktop.wm.preferences button-layout")
	if strings.Contains(atual, "minimize") && strings.Contains(atual, "maximize") {
		c.Log.Infof("Os botões de minimizar e maximizar já estão ativos.")
		return nil
	}
	if err := c.AsUser("gsettings set org.gnome.desktop.wm.preferences button-layout " + shQuote(LayoutBotoes)); err != nil {
		return err
	}
	c.Log.Successf("Botões de minimizar e maximizar ativados.")
	return nil
}

// OpcoesNautilus é o que muda de uma distribuição para outra nas extensões
// do Nautilus.
type OpcoesNautilus struct {
	// Pacotes são as dependências das extensões (nautilus-python e cia.).
	Pacotes []string
	// VSCode e CopiarCaminho são os repositórios das extensões, nos commits
	// fixados.
	VSCode, CopiarCaminho repo.Pin
}

func instalarNautilus(c *core.Ctx, o OpcoesNautilus) error {
	c.Log.Infof("Instalando extensões do VSCode e de copiar caminho para o Nautilus...")
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, o.Pacotes...) },
		func() error {
			return c.AsUser("set -e\ndir=$(mktemp -d)\ntrap 'rm -rf \"$dir\"' EXIT\n" +
				repo.ClonarFixado(o.VSCode.Repo, o.VSCode.Commit, `"$dir/vscode_nautilus"`) +
				`bash "$dir/vscode_nautilus/install.sh"` + "\n" +
				repo.ClonarFixado(o.CopiarCaminho.Repo, o.CopiarCaminho.Commit, `"$dir/nautilus-copypath"`) +
				`bash "$dir/nautilus-copypath/install.sh"` + "\n")
		},
		func() error { return c.AsUser(projetos.Script) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Extensões do Nautilus instaladas e pasta de projetos criada.")
	return nil
}

// Nautilus adiciona "Abrir com o VSCode" e "Copiar caminho" ao Nautilus e
// cria a pasta de projetos.
func Nautilus(o OpcoesNautilus) core.Module {
	return core.Module{
		ID:    "nautilus",
		Grupo: core.GrupoDesktop,
		Title: "Nautilus: VSCode, copiar caminho e Projetos",
		Desc:  "Adiciona 'Abrir com o VSCode' e 'Copiar caminho' ao menu de contexto do Nautilus e cria a pasta Projetos (diretório XDG e favorito na barra lateral)",
		Run: func(c *core.Ctx) error {
			return instalarNautilus(c, o)
		},
	}
}
