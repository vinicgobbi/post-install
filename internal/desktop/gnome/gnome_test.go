package gnome

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/gvariant"
	"github.com/vinicgobbi/post-install/internal/comum/menu"
	"github.com/vinicgobbi/post-install/internal/runner"
)

// maquinaReal lê a máquina real (os arquivos do repositório).
var maquinaReal arquivos = &runner.Runner{}

func TestIdPasta(t *testing.T) {
	for nome, want := range map[string]string{"Comunicação": "comunicacao", "Sound & Video": "sound---video", "Games": "games"} {
		if got := idPasta(nome); got != want {
			t.Errorf("idPasta(%q) = %q, esperado %q", nome, got, want)
		}
	}
}

// A lista real (Config/gnome/extensoes.txt) resolvida numa máquina falsa com as
// extensões que o Ubuntu traz, e numa sem nenhuma (o Fedora): o resultado
// não pode depender de onde o teste roda.
func TestLerListaExtensoes(t *testing.T) {
	real, err := os.ReadFile("../../../Config/gnome/extensoes.txt")
	if err != nil {
		t.Fatal(err)
	}
	maquina := func(sistema ...string) arquivos {
		fs := fstest.MapFS{"lista.txt": {Data: real}}
		for _, uuid := range sistema {
			fs["usr/share/gnome-shell/extensions/"+uuid+"/metadata.json"] = &fstest.MapFile{Data: []byte("{}")}
		}
		return maquinaFalsa{fs}
	}
	doUbuntu := []string{"snapd-prompting@canonical.com", "snapd-search-provider@canonical.com", "tiling-assistant@ubuntu.com",
		"ubuntu-appindicators@ubuntu.com", "ubuntu-dock@ubuntu.com", "web-search-provider@ubuntu.com", "ding@rastersoft.com"}

	fedora, _, _, err := lerListaExtensoes(maquina(), "/lista.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, uuid := range []string{"dash-to-dock@micxgx.gmail.com", "appindicatorsupport@rgcjonas.gmail.com", "tiling-assistant@leleat-on-github"} {
		if !slices.Contains(fedora, uuid) {
			t.Errorf("Fedora sem %s: %v", uuid, fedora)
		}
	}
	if slices.ContainsFunc(fedora, func(u string) bool { return slices.Contains(doUbuntu, u) }) || len(fedora) != 12 {
		t.Errorf("Fedora com extensões do Ubuntu ou contagem errada: %v", fedora)
	}

	ativar, desativar, git, err := lerListaExtensoes(maquina(doUbuntu...), "/lista.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(ativar) != 15 || !slices.Contains(ativar, "gsconnect@andyholmes.github.io") || !slices.Contains(ativar, "ubuntu-dock@ubuntu.com") ||
		slices.Contains(ativar, "dash-to-dock@micxgx.gmail.com") {
		t.Errorf("ativar = %v", ativar)
	}
	if !slices.Equal(desativar, []string{"ding@rastersoft.com"}) {
		t.Errorf("desativar = %v", desativar)
	}
	if !slices.Contains(ativar, "nowpill@vinicgobbi.dev.br") || git["nowpill@vinicgobbi.dev.br"].Repo != "https://github.com/vinicgobbi/gnome-extension-nowpill.git" ||
		len(git["nowpill@vinicgobbi.dev.br"].Ref) != 40 || len(git) != 1 {
		t.Errorf("git = %v", git)
	}

	// Zorin: a barra e o AppIndicator dele entram no lugar dos do Ubuntu, sem
	// baixar o Dash to Dock por cima da barra.
	zorin, _, _, err := lerListaExtensoes(maquina("zorin-taskbar@zorinos.com", "zorin-appindicator@zorinos.com"), "/lista.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, uuid := range []string{"zorin-taskbar@zorinos.com", "zorin-appindicator@zorinos.com", "tiling-assistant@leleat-on-github"} {
		if !slices.Contains(zorin, uuid) {
			t.Errorf("Zorin sem %s: %v", uuid, zorin)
		}
	}
	if slices.Contains(zorin, "dash-to-dock@micxgx.gmail.com") || slices.Contains(zorin, "appindicatorsupport@rgcjonas.gmail.com") ||
		slices.ContainsFunc(zorin, func(u string) bool { return slices.Contains(doUbuntu, u) }) {
		t.Errorf("Zorin com a dock/AppIndicator do Ubuntu ou do extensions.gnome.org: %v", zorin)
	}
}

func TestOrganizarPastas(t *testing.T) {
	pastas, err := menu.LerPastas(maquinaReal, "../../../Config/comum/pastas.txt")
	if err != nil {
		t.Fatal(err)
	}
	// Amostra real (Ubuntu 26.04 com os Flatpaks do post-install).
	apps := map[string][]string{
		"com.valvesoftware.Steam.desktop":          {"Network", "FileTransfer", "Game"},
		"org.gnome.Boxes.desktop":                  {"GNOME", "GTK", "System", "Development", "Emulator"},
		"com.microsoft.VSCode.desktop":             {"TextEditor", "Development", "IDE"},
		"com.discordapp.Discord.desktop":           {"Network", "InstantMessaging"},
		"org.remmina.Remmina.desktop":              {"GTK", "GNOME", "X-GNOME-NetworkSettings", "Network"},
		"org.telegram.desktop.desktop":             {"Chat", "Network", "InstantMessaging", "Qt"},
		"firefox.desktop":                          {"GNOME", "GTK", "Network", "WebBrowser"},
		"org.gnome.Papers.desktop":                 {"GNOME", "GTK", "Office", "Viewer", "Graphics", "2DGraphics", "VectorGraphics"},
		"io.github.nolight132.sonora.desktop":      {"AudioVideo", "Audio", "Player"},
		"org.gnome.DiskUtility.desktop":            {"GNOME", "GTK", "Utility", "X-GNOME-Utilities", "Settings", "HardwareSettings"},
		"org.gnome.Calculator.desktop":             {"GNOME", "GTK", "Utility", "Calculator"},
		"com.github.tchx84.Flatseal.desktop":       {"Utility"},
		"org.libreoffice.LibreOffice.draw.desktop": {"Office", "FlowChart", "Graphics", "2DGraphics", "VectorGraphics"},
		"sem-categoria.desktop":                    nil,
	}
	org := menu.Organizar(pastas, apps)
	pastaDe := func(id string) string {
		for i, o := range org {
			if slices.Contains(o.Membros, id) {
				return pastas[i].Nome
			}
		}
		return ""
	}
	esperado := map[string]string{
		"com.valvesoftware.Steam.desktop":          "Games",
		"org.gnome.Boxes.desktop":                  "System", // forçado em "apps", apesar de Development
		"com.microsoft.VSCode.desktop":             "Development",
		"com.discordapp.Discord.desktop":           "Communication",
		"org.remmina.Remmina.desktop":              "Internet",
		"org.telegram.desktop.desktop":             "Communication",
		"firefox.desktop":                          "Internet",
		"org.gnome.Papers.desktop":                 "Office",
		"io.github.nolight132.sonora.desktop":      "Multimedia",
		"org.gnome.DiskUtility.desktop":            "System",
		"org.gnome.Calculator.desktop":             "Utilities",
		"com.github.tchx84.Flatseal.desktop":       "System",
		"org.libreoffice.LibreOffice.draw.desktop": "Office",
		"sem-categoria.desktop":                    "",
	}
	for id, want := range esperado {
		if got := pastaDe(id); got != want {
			t.Errorf("%s ficou em %q, esperado %q", id, got, want)
		}
	}
	// O GNOME mostraria a Steam também em Internet e o Boxes em
	// Development (pelas categorias): precisam estar excluídos lá.
	idx := func(nome string) int {
		return slices.IndexFunc(pastas, func(p menu.Pasta) bool { return p.Nome == nome })
	}
	if !slices.Contains(org[idx("Internet")].Excluidos, "com.valvesoftware.Steam.desktop") ||
		!slices.Contains(org[idx("Development")].Excluidos, "org.gnome.Boxes.desktop") {
		t.Errorf("excluded-apps incompletos: Internet %v / Desenvolvimento %v", org[idx("Internet")].Excluidos, org[idx("Development")].Excluidos)
	}
	// Forçados sem categoria que bata precisam ir em "apps"; os que batem, não.
	if !slices.Contains(org[idx("Internet")].Apps, "org.remmina.Remmina.desktop") ||
		slices.Contains(org[idx("Communication")].Apps, "org.telegram.desktop.desktop") {
		t.Errorf("apps de Internet = %v / Communication = %v", org[idx("Internet")].Apps, org[idx("Communication")].Apps)
	}

	// Só o .directory do sistema "instalado": as demais caem no nome fixo.
	conf := dconfPastas(pastas, org, func(d string) bool { return d == "X-GNOME-Shell-System.directory" })
	for _, trecho := range []string{
		"folder-children=['games', 'development', 'office', 'communication', 'internet', 'multimedia', 'system', 'utilities']",
		"[folders/system]\nname='X-GNOME-Shell-System.directory'\ntranslate=true\n",
		"[folders/games]\nname='Games'\ntranslate=false\n",
		"[folders/communication]\nname='Communication'\ntranslate=false\n",
		"apps=@as []",
	} {
		if !strings.Contains(conf, trecho) {
			t.Errorf("dconf sem %q:\n%s", trecho, conf)
		}
	}
}

func TestParseStrvEMesclar(t *testing.T) {
	if got := gvariant.ParseStrv("['a@x', 'b@y']\n"); !slices.Equal(got, []string{"a@x", "b@y"}) {
		t.Errorf("parseStrv = %v", got)
	}
	if got := gvariant.ParseStrv("@as []"); len(got) != 0 {
		t.Errorf("parseStrv vazio = %v", got)
	}
	got := mesclar([]string{"a", "ding"}, []string{"b", "a"}, []string{"ding"})
	if !slices.Equal(got, []string{"a", "b"}) || gvariant.Strv(got) != "['a', 'b']" {
		t.Errorf("mesclar = %v / %s", got, gvariant.Strv(got))
	}
}

func TestSemControle(t *testing.T) {
	var v struct{ D string }
	if err := json.Unmarshal(semControle([]byte("{\"D\":\"linha1\nlinha2\"}")), &v); err != nil || v.D != "linha1 linha2" {
		t.Errorf("v = %+v, err = %v", v, err)
	}
}

func TestVersaoMaior(t *testing.T) {
	if !versaoMaior("46", "3.38") || !versaoMaior("50", "46") || versaoMaior("3.36", "40") || versaoMaior("46", "46") {
		t.Error("comparação de versões errada")
	}
}

// O formato com "|" e "sistema" resolve a mesma lista para cada distribuição.
func TestListaExtensoesPorDistro(t *testing.T) {
	lista := `# comentário
comum@exemplo.test
ubuntu-dock@ubuntu.com | dash-to-dock@micxgx.gmail.com
a@ubuntu.com|b@exemplo.test|c@exemplo.test
snapd-prompting@canonical.com sistema
 | 
git@exemplo.test https://git.exemplo.test/x.git abc123
-ding@rastersoft.com
`
	maquina := func(sistema ...string) arquivos {
		fs := fstest.MapFS{"lista.txt": {Data: []byte(lista)}}
		for _, uuid := range sistema {
			fs["usr/share/gnome-shell/extensions/"+uuid+"/metadata.json"] = &fstest.MapFile{Data: []byte("{}")}
		}
		return maquinaFalsa{fs}
	}

	// Ubuntu: as do sistema entram, e nenhuma equivalente é baixada.
	ativar, desativar, git, err := lerListaExtensoes(maquina("ubuntu-dock@ubuntu.com", "a@ubuntu.com", "snapd-prompting@canonical.com"), "/lista.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"comum@exemplo.test", "ubuntu-dock@ubuntu.com", "a@ubuntu.com", "snapd-prompting@canonical.com", "git@exemplo.test"}; !slices.Equal(ativar, want) {
		t.Errorf("Ubuntu: ativar = %v, esperado %v", ativar, want)
	}
	if !slices.Equal(desativar, []string{"ding@rastersoft.com"}) || git["git@exemplo.test"].Ref != "abc123" || len(git) != 1 {
		t.Errorf("Ubuntu: desativar = %v, git = %v", desativar, git)
	}

	// Fedora: sem nada do sistema, entra a última de cada linha com "|", e
	// a marcada "sistema" fica de fora.
	ativar, _, _, err = lerListaExtensoes(maquina(), "/lista.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"comum@exemplo.test", "dash-to-dock@micxgx.gmail.com", "c@exemplo.test", "git@exemplo.test"}; !slices.Equal(ativar, want) {
		t.Errorf("Fedora: ativar = %v, esperado %v", ativar, want)
	}

	// A primeira que vier com o sistema ganha, mesmo que não seja a primeira da linha.
	ativar, _, _, _ = lerListaExtensoes(maquina("b@exemplo.test"), "/lista.txt")
	if !slices.Contains(ativar, "b@exemplo.test") || slices.Contains(ativar, "c@exemplo.test") {
		t.Errorf("alternativa do sistema não escolhida: %v", ativar)
	}
}

// maquinaFalsa lê os arquivos de um fstest.MapFS (caminhos absolutos, sem a
// barra inicial no mapa).
type maquinaFalsa struct{ fs fstest.MapFS }

func (m maquinaFalsa) ReadFile(p string) ([]byte, error) {
	return m.fs.ReadFile(strings.TrimPrefix(p, "/"))
}

func (m maquinaFalsa) Stat(p string) (fs.FileInfo, error) {
	return m.fs.Stat(strings.TrimPrefix(p, "/"))
}

func (m maquinaFalsa) WalkDir(root string, fn fs.WalkDirFunc) error {
	return fs.WalkDir(m.fs, strings.TrimPrefix(root, "/"), fn)
}

func (m maquinaFalsa) LookPath(name string) (string, error) { return "", exec.ErrNotFound }

func TestConsultarExtensao(t *testing.T) {
	// Como a API real: caractere de controle cru na descrição e
	// shell_version_map com versões antigas no formato "3.36".
	resp := []byte("{\"description\":\"linha1\nlinha2\",\"shell_version_map\":{\"3.36\":{\"pk\":1},\"45\":{\"pk\":2},\"46\":{\"pk\":3},\"50\":{\"pk\":4}}}")
	get := func(string) ([]byte, error) { return resp, nil }

	info, err := ConsultarExtensao(get, "x@y", "50")
	if err != nil || !info.Compativel || info.versionTag != 4 || info.MaiorShell != "50" {
		t.Errorf("compatível: %+v, %v", info, err)
	}
	// Sem versão para o 51: incompatível, mas aponta para o pacote mais recente.
	info, err = ConsultarExtensao(get, "x@y", "51")
	if err != nil || info.Compativel || info.versionTag != 4 || info.MaiorShell != "50" {
		t.Errorf("incompatível: %+v, %v", info, err)
	}
}
