package repo

// Fingerprints das chaves primárias que assinam cada repositório. As chaves
// são baixadas dos sites oficiais e conferidas contra estes valores antes de
// serem instaladas, para um download adulterado não virar repositório
// confiável do sistema.
const (
	FprMicrosoft = "BC528686B50D79E339D3721CEB3E94ADBE1229CF"
	// O keyring do GitHub CLI traz a chave atual e a anterior (expirada).
	FprGitHubCLI    = "7F38BBB59D064DBCB3D84D725612B36462313325"
	FprGitHubCLIOld = "2C6106201985B60E6C7AC87323F3D4EA75716059"
	FprTailscale    = "2596A99EAAB33821893C0A79458CA832957F5868"
	// Google Linux Packages Signing Authority (Chrome).
	FprGoogle = "EB4C1BFD4F042F6DDDCCEC917721F63BD38B4796"
	// Chave de 2025 da Microsoft, que assina os repositórios do RHEL 10 e do
	// Ubuntu 26.04 (packages.microsoft.com/keys/microsoft-2025.asc; o
	// fingerprint também está em learn.microsoft.com/linux/packages e é o da
	// chave no packages-microsoft-prod.deb do 26.04).
	FprMicrosoft2025 = "AA86F75E427A19DD33346403EE4D7792F748182B"
	// mise releases <release@mise.jdx.dev> (mise.jdx.dev/gpg-key.pub, o
	// mesmo fingerprint publicado no keys.openpgp.org).
	FprMise = "24853EC9F655CE80B48E6C3A8B81C9D17413A06D"
	// Anthropic Claude Code Release Signing <security@anthropic.com>
	// (downloads.claude.ai/keys/claude-code.asc; o fingerprint está em
	// code.claude.com/docs/en/setup).
	FprClaudeCode = "31DDDE24DDFAB679F42D7BD2BAA929FF1A7ECACE"
	// Docker Release (CE deb) e (CE rpm) <docker@docker.com>: cada
	// repositório tem a sua (download.docker.com/linux/ubuntu/gpg e
	// download.docker.com/linux/fedora/gpg).
	FprDockerAPT = "9DC858229FC7DD38854AE2D88D81803C0EBFCD88"
	FprDockerRPM = "060A61C51B558A7F742B77AAC52FEB6B621E9F35"
	// Chave primária do Chaotic-AUR (Pedro Henrique Lara Campos), que assina
	// o chaotic-keyring e a lista de mirrors (aur.chaotic.cx/docs).
	FprChaoticAUR = "EF925EA60F33D0CB85C44AD13056513887B78AEB"
)
