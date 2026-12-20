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

// scriptRuby instala o Ruby pelo mise e o Bundler e o Jekyll como gems dele.
// O ~/.default-gems faz o mise reinstalá-las em cada Ruby novo. Tira dos rc o
// GEM_HOME que versões anteriores escreviam: ele desviaria as gems do Ruby do
// mise para a pasta antiga.
const scriptRuby = `set -e
for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sed -i -e '/^# Gems do Ruby na home do usuário (gem\/bundle sem sudo) — post-install$/d' \
        -e '/^export GEM_HOME="\$HOME\/\.local\/share\/gem"$/d' \
        -e '/^export PATH="\$GEM_HOME\/bin:\$PATH"$/d' "$rc"
done
unset GEM_HOME

for gem in bundler jekyll; do
    grep -qxF "$gem" "$HOME/.default-gems" 2>/dev/null || echo "$gem" >> "$HOME/.default-gems"
done

mise use -g ruby@latest
mise exec -- gem install --no-document bundler jekyll
mise exec -- bundle config set --global path vendor/bundle
`

func InstalarRuby(c *core.Ctx, pkgs ...string) error {
	c.Log.Infof("Instalando as dependências de compilação do Ruby...")
	if err := c.Pacotes.Instalar(c, nil, pkgs...); err != nil {
		return err
	}

	c.Log.Infof("Instalando Ruby, Bundler e Jekyll pelo mise para %s (o Ruby é compilado; leva alguns minutos)...", c.User)
	// "path vendor/bundle" (global, em ~/.bundle/config): o bundle install
	// de cada projeto grava as gems dentro do próprio projeto. O Jekyll já
	// ignora vendor/ no build, e o .gitignore do "jekyll new" também.
	if err := c.AsUser(scriptRuby); err != nil {
		return err
	}
	c.Log.Successf("Ruby (mise), Bundler e Jekyll instalados para %s (projetos em vendor/bundle).", c.User)
	return nil
}

// ScriptMise ativa o mise no .zshrc e no .bashrc (uma vez só). Roda depois
// do módulo shell, que troca pelo template do Oh My Zsh um ~/.zshrc que
// não o carrega.
const ScriptMise = `for rc in "$HOME/.zshrc" "$HOME/.bashrc"; do
    [ -f "$rc" ] || continue
    sh=$(basename "$rc" rc | tr -d .)
    grep -qF 'mise activate' "$rc" || printf '\n# mise (Node, pnpm, Ruby, Rust) — post-install\neval "$(mise activate %s)"\n' "$sh" >> "$rc"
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
