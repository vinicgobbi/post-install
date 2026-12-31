package arch

import (
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
)

// instalarPacote instala um pacote dos repositórios configurados (os
// oficiais e o Chaotic-AUR).
func instalarPacote(nome, pkg string) func(c *core.Ctx) error {
	return func(c *core.Ctx) error {
		c.Log.Infof("Instalando o %s...", nome)
		if err := c.Pacotes.Instalar(c, nil, pkg); err != nil {
			return err
		}
		c.Log.Successf("%s instalado.", nome)
		return nil
	}
}

// Chrome instala o Google Chrome.
func Chrome() core.Module {
	return core.Module{
		ID:    "chrome",
		Grupo: core.GrupoAplicativos,
		Title: "Google Chrome",
		Desc:  "Instala o Google Chrome pelo Chaotic-AUR (google-chrome, já compilado)",
		Deps:  []string{idChaotic},
		Run:   instalarPacote("Google Chrome", "google-chrome"),
	}
}

// VSCode instala o Visual Studio Code da Microsoft (o "code" dos
// repositórios oficiais é o Code - OSS).
func VSCode() core.Module {
	return core.Module{
		ID:    "vscode",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Visual Studio Code",
		Desc:  "VSCode da Microsoft pelo Chaotic-AUR (visual-studio-code-bin, já compilado)",
		Deps:  []string{idChaotic},
		Run:   instalarPacote("VSCode", "visual-studio-code-bin"),
	}
}

// Paru instala o paru, o AUR helper do usuário. O post-install não o
// executa: ele pede sudo no meio da compilação, e o que vem do AUR aqui passa
// pelo repo.InstalarAUR.
func Paru() core.Module {
	return core.Module{
		ID:    "paru",
		Grupo: core.GrupoTerminal,
		Title: "paru",
		Desc:  "Instala o paru (AUR helper) pelo Chaotic-AUR, para uso do usuário; o post-install não o executa",
		Deps:  []string{idChaotic},
		Run:   instalarPacote("paru", "paru"),
	}
}

// Node instala o Node LTS e o pnpm pelo mise. No Arch, a libatomic, que o
// binário oficial do Node usa, é um pacote à parte.
func Node() core.Module {
	m := dev.Node()
	run := m.Run
	m.Run = func(c *core.Ctx) error {
		if err := c.Pacotes.Instalar(c, nil, "libatomic"); err != nil {
			return err
		}
		return run(c)
	}
	return m
}

// BotoesJanela é o temas_yaru do CachyOS (só os botões das janelas), com a
// descrição do Arch.
func BotoesJanela() core.Module {
	m := cachyos.TemasYaru()
	m.Desc = "Ativa os botões de minimizar e maximizar nas janelas do GNOME, se ainda não estiverem (o tema não muda)"
	return m
}
