package core

// IDs dos módulos que a sessão e a TUI tratam à parte: cada desktop tem o
// seu, com o mesmo ID.
const (
	// IDPapelDeParede é o módulo que aplica o papel de parede escolhido.
	IDPapelDeParede = "papel_parede"
	// IDExtensoes é o módulo das extensões do desktop (no GNOME, as do
	// GNOME Shell; no Cinnamon, os applets equivalentes).
	IDExtensoes = "extensoes"
	// IDGit é o módulo que configura o Git (o Git Credential Manager e a
	// identidade dos commits).
	IDGit = "git_gcm"
)

// IDsAntigos são os IDs renomeados: o nome antigo continua valendo em
// --modules e --skip, para os scripts de quem já usa o post-install.
var IDsAntigos = map[string]string{
	"atalhos_gnome":   "atalhos",
	"apps_gnome":      "menu_apps",
	"extensoes_gnome": IDExtensoes,
}

// Substitutos liga um módulo que saiu de algumas distribuições ao que ficou no
// lugar dele. Diferente dos IDsAntigos, não é o mesmo programa: o --modules
// só avisa, para ninguém receber sem pedir o acesso root do grupo docker, e o
// --skip pula também o substituto. No Silverblue, que mantém o podman, não
// vale.
var Substitutos = map[string]string{"podman": "docker"}

// IDAtual é o ID com que o módulo id se chama hoje.
func IDAtual(id string) string {
	if novo, ok := IDsAntigos[id]; ok {
		return novo
	}
	return id
}
