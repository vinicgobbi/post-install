# O shell faz parte do post-install, não de um repositório de dotfiles

O Zsh, o Oh My Zsh, o tema e os aliases do autor eram aplicados pelo `bootstrap.sh` do repositório Dotfiles, clonado num commit fixado durante a instalação. O post-install era o único que usava esse repositório. Mesmo assim, a separação custava caro: cada mudança no shell exigia um PR diário só para atualizar o commit fixado, a instalação dependia de git e de rede para clonar os dotfiles (no host e de novo na box do Silverblue), e o bootstrap não tinha teste. Por isso o módulo `shell` passou a ser código Go, com os arquivos em `Config/comum/zsh/`, e o repositório Dotfiles foi arquivado.

## Considered Options

- **Manter o repositório separado**: só se justificaria com um segundo usuário dos dotfiles, como rodar o `bootstrap.sh` à mão ou usar o perfil do PowerShell no Windows. Nenhum dos dois acontece mais.
- **Embutir o `bootstrap.sh` com `go:embed`**: a mudança seria menor, mas o script continuaria sem teste, e as edições do `.zshrc` continuariam em `sed`.

## Consequences

- A configuração pessoal do autor convive com a ferramenta: o módulo `shell` é marcado com ⚠ e só vem no perfil `completo`.
- O Oh My Zsh e os plugins são código de terceiros fixados por commit em `internal/pins` e seguem o fluxo do `pins.yml`. Depois de instalado, o Oh My Zsh se atualiza sozinho (`omz update`), como faria pelo `install.sh` dele.
