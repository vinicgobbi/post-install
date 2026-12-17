// Package pins fixa o código de terceiros e dos repositórios pessoais que o
// programa executa.
package pins

import "github.com/vinicgobbi/post-install/internal/comum/repo"

// Código de terceiros e dos repositórios pessoais que este programa executa
// fica fixado numa versão conhecida: uma conta comprometida ou um push errado
// na branch principal não chega sozinho às próximas instalações. Para
// atualizar, troque o commit aqui (o scripts/atualizar-pins.sh faz isso).
const (
	dotfilesRepo   = "https://github.com/vinicgobbi/Dotfiles.git"
	dotfilesCommit = "1e9a97699b70582f87e768f1fe6aa1dde9b58fd6"

	vscodeNautilusRepo   = "https://github.com/vinicgobbi/vscode_nautilus.git"
	vscodeNautilusCommit = "77ed67c7b420a3a148c83ce8721f18b9e737cd44"

	copypathRepo   = "https://github.com/vinicgobbi/nautilus-copypath.git"
	copypathCommit = "f2e1c9d0a3b5ed2584539dd9d127cf6121fba599"

	// Applets da Cinnamon Spices (lock keys e KDE Connect), só as pastas deles.
	spicesAppletsRepo   = "https://github.com/linuxmint/cinnamon-spices-applets.git"
	spicesAppletsCommit = "f27d33bbc094ef1e67a79c25f7ad189532b770da"

	// PKGBUILDs do AUR (CachyOS), compilados pelo makepkg (veja repo.InstalarAUR).
	aurGoogleChromeRepo          = "https://aur.archlinux.org/google-chrome.git"
	aurGoogleChromeCommit        = "3d70e37835387ee6872ed687f2992b85e2d8ea6b"
	aurVisualStudioCodeBinRepo   = "https://aur.archlinux.org/visual-studio-code-bin.git"
	aurVisualStudioCodeBinCommit = "8f755ff99b550d48d96b923fa0ab1b67cf5c5796"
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

// Dotfiles são os dotfiles no commit fixado.
var Dotfiles = repo.Pin{Repo: dotfilesRepo, Commit: dotfilesCommit}

// VSCodeNautilus e CopiarCaminho são as extensões do Nautilus; SpicesApplets,
// os applets da Cinnamon Spices.
var (
	VSCodeNautilus = repo.Pin{Repo: vscodeNautilusRepo, Commit: vscodeNautilusCommit}
	CopiarCaminho  = repo.Pin{Repo: copypathRepo, Commit: copypathCommit}
	SpicesApplets  = repo.Pin{Repo: spicesAppletsRepo, Commit: spicesAppletsCommit}
)
