package core

// IDs dos módulos que a sessão e a TUI tratam à parte: cada desktop tem o
// seu, com o mesmo ID.
const (
	// IDPapelDeParede é o módulo que aplica o papel de parede escolhido.
	IDPapelDeParede = "papel_parede"
	// IDExtensoes é o módulo das extensões do desktop (no GNOME, as do
	// GNOME Shell; no Cinnamon, os applets equivalentes).
	IDExtensoes = "extensoes"
)

// IDsAntigos são os IDs renomeados: o nome antigo continua valendo em
// --modules e --skip, para os scripts de quem já usa o post-install.
var IDsAntigos = map[string]string{
	"atalhos_gnome":   "atalhos",
	"apps_gnome":      "menu_apps",
	"extensoes_gnome": IDExtensoes,
}

// IDAtual é o ID com que o módulo id se chama hoje.
func IDAtual(id string) string {
	if novo, ok := IDsAntigos[id]; ok {
		return novo
	}
	return id
}
