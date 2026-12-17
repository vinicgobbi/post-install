// Package menu lê os apps instalados (os .desktop visíveis no menu) e os
// arquivos de favoritos e de pastas (Config/comum/favoritos.txt e Config/comum/pastas.txt),
// e decide em que pasta cada app fica. Serve ao GNOME e ao Cinnamon.
package menu

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

// OrdenarPorNome ordena os IDs pelo nome que o menu mostra (Name do
// .desktop), sem diferenciar maiúsculas; o ID desempata.
func OrdenarPorNome(a arquivos, dirs, ids []string) []string {
	nome := map[string]string{}
	for _, id := range ids {
		nome[id] = strings.ToLower(nomeDesktop(a, dirs, id))
	}
	out := slices.Clone(ids)
	slices.SortFunc(out, func(x, y string) int {
		if c := strings.Compare(nome[x], nome[y]); c != 0 {
			return c
		}
		return strings.Compare(x, y)
	})
	return out
}

// nomeDesktop devolve o Name do .desktop de maior prioridade do app (ou o
// próprio ID, se não achar).
func nomeDesktop(a arquivos, dirs []string, id string) string {
	for _, d := range dirs {
		data, err := a.ReadFile(filepath.Join(d, id))
		if err != nil {
			continue
		}
		dentro := false
		sc := bufio.NewScanner(bytes.NewReader(data))
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			linha := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(linha, "[") {
				if dentro {
					break
				}
				dentro = linha == "[Desktop Entry]"
				continue
			}
			if v, ok := strings.CutPrefix(linha, "Name="); ok && dentro {
				return strings.TrimSpace(v)
			}
		}
		break
	}
	return id
}

// Pasta é uma seção de Config/comum/pastas.txt.
type Pasta struct {
	Nome       string
	Diretorio  string // .directory com o nome traduzido (opcional)
	Categorias []string
	Apps       []string // IDs de .desktop colocados na pasta à força
}

// LerPastas lê as seções "[Nome]" com "diretorio = X.directory",
// "categorias = A B" e "apps = x y", na ordem do arquivo (que é a
// prioridade).
func LerPastas(a arquivos, path string) ([]Pasta, error) {
	data, err := a.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []Pasta
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		if nome, ok := strings.CutPrefix(linha, "["); ok {
			out = append(out, Pasta{Nome: strings.TrimSpace(strings.TrimSuffix(nome, "]"))})
			continue
		}
		k, v, ok := strings.Cut(linha, "=")
		if !ok || len(out) == 0 {
			return nil, fmt.Errorf("%s: linha inválida: %q", filepath.Base(path), linha)
		}
		p := &out[len(out)-1]
		switch strings.TrimSpace(k) {
		case "diretorio":
			p.Diretorio = strings.TrimSpace(v)
		case "categorias":
			p.Categorias = strings.Fields(v)
		case "apps":
			p.Apps = strings.Fields(v)
		default:
			return nil, fmt.Errorf("%s: chave desconhecida %q em [%s]", filepath.Base(path), strings.TrimSpace(k), p.Nome)
		}
	}
	return out, sc.Err()
}

// LerFavoritos lê um favorito por linha, com alternativas separadas por "|".
func LerFavoritos(a arquivos, path string) ([][]string, error) {
	data, err := a.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out [][]string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		var alts []string
		for _, a := range strings.Split(linha, "|") {
			if a = strings.TrimSpace(a); a != "" {
				alts = append(alts, a)
			}
		}
		out = append(out, alts)
	}
	return out, sc.Err()
}

// EscolherFavoritos fica, de cada linha, com a primeira alternativa
// instalada.
func EscolherFavoritos(favs [][]string, apps map[string][]string) []string {
	var out []string
	for _, alts := range favs {
		for _, a := range alts {
			if _, ok := apps[a]; ok && !slices.Contains(out, a) {
				out = append(out, a)
				break
			}
		}
	}
	return out
}

// Dirs são as pastas de .desktop, da maior para a menor
// prioridade (a primeira ocorrência de um ID vale, como no GNOME).
func Dirs(home string) []string {
	return []string{
		filepath.Join(home, ".local/share/applications"),
		filepath.Join(home, ".local/share/flatpak/exports/share/applications"),
		"/var/lib/flatpak/exports/share/applications",
		"/usr/local/share/applications",
		"/usr/share/applications",
		"/var/lib/snapd/desktop/applications",
	}
}

// Instalados devolve os apps visíveis no menu (ID do .desktop ->
// categorias). O ID de um arquivo em subpasta segue a especificação:
// applications/kde/foo.desktop -> kde-foo.desktop.
func Instalados(a arquivos, dirs, desktops []string) map[string][]string {
	vistos := map[string]bool{}
	apps := map[string][]string{}
	for _, dir := range dirs {
		a.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".desktop") {
				return nil
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return nil
			}
			id := strings.ReplaceAll(rel, string(filepath.Separator), "-")
			if vistos[id] {
				return nil
			}
			vistos[id] = true
			if cats, visivel := lerDesktop(a, path, desktops); visivel {
				apps[id] = cats
			}
			return nil
		})
	}
	return apps
}

// lerDesktop lê o grupo [Desktop Entry] e diz se o app aparece no menu do
// GNOME (Type=Application, sem NoDisplay/Hidden, respeitando OnlyShowIn,
// NotShowIn e TryExec), devolvendo as categorias.
func lerDesktop(a arquivos, path string, desktops []string) (cats []string, visivel bool) {
	data, err := a.ReadFile(path)
	if err != nil {
		return nil, false
	}
	kv := map[string]string{}
	dentro := false
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(linha, "[") {
			if dentro {
				break
			}
			dentro = linha == "[Desktop Entry]"
			continue
		}
		if !dentro || linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		if k, v, ok := strings.Cut(linha, "="); ok {
			kv[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	lista := func(k string) []string {
		var out []string
		for _, s := range strings.Split(kv[k], ";") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	cruza := func(a, b []string) bool {
		return slices.ContainsFunc(a, func(s string) bool { return slices.Contains(b, s) })
	}
	// O menu do Cinnamon também mostra os apps só do GNOME (o Terminal do
	// Mint vem com OnlyShowIn=GNOME;Unity;), mas o NotShowIn=GNOME não o
	// afeta.
	mostraEm := desktops
	if slices.Contains(desktops, "X-Cinnamon") {
		mostraEm = append(slices.Clone(desktops), "GNOME")
	}
	switch {
	case kv["Type"] != "Application", kv["NoDisplay"] == "true", kv["Hidden"] == "true":
		return nil, false
	case kv["OnlyShowIn"] != "" && !cruza(lista("OnlyShowIn"), mostraEm):
		return nil, false
	case cruza(lista("NotShowIn"), desktops):
		return nil, false
	case kv["TryExec"] != "" && !executavel(a, kv["TryExec"]):
		return nil, false
	}
	return lista("Categories"), true
}

func executavel(a arquivos, prog string) bool {
	if filepath.IsAbs(prog) {
		info, err := a.Stat(prog)
		return err == nil && info.Mode()&0o111 != 0
	}
	_, err := a.LookPath(prog)
	return err == nil
}

// Organizacao é o resultado para uma pasta: os apps que ela vai mostrar
// (membros), os que precisam ser listados explicitamente em "apps" (os
// colocados à força, que não batem pelas categorias) e os que batem pelas
// categorias mas ficaram em outra pasta ("excluded-apps").
type Organizacao struct {
	Membros, Apps, Excluidos []string
}

// Organizar decide uma única pasta para cada app instalado: a que o
// lista em "apps" ou, senão, a primeira (na ordem do arquivo) cujas
// categorias ele declare. Como o GNOME mostra um app em toda pasta cujas
// categorias batam, os que ficaram em outra pasta entram no excluded-apps.
func Organizar(pastas []Pasta, apps map[string][]string) []Organizacao {
	org := make([]Organizacao, len(pastas))
	destino := map[string]int{}
	ids := make([]string, 0, len(apps))
	for id := range apps {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	for _, id := range ids {
		destino[id] = -1
		for i, p := range pastas {
			if slices.Contains(p.Apps, id) {
				destino[id] = i
				break
			}
		}
		if destino[id] >= 0 {
			continue
		}
		for i, p := range pastas {
			if cruzaCategorias(p.Categorias, apps[id]) {
				destino[id] = i
				break
			}
		}
	}

	for _, id := range ids {
		d := destino[id]
		for i, p := range pastas {
			bate := cruzaCategorias(p.Categorias, apps[id])
			switch {
			case i == d:
				org[i].Membros = append(org[i].Membros, id)
				if !bate {
					org[i].Apps = append(org[i].Apps, id)
				}
			case bate:
				org[i].Excluidos = append(org[i].Excluidos, id)
			}
		}
	}
	return org
}

func cruzaCategorias(a, b []string) bool {
	return slices.ContainsFunc(a, func(s string) bool { return slices.Contains(b, s) })
}

// Soltos são os apps que não caíram em nenhuma pasta.
func Soltos(org []Organizacao, apps map[string][]string) []string {
	var out []string
	for id := range apps {
		if !slices.ContainsFunc(org, func(o Organizacao) bool { return slices.Contains(o.Membros, id) }) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// arquivos é o acesso de leitura à máquina. O *runner.Runner implementa (com
// Host nil, lê a máquina real; nos testes, um Host falso).
type arquivos interface {
	ReadFile(path string) ([]byte, error)
	Stat(path string) (fs.FileInfo, error)
	WalkDir(root string, fn fs.WalkDirFunc) error
	LookPath(name string) (string, error)
}
