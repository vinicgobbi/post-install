// Package pins fixa o código de terceiros e dos repositórios pessoais que o
// programa executa.
package pins

import "github.com/vinicgobbi/post-install/internal/comum/repo"

// Código de terceiros e dos repositórios pessoais que este programa executa
// fica fixado numa versão conhecida: uma conta comprometida ou um push errado
// na branch principal não chega sozinho às próximas instalações. Para
// atualizar, troque o commit aqui (o scripts/atualizar-pins.sh faz isso).
const (
	// Oh My Zsh e os plugins de fora dele (módulo shell).
	ohMyZshRepo                 = "https://github.com/ohmyzsh/ohmyzsh.git"
	ohMyZshCommit               = "632ed7fc4db05c69070e0aae261a16c0401ce89a"
	zshAutosuggestionsRepo      = "https://github.com/zsh-users/zsh-autosuggestions.git"
	zshAutosuggestionsCommit    = "85919cd1ffa7d2d5412f6d3fe437ebdbeeec4fc5"
	zshSyntaxHighlightingRepo   = "https://github.com/zsh-users/zsh-syntax-highlighting.git"
	zshSyntaxHighlightingCommit = "10fc7635de796905ee7fbc80127096a9ca1f0204"

	vscodeNautilusRepo   = "https://github.com/vinicgobbi/vscode_nautilus.git"
	vscodeNautilusCommit = "77ed67c7b420a3a148c83ce8721f18b9e737cd44"

	copypathRepo   = "https://github.com/vinicgobbi/nautilus-copypath.git"
	copypathCommit = "f2e1c9d0a3b5ed2584539dd9d127cf6121fba599"

	// Applets da Cinnamon Spices (lock keys e KDE Connect), só as pastas deles.
	spicesAppletsRepo   = "https://github.com/linuxmint/cinnamon-spices-applets.git"
	spicesAppletsCommit = "158815230800c4b4146d1b4e787df32a99945440"

	// PKGBUILDs do AUR (CachyOS e Arch), compilados pelo makepkg (veja repo.InstalarAUR).
	aurGoogleChromeRepo          = "https://aur.archlinux.org/google-chrome.git"
	aurGoogleChromeCommit        = "d1468938c8e16b17e8cdd048a08e584a6c93c299"
	aurVisualStudioCodeBinRepo   = "https://aur.archlinux.org/visual-studio-code-bin.git"
	aurVisualStudioCodeBinCommit = "4f3dc3ef8fdf372b70b5293e1d768bab79b07e6a"
	aurMsodbcsqlRepo             = "https://aur.archlinux.org/msodbcsql.git"
	aurMsodbcsqlCommit           = "c3dcdb6b8447f922932b9f86d9f4396f95875562"
	aurMssqlToolsRepo            = "https://aur.archlinux.org/mssql-tools.git"
	aurMssqlToolsCommit          = "588e1f77a09cbec278bc3be4e9a40a7488fd34a2"
	aurPhpSqlsrvRepo             = "https://aur.archlinux.org/php-sqlsrv.git"
	aurPhpSqlsrvCommit           = "9bcc15394f8334a2ccefe0510dc1e40bc6e028e0"
)

// AUR liga cada pacote do AUR usado ao repositório e ao commit fixado do
// PKGBUILD dele.
var AUR = map[string]repo.Pin{
	"google-chrome":          {Repo: aurGoogleChromeRepo, Commit: aurGoogleChromeCommit},
	"visual-studio-code-bin": {Repo: aurVisualStudioCodeBinRepo, Commit: aurVisualStudioCodeBinCommit},
	"msodbcsql":              {Repo: aurMsodbcsqlRepo, Commit: aurMsodbcsqlCommit},
	"mssql-tools":            {Repo: aurMssqlToolsRepo, Commit: aurMssqlToolsCommit},
	"php-sqlsrv":             {Repo: aurPhpSqlsrvRepo, Commit: aurPhpSqlsrvCommit},
}

// OhMyZsh é o Oh My Zsh; PluginsZsh, os plugins de fora dele, na ordem do
// plugins=(...) do .zshrc (o syntax-highlighting tem de ser o último).
var (
	OhMyZsh    = repo.Pin{Repo: ohMyZshRepo, Commit: ohMyZshCommit}
	PluginsZsh = []repo.Pin{
		{Repo: zshAutosuggestionsRepo, Commit: zshAutosuggestionsCommit},
		{Repo: zshSyntaxHighlightingRepo, Commit: zshSyntaxHighlightingCommit},
	}
)

// VSCodeNautilus e CopiarCaminho são as extensões do Nautilus; SpicesApplets,
// os applets da Cinnamon Spices.
var (
	VSCodeNautilus = repo.Pin{Repo: vscodeNautilusRepo, Commit: vscodeNautilusCommit}
	CopiarCaminho  = repo.Pin{Repo: copypathRepo, Commit: copypathCommit}
	SpicesApplets  = repo.Pin{Repo: spicesAppletsRepo, Commit: spicesAppletsCommit}
)
