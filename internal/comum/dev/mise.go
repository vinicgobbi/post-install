package dev

import "github.com/vinicgobbi/post-install/internal/core"

func InstalarRust(c *core.Ctx, buildPkgs ...string) error {
	c.Log.Infof("Instalando o Rust pelo mise e compilando eza/topgrade/cargo-update via cargo...")
	err := step(
		func() error { return c.Pacotes.Instalar(c, nil, buildPkgs...) },
		func() error {
			return c.AsUser(`set -e
mise use -g rust@stable
mise exec -- cargo install --locked eza topgrade cargo-update
`)
		},
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Rust (mise), eza, topgrade e cargo-update instalados para %s.", c.User)
	return nil
}

// scriptNode instala o Node LTS e o pnpm pelo mise e tira dos rc a
// inicialização do fnm que versões anteriores escreviam.
const scriptNode = `set -e
mise use -g node@lts pnpm@latest

for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sed -i -e '/^# fnm (Node) — post-install$/d' \
        -e '/^export PATH="\$HOME\/\.local\/share\/fnm:\$PATH"$/d' \
        -e '/^eval "\$(fnm env --shell [a-z]*)"$/d' "$rc"
done
`

// ScriptMise ativa o mise no .zshrc e no .bashrc (uma vez só). Roda depois
// do módulo shell, que troca pelo template do Oh My Zsh um ~/.zshrc que
// não o carrega.
const ScriptMise = `for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sh=$(basename "$rc" rc | tr -d .)
    grep -qF 'mise activate' "$rc" || printf '\n# mise (Node, pnpm, Rust) — post-install\neval "$(mise activate %s)"\n' "$sh" >> "$rc"
done
`

// Node é o módulo do Node LTS e do pnpm pelo mise, para o usuário.
func Node() core.Module {
	return core.Module{
		ID:    "node",
		Grupo: core.GrupoDesenvolvimento,
		Title: "Node.js e pnpm (mise)",
		Desc:  "Node LTS e pnpm pelo mise, para o usuário",
		Deps:  []string{"mise"},
		Run: func(c *core.Ctx) error {
			c.Log.Infof("Instalando o Node LTS e o pnpm pelo mise para %s...", c.User)
			if err := c.AsUser(scriptNode); err != nil {
				return err
			}
			c.Log.Successf("Node LTS e pnpm instalados pelo mise para %s.", c.User)
			return nil
		},
	}
}
