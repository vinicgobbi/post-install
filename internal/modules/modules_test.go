package modules

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

func TestIDsUnicos(t *testing.T) {
	vistos := map[string]bool{}
	for _, m := range All() {
		if vistos[m.ID] {
			t.Errorf("ID duplicado: %s", m.ID)
		}
		vistos[m.ID] = true
		// Sem Run (o caminho do Ubuntu), o módulo só existe no Silverblue.
		if m.Run == nil && (m.Silverblue == nil || m.Silverblue.Run == nil) {
			t.Errorf("%s sem função Run", m.ID)
		}
	}
}

func TestGruposContiguos(t *testing.T) {
	ordem := []string{GrupoSistema, GrupoTerminal, GrupoAplicativos, GrupoDesenvolvimento, GrupoRede, GrupoGNOME, GrupoFinalizacao}
	pos := -1
	for _, m := range All() {
		g := slices.Index(ordem, m.Grupo)
		if g < 0 {
			t.Errorf("%s: grupo desconhecido %q", m.ID, m.Grupo)
			continue
		}
		if g < pos {
			t.Errorf("%s: grupo %q fora de ordem (os módulos de cada grupo precisam ficar juntos)", m.ID, m.Grupo)
		}
		pos = g
	}
}

func TestOpcoesDNS(t *testing.T) {
	dns, dom := opcoesDNS(`client
remote vpn.example.com 1194
dhcp-option DNS 10.0.0.1
  dhcp-option DNS 10.0.0.2
dhcp-option DOMAIN corp.local
dhcp-option DOMAIN-SEARCH lab.local
# dhcp-option DNS 9.9.9.9
`)
	if !slices.Equal(dns, []string{"10.0.0.1", "10.0.0.2"}) {
		t.Errorf("dns = %v", dns)
	}
	if !slices.Equal(dom, []string{"corp.local", "lab.local"}) {
		t.Errorf("dominios = %v", dom)
	}
}

func TestMirrorsDoPais(t *testing.T) {
	page := `<tr class="head"><th colspan="2">Argentina</th></tr>
<tr><td><a href="https://ar.example/ubuntu/">x</a></td></tr>
<tr class="head"><th colspan="2">Brazil</th></tr>
<tr><td><a href="http://br1.example/ubuntu/">x</a></td></tr>
<tr><td><a href="https://br2.example/ubuntu/">x</a> <a href="rsync://br2.example/ubuntu/">r</a></td></tr>
<tr class="head"><th colspan="2">Canada</th></tr>
<tr><td><a href="https://ca.example/ubuntu/">x</a></td></tr>`
	got := mirrorsDoPais(page, "Brazil")
	if !slices.Equal(got, []string{"http://br1.example/ubuntu/", "https://br2.example/ubuntu/"}) {
		t.Errorf("got %v", got)
	}
}

func TestUsaFormatoDeb822(t *testing.T) {
	for v, want := range map[string]bool{"20.04": false, "22.04": false, "24.04": false, "24.10": true, "26.04": true, "": true} {
		if got := usaFormatoDeb822(v); got != want {
			t.Errorf("usaFormatoDeb822(%q) = %v, esperado %v", v, got, want)
		}
	}
}

// A lista real (GNOME/extensoes.txt) resolvida numa máquina falsa com as
// extensões que o Ubuntu traz, e numa sem nenhuma (o Fedora): o resultado
// não pode depender de onde o teste roda.
func TestLerListaExtensoes(t *testing.T) {
	real, err := os.ReadFile("../../GNOME/extensoes.txt")
	if err != nil {
		t.Fatal(err)
	}
	maquina := func(sistema ...string) *runner.Runner {
		fs := fstest.MapFS{"lista.txt": {Data: real}}
		for _, uuid := range sistema {
			fs["usr/share/gnome-shell/extensions/"+uuid+"/metadata.json"] = &fstest.MapFile{Data: []byte("{}")}
		}
		return &runner.Runner{Host: &hostFalso{arquivos: fs, semResposta: map[string]bool{}}}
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

func TestParseStrvEMesclar(t *testing.T) {
	if got := parseStrv("['a@x', 'b@y']\n"); !slices.Equal(got, []string{"a@x", "b@y"}) {
		t.Errorf("parseStrv = %v", got)
	}
	if got := parseStrv("@as []"); len(got) != 0 {
		t.Errorf("parseStrv vazio = %v", got)
	}
	got := mesclar([]string{"a", "ding"}, []string{"b", "a"}, []string{"ding"})
	if !slices.Equal(got, []string{"a", "b"}) || strv(got) != "['a', 'b']" {
		t.Errorf("mesclar = %v / %s", got, strv(got))
	}
}

func TestSemControle(t *testing.T) {
	var v struct{ D string }
	if err := json.Unmarshal(semControle([]byte("{\"D\":\"linha1\nlinha2\"}")), &v); err != nil || v.D != "linha1 linha2" {
		t.Errorf("v = %+v, err = %v", v, err)
	}
}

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

func TestVersaoMaior(t *testing.T) {
	if !versaoMaior("46", "3.38") || !versaoMaior("50", "46") || versaoMaior("3.36", "40") || versaoMaior("46", "46") {
		t.Error("comparação de versões errada")
	}
}

func TestStrvEscapa(t *testing.T) {
	if got := strv([]string{`a'b`, `c\d`}); got != `['a\'b', 'c\\d']` {
		t.Errorf("strv = %s", got)
	}
}

func TestLerConexoesNM(t *testing.T) {
	saida := "Wired connection 1:a-1:802-3-ethernet\nvpn\\:corp:b-2:vpn\nempresa:c-3:vpn\nempresa:d-4:vpn\n"
	got := lerConexoesNM(saida)
	want := []conexaoNM{{"Wired connection 1", "a-1", "802-3-ethernet"}, {"vpn:corp", "b-2", "vpn"}, {"empresa", "c-3", "vpn"}, {"empresa", "d-4", "vpn"}}
	if !slices.Equal(got, want) {
		t.Errorf("lerConexoesNM = %v, esperado %v", got, want)
	}
	if uuids, outro := vpnsComNome(got, "empresa"); !slices.Equal(uuids, []string{"c-3", "d-4"}) || outro != "" {
		t.Errorf("vpnsComNome = %v, %q", uuids, outro)
	}
	if _, outro := vpnsComNome(got, "Wired connection 1"); outro != "802-3-ethernet" {
		t.Errorf("vpnsComNome não acusou a conexão cabeada homônima: %q", outro)
	}
}

func TestLerDesktop(t *testing.T) {
	dir := t.TempDir()
	escrever := func(nome, conteudo string) string {
		p := filepath.Join(dir, nome)
		if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	gnome := []string{"ubuntu", "GNOME"}
	tests := []struct {
		nome, conteudo string
		visivel        bool
		cats           []string
	}{
		{"ok.desktop", "[Desktop Entry]\nType=Application\nCategories=Game;Network;\n[Desktop Action x]\nCategories=Office;\n", true, []string{"Game", "Network"}},
		{"nodisplay.desktop", "[Desktop Entry]\nType=Application\nNoDisplay=true\n", false, nil},
		{"kde.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=KDE;\n", false, nil},
		{"notgnome.desktop", "[Desktop Entry]\nType=Application\nNotShowIn=GNOME;\n", false, nil},
		{"ubuntu.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=ubuntu;\nCategories=System;\n", true, []string{"System"}},
		{"tryexec.desktop", "[Desktop Entry]\nType=Application\nTryExec=/nao/existe\n", false, nil},
		{"link.desktop", "[Desktop Entry]\nType=Link\n", false, nil},
	}
	for _, tt := range tests {
		cats, vis := lerDesktop(maquinaReal, escrever(tt.nome, tt.conteudo), gnome)
		if vis != tt.visivel || !slices.Equal(cats, tt.cats) {
			t.Errorf("%s: visível %v cats %v, esperado %v %v", tt.nome, vis, cats, tt.visivel, tt.cats)
		}
	}

	// O menu do Cinnamon mostra os apps só do GNOME e ignora o NotShowIn=GNOME.
	cinnamon := []string{"X-Cinnamon"}
	for _, tt := range []struct {
		nome, conteudo string
		visivel        bool
	}{
		{"cin-terminal.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=GNOME;Unity;\n", true},
		{"cin-notgnome.desktop", "[Desktop Entry]\nType=Application\nNotShowIn=GNOME;\n", true},
		{"cin-kde.desktop", "[Desktop Entry]\nType=Application\nOnlyShowIn=KDE;\n", false},
		{"cin-notcinnamon.desktop", "[Desktop Entry]\nType=Application\nNotShowIn=X-Cinnamon;\n", false},
	} {
		if _, vis := lerDesktop(maquinaReal, escrever(tt.nome, tt.conteudo), cinnamon); vis != tt.visivel {
			t.Errorf("Cinnamon, %s: visível %v, esperado %v", tt.nome, vis, tt.visivel)
		}
	}

	// ID de subpasta e prioridade: o primeiro diretório vence, mesmo oculto.
	alta, baixa := filepath.Join(dir, "alta"), filepath.Join(dir, "baixa")
	os.MkdirAll(filepath.Join(baixa, "kde"), 0o755)
	os.MkdirAll(alta, 0o755)
	os.WriteFile(filepath.Join(alta, "x.desktop"), []byte("[Desktop Entry]\nType=Application\nHidden=true\n"), 0o644)
	os.WriteFile(filepath.Join(baixa, "x.desktop"), []byte("[Desktop Entry]\nType=Application\n"), 0o644)
	os.WriteFile(filepath.Join(baixa, "kde", "y.desktop"), []byte("[Desktop Entry]\nType=Application\n"), 0o644)
	apps := appsInstalados(maquinaReal, []string{alta, baixa}, gnome)
	if _, ok := apps["x.desktop"]; ok {
		t.Error("x.desktop oculto no diretório de maior prioridade não deveria aparecer")
	}
	if _, ok := apps["kde-y.desktop"]; !ok {
		t.Errorf("ID de subpasta não montado: %v", apps)
	}
}

func TestOrganizarPastas(t *testing.T) {
	pastas, err := lerPastas(maquinaReal, "../../GNOME/pastas.txt")
	if err != nil {
		t.Fatal(err)
	}
	// Amostra real (Ubuntu 26.04 com os Flatpaks do post-install).
	apps := map[string][]string{
		"com.valvesoftware.Steam.desktop":          {"Network", "FileTransfer", "Game"},
		"org.gnome.Boxes.desktop":                  {"GNOME", "GTK", "System", "Development", "Emulator"},
		"com.microsoft.VSCode.desktop":             {"TextEditor", "Development", "IDE"},
		"dev.vencord.Vesktop.desktop":              {"Network"},
		"org.remmina.Remmina.desktop":              {"GTK", "GNOME", "X-GNOME-NetworkSettings", "Network"},
		"org.telegram.desktop.desktop":             {"Chat", "Network", "InstantMessaging", "Qt"},
		"firefox.desktop":                          {"GNOME", "GTK", "Network", "WebBrowser"},
		"org.gnome.Papers.desktop":                 {"GNOME", "GTK", "Office", "Viewer", "Graphics", "2DGraphics", "VectorGraphics"},
		"com.spotify.Client.desktop":               {"Audio", "Music", "Player", "AudioVideo"},
		"org.gnome.DiskUtility.desktop":            {"GNOME", "GTK", "Utility", "X-GNOME-Utilities", "Settings", "HardwareSettings"},
		"org.gnome.Calculator.desktop":             {"GNOME", "GTK", "Utility", "Calculator"},
		"com.github.tchx84.Flatseal.desktop":       {"Utility"},
		"org.libreoffice.LibreOffice.draw.desktop": {"Office", "FlowChart", "Graphics", "2DGraphics", "VectorGraphics"},
		"sem-categoria.desktop":                    nil,
	}
	org := organizarPastas(pastas, apps)
	pastaDe := func(id string) string {
		for i, o := range org {
			if slices.Contains(o.membros, id) {
				return pastas[i].Nome
			}
		}
		return ""
	}
	esperado := map[string]string{
		"com.valvesoftware.Steam.desktop":          "Games",
		"org.gnome.Boxes.desktop":                  "System", // forçado em "apps", apesar de Development
		"com.microsoft.VSCode.desktop":             "Development",
		"dev.vencord.Vesktop.desktop":              "Communication",
		"org.remmina.Remmina.desktop":              "Internet",
		"org.telegram.desktop.desktop":             "Communication",
		"firefox.desktop":                          "Internet",
		"org.gnome.Papers.desktop":                 "Office",
		"com.spotify.Client.desktop":               "Multimedia",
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
	idx := func(nome string) int { return slices.IndexFunc(pastas, func(p pasta) bool { return p.Nome == nome }) }
	if !slices.Contains(org[idx("Internet")].excluidos, "com.valvesoftware.Steam.desktop") ||
		!slices.Contains(org[idx("Development")].excluidos, "org.gnome.Boxes.desktop") {
		t.Errorf("excluded-apps incompletos: Internet %v / Desenvolvimento %v", org[idx("Internet")].excluidos, org[idx("Development")].excluidos)
	}
	// Forçados sem categoria que bata precisam ir em "apps"; os que batem, não.
	if !slices.Contains(org[idx("Communication")].apps, "dev.vencord.Vesktop.desktop") ||
		slices.Contains(org[idx("Communication")].apps, "org.telegram.desktop.desktop") {
		t.Errorf("apps de Communication = %v", org[idx("Communication")].apps)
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

func TestEscolherFavoritos(t *testing.T) {
	favs, err := lerFavoritos(maquinaReal, "../../GNOME/favoritos.txt")
	if err != nil {
		t.Fatal(err)
	}
	// GNOME Terminal no lugar do Ptyxis, sem loja nem Spotify.
	apps := map[string][]string{
		"org.gnome.Settings.desktop": nil, "org.gnome.Nautilus.desktop": nil,
		"org.gnome.Terminal.desktop": nil, "google-chrome.desktop": nil,
	}
	got := escolherFavoritos(favs, apps)
	want := []string{"org.gnome.Settings.desktop", "org.gnome.Nautilus.desktop", "org.gnome.Terminal.desktop", "google-chrome.desktop"}
	if !slices.Equal(got, want) {
		t.Errorf("escolherFavoritos = %v, esperado %v", got, want)
	}
}

func TestIdPasta(t *testing.T) {
	for nome, want := range map[string]string{"Comunicação": "comunicacao", "Sound & Video": "sound---video", "Games": "games"} {
		if got := idPasta(nome); got != want {
			t.Errorf("idPasta(%q) = %q, esperado %q", nome, got, want)
		}
	}
}

func TestYaruFlatpakSync(t *testing.T) {
	origem, base := t.TempDir(), filepath.Join(t.TempDir(), "yaru")
	os.MkdirAll(filepath.Join(origem, "Yaru", "gtk-3.0"), 0o755)
	os.WriteFile(filepath.Join(origem, "Yaru", "gtk-3.0", "gtk.css"), []byte("css"), 0o644)
	os.MkdirAll(filepath.Join(origem, "Yaru-blue-dark", "gtk-3.0"), 0o755)
	// Link para outro tema: a cópia precisa ter o arquivo de verdade.
	os.Symlink(filepath.Join(origem, "Yaru", "gtk-3.0", "gtk.css"), filepath.Join(origem, "Yaru-blue-dark", "gtk-3.0", "gtk.css"))
	os.MkdirAll(filepath.Join(origem, "Adwaita"), 0o755)

	script := filepath.Join(t.TempDir(), "yaru-flatpak-sync")
	os.WriteFile(script, []byte(yaruFlatpakSync), 0o755)
	rodar := func() {
		cmd := exec.Command(script, "--force")
		cmd.Env = append(os.Environ(), "YARU_FLATPAK_ORIGEM="+origem, "YARU_FLATPAK_BASE="+base)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("yaru-flatpak-sync: %v\n%s", err, out)
		}
	}
	rodar()
	rodar() // a segunda troca a cópia existente

	css := filepath.Join(base, "themes", "Yaru-blue-dark", "gtk-3.0", "gtk.css")
	if info, err := os.Lstat(css); err != nil || !info.Mode().IsRegular() {
		t.Errorf("%s deveria ser um arquivo comum: %v", css, err)
	}
	entradas, _ := os.ReadDir(filepath.Join(base, "themes"))
	var nomes []string
	for _, e := range entradas {
		nomes = append(nomes, e.Name())
	}
	if !slices.Equal(nomes, []string{"Yaru", "Yaru-blue-dark"}) {
		t.Errorf("temas copiados = %v", nomes)
	}
	if sobras, _ := filepath.Glob(filepath.Join(base, ".themes.*")); len(sobras) > 0 {
		t.Errorf("sobrou diretório temporário: %v", sobras)
	}
}

func TestFaixaSubID(t *testing.T) {
	conteudo := "ana:100000:65536\nbia:165536:65536\n"
	if _, falta := faixaSubID(conteudo, "ana", "1000"); falta {
		t.Error("ana já tem faixa")
	}
	if _, falta := faixaSubID("1500:100000:65536\n", "joao.ad", "1500"); falta {
		t.Error("faixa pelo UID não reconhecida")
	}
	if linha, falta := faixaSubID(conteudo, "joao.ad", "15001"); !falta || linha != "joao.ad:231072:65536\n" {
		t.Errorf("linha = %q, falta = %v", linha, falta)
	}
	if linha, _ := faixaSubID("", "joao.ad", "15001"); linha != "joao.ad:100000:65536\n" {
		t.Errorf("arquivo vazio: linha = %q", linha)
	}
}

func TestMisePelaPPA(t *testing.T) {
	for v, want := range map[string]bool{"22.04": false, "24.04": false, "24.10": false, "26.04": true, "26.10": true, "": true} {
		if got := misePelaPPA(v); got != want {
			t.Errorf("misePelaPPA(%q) = %v, esperado %v", v, got, want)
		}
	}
}

// No Ubuntu, Disponiveis é a própria All: nada muda para quem já usa.
func TestDisponiveisUbuntu(t *testing.T) {
	all, ub := modulosComuns(), Disponiveis(&sysinfo.Info{Familia: sysinfo.Ubuntu})
	if len(all) != len(ub) {
		t.Fatalf("Ubuntu tem %d módulos, All tem %d", len(ub), len(all))
	}
	for i := range all {
		if all[i].ID != ub[i].ID || all[i].Title != ub[i].Title || all[i].Desc != ub[i].Desc || !slices.Equal(all[i].Deps, ub[i].Deps) {
			t.Errorf("%s mudou no Ubuntu", all[i].ID)
		}
	}
}

// As dependências de cada módulo disponível também estão disponíveis na
// mesma distribuição, e cada variante tem Run.
func TestDisponiveisCoerentes(t *testing.T) {
	for _, sys := range []*sysinfo.Info{
		{Familia: sysinfo.Ubuntu},
		{Familia: sysinfo.Fedora},
		{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint},
		{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin},
		{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.GNOME},
		{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.KDE},
		{Familia: sysinfo.Fedora, ID: "fedora", Desktop: sysinfo.KDE},
		{Familia: sysinfo.Ubuntu, ID: "ubuntu", Desktop: sysinfo.KDE},
		{Familia: sysinfo.FedoraAtomico, ID: "fedora", Desktop: sysinfo.GNOME},
	} {
		f := string(sys.Familia) + "/" + sys.ID + "/" + string(sys.Desktop)
		mods := Disponiveis(sys)
		ids := map[string]bool{}
		for _, m := range mods {
			ids[m.ID] = true
			if m.Run == nil {
				t.Errorf("%s/%s sem Run", f, m.ID)
			}
		}
		for _, m := range mods {
			for _, d := range m.Deps {
				if !ids[d] {
					t.Errorf("%s/%s depende de %s, indisponível nessa distribuição", f, m.ID, d)
				}
			}
		}
	}
}

func TestPara(t *testing.T) {
	m := Module{ID: "x", Title: "X", Desc: "no Ubuntu", Deps: []string{"mise"}, Run: func(*Ctx) error { return nil }}
	if _, ok := para(m, sysinfo.Fedora); ok {
		t.Error("sem variante, não deveria estar disponível no Fedora")
	}
	falhou := errorf("fedora")
	m.Fedora = &Variante{Desc: "no Fedora", Deps: []string{}, Run: func(*Ctx) error { return falhou }}
	f, ok := para(m, sysinfo.Fedora)
	if !ok || f.Title != "X" || f.Desc != "no Fedora" || len(f.Deps) != 0 || f.Run(nil) != falhou || f.Fedora != nil {
		t.Errorf("variante mal aplicada: %+v", f)
	}
	if u, _ := para(m, sysinfo.Ubuntu); u.Desc != "no Ubuntu" || u.Run(nil) != nil {
		t.Error("no Ubuntu deveria valer o próprio módulo")
	}
	m.Fedora = &Variante{}
	if f, ok := para(m, sysinfo.Fedora); !ok || f.Run == nil || f.Run(nil) != nil || f.Desc != "no Ubuntu" {
		t.Error("variante vazia deveria reaproveitar o Run e a descrição do Ubuntu")
	}
}

// A variante do Mint fica por cima do módulo do Ubuntu; sem ela, o Mint usa
// o próprio módulo do Ubuntu, e Indisponivel o tira da lista.
func TestParaSistemaMint(t *testing.T) {
	mint := &sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint}
	zorin := &sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin}
	m := Module{ID: "x", Title: "X", Desc: "no Ubuntu", Run: func(*Ctx) error { return nil }}
	if u, ok := paraSistema(m, mint); !ok || u.Desc != "no Ubuntu" {
		t.Error("sem variante, o Mint deveria usar o módulo do Ubuntu")
	}
	falhou := errorf("mint")
	m.Mint = &Variante{Title: "No Mint", Run: func(*Ctx) error { return falhou }}
	if v, ok := paraSistema(m, mint); !ok || v.Title != "No Mint" || v.Desc != "no Ubuntu" || v.Run(nil) != falhou || v.Mint != nil {
		t.Errorf("variante do Mint mal aplicada: %+v", v)
	}
	if z, ok := paraSistema(m, zorin); !ok || z.Title != "X" || z.Run(nil) != nil {
		t.Error("o Zorin deveria usar o módulo do Ubuntu")
	}
	m.Zorin = &Variante{Title: "No Zorin"}
	if z, ok := paraSistema(m, zorin); !ok || z.Title != "No Zorin" || z.Zorin != nil || z.Mint != nil {
		t.Errorf("variante do Zorin mal aplicada: %+v", z)
	}
	if v, _ := paraSistema(m, mint); v.Title == "No Zorin" {
		t.Error("a variante do Zorin não vale no Mint")
	}
	m.Mint = &Variante{Indisponivel: true}
	if _, ok := paraSistema(m, mint); ok {
		t.Error("Indisponivel deveria tirar o módulo do Mint")
	}
}

// No Mint (Cinnamon) só os temas ficam de fora; os outros módulos do grupo
// do desktop têm variante do Cinnamon (as extensões do GNOME viram os
// applets do Cinnamon).
func TestModulosNoMint(t *testing.T) {
	disp := map[string]Module{}
	for _, m := range Disponiveis(&sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint}) {
		disp[m.ID] = m
	}
	fora := []string{"temas_yaru"}
	for _, m := range modulosComuns() {
		_, ok := disp[m.ID]
		if slices.Contains(fora, m.ID) {
			if ok {
				t.Errorf("%s não deveria estar disponível no Mint", m.ID)
			}
			continue
		}
		if !ok {
			t.Errorf("%s indisponível no Mint", m.ID)
		}
		if m.Grupo == GrupoGNOME && m.Mint == nil {
			t.Errorf("%s (grupo %s) sem variante do Mint: rodaria os comandos do GNOME no Cinnamon", m.ID, GrupoGNOME)
		}
	}
}

// No Zorin, só os temas ficam de fora (ele mantém a identidade visual dele).
func TestModulosNoZorin(t *testing.T) {
	disp := map[string]bool{}
	for _, m := range Disponiveis(&sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin}) {
		disp[m.ID] = true
	}
	for _, m := range modulosComuns() {
		if want := m.ID != "temas_yaru"; disp[m.ID] != want {
			t.Errorf("%s disponível no Zorin = %v, esperado %v", m.ID, disp[m.ID], want)
		}
	}
}

// Todos os módulos existem no CachyOS: um módulo novo sem a variante do Arch
// sumiria de lá sem aviso.
func TestTodosNoArch(t *testing.T) {
	disp := map[string]bool{}
	for _, m := range Disponiveis(&sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.GNOME}) {
		disp[m.ID] = true
	}
	for _, m := range modulosComuns() {
		if !disp[m.ID] {
			t.Errorf("%s não tem variante do Arch (campo Arch em %s)", m.ID, m.ID)
		}
	}
}

// No KDE (CachyOS, Fedora KDE e Kubuntu), só as extensões do GNOME e o tema ficam de
// fora (os favoritos viram o painel do Plasma); os outros módulos do grupo do
// desktop têm variante do KDE.
func TestModulosNoKDE(t *testing.T) {
	for _, sys := range []*sysinfo.Info{
		{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.KDE},
		{Familia: sysinfo.Fedora, ID: "fedora", Desktop: sysinfo.KDE},
		{Familia: sysinfo.Ubuntu, ID: "ubuntu", Desktop: sysinfo.KDE},
	} {
		disp := map[string]bool{}
		for _, m := range Disponiveis(sys) {
			disp[m.ID] = true
		}
		fora := []string{"extensoes_gnome", "temas_yaru"}
		for _, m := range modulosComuns() {
			if want := !slices.Contains(fora, m.ID); disp[m.ID] != want {
				t.Errorf("%s: %s disponível no KDE = %v, esperado %v", sys.Familia, m.ID, disp[m.ID], want)
			}
		}
	}
	for _, m := range All() {
		if m.Grupo == GrupoGNOME && m.KDE == nil {
			t.Errorf("%s (grupo %s) sem variante do KDE: rodaria os comandos do GNOME no Plasma", m.ID, GrupoGNOME)
		}
	}
}

// A variante do KDE fica por cima da do Arch, só no CachyOS com KDE.
func TestParaSistemaKDE(t *testing.T) {
	m := Module{ID: "x", Title: "X", Run: func(*Ctx) error { return nil },
		Arch: &Variante{Title: "No Arch"}, KDE: &Variante{Title: "No KDE"}}
	gnome := &sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.GNOME}
	kde := &sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, Desktop: sysinfo.KDE}
	if g, ok := paraSistema(m, gnome); !ok || g.Title != "No Arch" {
		t.Errorf("no GNOME deveria valer a variante do Arch: %+v", g)
	}
	if k, ok := paraSistema(m, kde); !ok || k.Title != "No KDE" || k.Arch != nil || k.KDE != nil {
		t.Errorf("no KDE deveria valer a variante do KDE: %+v", k)
	}
	m.KDE = nil
	if k, _ := paraSistema(m, kde); k.Title != "No Arch" {
		t.Error("sem variante do KDE, deveria valer a do Arch")
	}
	m.Arch = nil
	if _, ok := paraSistema(m, gnome); ok {
		t.Error("sem variante do Arch, o módulo não deveria estar disponível")
	}
}

func TestTrocarMirrorUbuntu(t *testing.T) {
	const m = "http://mirror.exemplo.br/ubuntu/"
	casos := map[string]string{
		// Ubuntu 22.04 (uma linha) e o deb822 do 24.04 em diante. O
		// security.ubuntu.com fica.
		"deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n":                                                     "deb " + m + " jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n",
		"Types: deb\nURIs: http://archive.ubuntu.com/ubuntu/\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n": "Types: deb\nURIs: " + m + "\nSuites: noble noble-updates\n\nTypes: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n",
		// O security que uma versão anterior trocou pelo mirror volta.
		"deb [arch=amd64] http://outro.exemplo/ubuntu/ jammy-security main\n":                                                     "deb [arch=amd64] http://security.ubuntu.com/ubuntu/ jammy-security main\n",
		"URIs: " + m + "\nSuites: noble noble-updates\n\nURIs: mirror://mirrors.ubuntu.com/mirrors.txt\nSuites: noble-security\n": "URIs: " + m + "\nSuites: noble noble-updates\n\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: noble-security\n",
		// Uma entrada que junta a -security com outras fica como está.
		"URIs: http://outro.exemplo/ubuntu/\nSuites: noble noble-security\n": "URIs: http://outro.exemplo/ubuntu/\nSuites: noble noble-security\n",
		// A -security de terceiros e a do ubuntu-ports não mudam.
		"deb http://ports.ubuntu.com/ubuntu-ports noble-security main\n": "deb http://ports.ubuntu.com/ubuntu-ports noble-security main\n",
		"URIs: http://archive.ubuntu.com/ubuntu/\nSuites: noble\n":       "URIs: " + m + "\nSuites: noble\n",
		"URIs: mirror://mirrors.ubuntu.com/mirrors.txt":                  "URIs: " + m,
		// Linux Mint: sem a barra final, e o repositório do Mint fica.
		"deb http://packages.linuxmint.com zara main upstream import backport\ndeb http://archive.ubuntu.com/ubuntu noble main\n": "deb http://packages.linuxmint.com zara main upstream import backport\ndeb " + m + " noble main\n",
		// Outros endereços não mudam.
		"deb http://archive.ubuntu.com/ubuntu-ports noble main\n": "deb http://archive.ubuntu.com/ubuntu-ports noble main\n",
	}
	for in, want := range casos {
		if got := trocarMirrorUbuntu(in, m); got != want {
			t.Errorf("trocarMirrorUbuntu(%q) = %q, esperado %q", in, got, want)
		}
	}
	// Sem mirror (nenhum respondeu), só o security volta.
	in := "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb " + m + " jammy-security main\n"
	want := "deb http://archive.ubuntu.com/ubuntu/ jammy main\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main\n"
	if got := trocarMirrorUbuntu(in, ""); got != want {
		t.Errorf("trocarMirrorUbuntu sem mirror = %q, esperado %q", got, want)
	}
}

// O HTTPS ganha mesmo sendo mais lento; sem nenhum, vale o HTTP mais rápido.
func TestEscolherMirror(t *testing.T) {
	ms := time.Millisecond
	casos := []struct {
		tempos map[string]time.Duration
		want   string
	}{
		{map[string]time.Duration{"http://a/ubuntu/": 10 * ms, "https://b/ubuntu/": 90 * ms, "https://c/ubuntu/": 50 * ms}, "https://c/ubuntu/"},
		{map[string]time.Duration{"http://a/ubuntu/": 30 * ms, "http://b/ubuntu/": 20 * ms}, "http://b/ubuntu/"},
		{map[string]time.Duration{"https://b/ubuntu/": 20 * ms, "https://a/ubuntu/": 20 * ms}, "https://a/ubuntu/"},
		{map[string]time.Duration{}, ""},
	}
	for _, tt := range casos {
		for range 20 { // a ordem do map muda a cada vez
			if got := escolherMirror(tt.tempos); got != tt.want {
				t.Fatalf("escolherMirror(%v) = %q, esperado %q", tt.tempos, got, tt.want)
			}
		}
	}
}

// Todos os módulos existem nas duas distribuições: um módulo novo sem a
// variante do Fedora sumiria de lá sem aviso.
func TestTodosNoFedora(t *testing.T) {
	disp := map[string]bool{}
	for _, m := range Disponiveis(&sysinfo.Info{Familia: sysinfo.Fedora}) {
		disp[m.ID] = true
	}
	for _, m := range modulosComuns() {
		if !disp[m.ID] {
			t.Errorf("%s não tem variante do Fedora (campo Fedora em %s)", m.ID, m.ID)
		}
	}
}

// modulosComuns são os módulos de All que não existem só no Silverblue (sem
// Run, o caminho do Ubuntu).
func modulosComuns() []Module {
	var out []Module
	for _, m := range All() {
		if m.Run != nil {
			out = append(out, m)
		}
	}
	return out
}

func TestBarraCinnamon(t *testing.T) {
	home := t.TempDir()
	spices := filepath.Join(home, ".config/cinnamon/spices", appletBarraCinnamon)
	os.MkdirAll(filepath.Join(spices, "sub"), 0o755)
	for _, n := range []string{"5.json", "2.json", "leia.txt", "sub/9.json"} {
		os.WriteFile(filepath.Join(spices, n), []byte("{}"), 0o644)
	}
	got := configsBarraCinnamon(maquinaReal, home)
	want := []string{filepath.Join(spices, "2.json"), filepath.Join(spices, "5.json")}
	if !slices.Equal(got, want) {
		t.Errorf("configs: %v, esperado %v", got, want)
	}
	if got := configsBarraCinnamon(maquinaReal, t.TempDir()); len(got) != 0 {
		t.Errorf("sem barra configurada: %v", got)
	}

	local := filepath.Join(home, ".local/share/applications")
	flatpak := filepath.Join(home, "flatpak/exports/share/applications")
	os.MkdirAll(local, 0o755)
	os.MkdirAll(flatpak, 0o755)
	os.WriteFile(filepath.Join(flatpak, "app.desktop"), nil, 0o644)
	os.WriteFile(filepath.Join(flatpak, "sobrescrito.desktop"), nil, 0o644)
	os.WriteFile(filepath.Join(local, "sobrescrito.desktop"), nil, 0o644)
	dirs := []string{local, flatpak}
	for id, esperado := range map[string]string{
		"app.desktop":         "app.desktop:flatpak",
		"sobrescrito.desktop": "sobrescrito.desktop",
		"nemo.desktop":        "nemo.desktop",
	} {
		if got := idCinnamon(maquinaReal, dirs, id); got != esperado {
			t.Errorf("idCinnamon(%s) = %s, esperado %s", id, got, esperado)
		}
	}
}

func TestIncluirApplets(t *testing.T) {
	painel := []string{
		"panel1:left:0:menu@cinnamon.org:0",
		"panel1:right:0:systray@cinnamon.org:3",
		"panel1:right:2:keyboard@cinnamon.org:7",
		"panel1:right:1:notifications@cinnamon.org:5",
		"panel2:right:0:keyboard@cinnamon.org:9",
	}
	got := incluirApplets(painel, []string{"betterlock", "kde@x"}, "keyboard@cinnamon.org")
	want := []string{
		"panel1:left:0:menu@cinnamon.org:0",
		"panel1:right:0:systray@cinnamon.org:3",
		"panel1:right:4:keyboard@cinnamon.org:7",
		"panel1:right:1:notifications@cinnamon.org:5",
		"panel2:right:0:keyboard@cinnamon.org:9",
		"panel1:right:2:betterlock:10",
		"panel1:right:3:kde@x:11",
	}
	if !slices.Equal(got, want) {
		t.Errorf("com âncora:\n got %v\nwant %v", got, want)
	}

	// Já presentes (em qualquer painel): nada muda.
	if got2 := incluirApplets(got, []string{"betterlock", "kde@x"}, "keyboard@cinnamon.org"); !slices.Equal(got2, got) {
		t.Errorf("idempotência: %v", got2)
	}

	// Sem a âncora: no começo da zona direita do panel1.
	got = incluirApplets([]string{"panel1:right:0:sound@cinnamon.org:2", "panel1:left:0:menu@cinnamon.org:0"}, []string{"betterlock"}, "keyboard@cinnamon.org")
	want = []string{"panel1:right:1:sound@cinnamon.org:2", "panel1:left:0:menu@cinnamon.org:0", "panel1:right:0:betterlock:3"}
	if !slices.Equal(got, want) {
		t.Errorf("sem âncora:\n got %v\nwant %v", got, want)
	}

	// Lista vazia e entradas estranhas não quebram.
	if got := incluirApplets([]string{"lixo"}, []string{"betterlock"}, "keyboard@cinnamon.org"); !slices.Equal(got, []string{"lixo", "panel1:right:0:betterlock:1"}) {
		t.Errorf("entrada estranha: %v", got)
	}
}

func TestScriptAppletsCinnamon(t *testing.T) {
	s := scriptAppletsCinnamon([]string{"betterlock", "kdecapplet@joejoetv"})
	for _, trecho := range []string{
		"sparse-checkout set --no-cone '/betterlock/files/' '/kdecapplet@joejoetv/files/'",
		"fetch --quiet --depth 1 --filter=blob:none origin '" + spicesAppletsCommit + "'",
		"cp -r \"$tmp\"/'kdecapplet@joejoetv/files/kdecapplet@joejoetv' \"$dest\"/",
	} {
		if !strings.Contains(s, trecho) {
			t.Errorf("script sem %q:\n%s", trecho, s)
		}
	}
}
