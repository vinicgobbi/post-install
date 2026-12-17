package core

// IDsAntigos são os IDs renomeados: o nome antigo continua valendo em
// --modules e --skip, para os scripts de quem já usa o post-install.
var IDsAntigos = map[string]string{
	"atalhos_gnome":   "atalhos",
	"apps_gnome":      "menu_apps",
	"extensoes_gnome": "extensoes",
}

// IDAtual é o ID com que o módulo id se chama hoje.
func IDAtual(id string) string {
	if novo, ok := IDsAntigos[id]; ok {
		return novo
	}
	return id
}
