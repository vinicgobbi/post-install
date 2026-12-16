package modules

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/gvariant"
	"github.com/vinicgobbi/post-install/internal/comum/menu"
	"github.com/vinicgobbi/post-install/internal/comum/usuario"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/desktop/kde"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

var appsGnome = comVariantes(naHora(gnome.Menu(nil), func(c *Ctx) Module { return gnome.Menu(desktopsAtuais(c)) }), Module{
	Arch: &Variante{},
	// No Plasma, os painéis inteiros (com os apps fixados) vêm de um modelo
	// exportado da máquina de referência (veja kde_painel.go).
	KDE:        comoVariante(kde.Paineis()),
	Fedora:     &Variante{},
	Silverblue: &Variante{},
	// O menu do Cinnamon já separa os apps pelas categorias e não tem pastas
	// configuráveis: só os favoritos dele (org.cinnamon favorite-apps), além
	// dos apps fixados na barra de tarefas do painel.
	Mint: &Variante{
		Title: "Favoritos do menu e da barra de tarefas",
		Desc:  "Põe os apps de programação (pasta Development de GNOME/pastas.txt), em ordem alfabética, nos favoritos do menu do Cinnamon e fixa os de GNOME/favoritos.txt na barra de tarefas do painel",
		Run:   aplicarFavoritosCinnamon,
	},
})

// appletBarraCinnamon é o applet da barra de tarefas do painel do Cinnamon;
// os apps fixados ficam na chave pinned-apps da configuração de cada
// instância dele (uma por painel).
const appletBarraCinnamon = "grouped-window-list@cinnamon.org"

// pastaProgramacao é a seção de GNOME/pastas.txt cujos apps vão para os
// favoritos do menu do Cinnamon.
const pastaProgramacao = "Development"

// aplicarFavoritosCinnamon separa o que no GNOME é uma coisa só: os favoritos
// do menu do Cinnamon ficam com os apps de programação, em ordem alfabética,
// e a barra de tarefas do painel, com os apps de GNOME/favoritos.txt.
func aplicarFavoritosCinnamon(c *Ctx) error {
	home, err := usuario.Home(c)
	if err != nil {
		return err
	}
	dirs := menu.Dirs(home)
	apps := menu.Instalados(c, dirs, desktopsAtuais(c))
	c.Log.Infof("%d apps visíveis no menu.", len(apps))
	if err := favoritosMenuCinnamon(c, dirs, apps); err != nil {
		return err
	}
	return fixarBarraCinnamon(c, home, dirs, apps)
}

// favoritosMenuCinnamon põe nos favoritos do menu os apps que no GNOME
// ficariam na pasta de programação (pelas mesmas regras de GNOME/pastas.txt),
// em ordem alfabética do nome exibido.
func favoritosMenuCinnamon(c *Ctx, dirs []string, apps map[string][]string) error {
	pastas, err := menu.LerPastas(c, filepath.Join(c.GNOMEDir, "pastas.txt"))
	if errors.Is(err, os.ErrNotExist) {
		c.Log.Warnf("GNOME/pastas.txt não encontrado: mantendo os favoritos atuais do menu.")
		return nil
	}
	if err != nil {
		return err
	}
	i := slices.IndexFunc(pastas, func(p menu.Pasta) bool { return p.Nome == pastaProgramacao })
	if i < 0 {
		c.Log.Warnf("Pasta [%s] não encontrada em GNOME/pastas.txt: mantendo os favoritos atuais do menu.", pastaProgramacao)
		return nil
	}
	escolhidos := menu.OrdenarPorNome(c, dirs, menu.Organizar(pastas, apps)[i].Membros)
	if len(escolhidos) == 0 {
		c.Log.Warnf("Nenhum app de programação instalado: mantendo os favoritos atuais do menu.")
		return nil
	}
	c.Log.Infof("Favoritos do menu: %s", strings.Join(escolhidos, ", "))
	ids := make([]string, len(escolhidos))
	for i, id := range escolhidos {
		ids[i] = idCinnamon(c, dirs, id)
	}
	if err := c.AsUser("gsettings set org.cinnamon favorite-apps " + shQuote(gvariant.Strv(ids))); err != nil {
		return err
	}
	c.Log.Successf("Favoritos do menu de apps aplicados.")
	return nil
}

// fixarBarraCinnamon fixa na barra de tarefas os apps de GNOME/favoritos.txt.
func fixarBarraCinnamon(c *Ctx, home string, dirs []string, apps map[string][]string) error {
	favs, err := menu.LerFavoritos(c, filepath.Join(c.GNOMEDir, "favoritos.txt"))
	if errors.Is(err, os.ErrNotExist) {
		c.Log.Warnf("GNOME/favoritos.txt não encontrado: mantendo os apps fixados na barra de tarefas.")
		return nil
	}
	if err != nil {
		return err
	}
	configs := configsBarraCinnamon(c, home)
	if len(configs) == 0 {
		c.Log.Warnf("Barra de tarefas do Cinnamon (%s) ainda não configurada: entre uma vez na sessão do Cinnamon e rode de novo para fixar os apps nela.", appletBarraCinnamon)
		return nil
	}
	escolhidos := menu.EscolherFavoritos(favs, apps)
	c.Log.Infof("Fixados na barra: %s", strings.Join(escolhidos, ", "))
	fixados := make([]string, len(escolhidos))
	for i, id := range escolhidos {
		fixados[i] = idCinnamon(c, dirs, id)
	}
	if err := c.AsUser(scriptFixarBarraCinnamon(configs, fixados)); err != nil {
		return err
	}
	c.Log.Successf("Apps fixados na barra de tarefas.")
	return nil
}

// configsBarraCinnamon devolve os arquivos de configuração das instâncias da
// barra de tarefas (~/.config/cinnamon/spices/<applet>/<instância>.json). O
// Cinnamon só os cria quando o applet carrega pela primeira vez.
func configsBarraCinnamon(a arquivos, home string) []string {
	dir := filepath.Join(home, ".config/cinnamon/spices", appletBarraCinnamon)
	var out []string
	a.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && path != dir {
			return fs.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, ".json") {
			out = append(out, path)
		}
		return nil
	})
	slices.Sort(out)
	return out
}

// idCinnamon é o ID que o Cinnamon usa para o app, nos favoritos do menu e
// na barra de tarefas: o dos apps Flatpak leva o sufixo ":flatpak" (sem ele,
// o lookup_app não acha o app, que some da lista sem aviso).
// Vale o diretório de maior prioridade em que o .desktop existe.
func idCinnamon(a arquivos, dirs []string, id string) string {
	for _, d := range dirs {
		if existe(a, filepath.Join(d, id)) {
			if strings.Contains(d, "/flatpak/exports/") {
				return id + ":flatpak"
			}
			return id
		}
	}
	return id
}

// scriptFixarBarraCinnamon grava os apps fixados em cada configuração da
// barra de tarefas e recarrega o applet (pelo D-Bus do Cinnamon, se a sessão
// estiver aberta), que só lê a lista ao carregar. Sem sessão, a lista vale
// no próximo login.
func scriptFixarBarraCinnamon(configs, fixados []string) string {
	lista := func(items []string) string {
		b, _ := json.Marshal(items)
		return string(b)
	}
	return "python3 - <<'POST_INSTALL_FIXADOS'\n" +
		"import json, subprocess\n" +
		"fixados = " + lista(fixados) + "\n" +
		"for arq in " + lista(configs) + ":\n" +
		"    with open(arq) as f:\n" +
		"        cfg = json.load(f)\n" +
		"    cfg.setdefault('pinned-apps', {'type': 'generic', 'default': []})['value'] = fixados\n" +
		"    with open(arq, 'w') as f:\n" +
		"        json.dump(cfg, f, indent=4)\n" +
		"try:\n" +
		"    subprocess.run(['gdbus', 'call', '--session', '--dest', 'org.Cinnamon', '--object-path', '/org/Cinnamon',\n" +
		"                    '--method', 'org.Cinnamon.ReloadXlet', '" + appletBarraCinnamon + "', 'APPLET'],\n" +
		"                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=10)\n" +
		"except (OSError, subprocess.TimeoutExpired):\n" +
		"    pass\n" +
		"POST_INSTALL_FIXADOS"
}

// ---- Configuração ----

// ---- Apps instalados ----

// desktopsAtuais são os nomes que o desktop usa em OnlyShowIn/NotShowIn (o
// Ubuntu acrescenta "ubuntu", como em XDG_CURRENT_DESKTOP=ubuntu:GNOME, e o
// Zorin, "zorin"; o Cinnamon é "X-Cinnamon").
func desktopsAtuais(c *Ctx) []string {
	if ehMint(c) {
		return []string{"X-Cinnamon"}
	}
	if c.Sys.ID == "ubuntu" || c.Sys.ID == sysinfo.IDZorin {
		return []string{c.Sys.ID, "GNOME"}
	}
	return []string{"GNOME"}
}

// ---- Organização ----
