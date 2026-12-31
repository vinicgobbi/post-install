package plataforma

// Testes golden do --dry-run: cada cenário descreve uma máquina (o que está
// instalado, os arquivos e o que a rede responde) e o teste roda todos os
// módulos em dry-run contra ela pela Sessão, como o programa (limpeza de
// sobras e engine, com os passos, falhas e módulos pulados), comparando o
// que cada um faria com testdata/golden/<cenário>.txt. Qualquer mudança no
// que um módulo faz aparece como diferença nesses arquivos.
//
// Para regenerar depois de uma mudança intencional (e revisar o diff):
//
//	go test ./internal/plataforma -run TestGolden -update

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/core"
	"github.com/vinicgobbi/post-install/internal/desktop/gnome"
	"github.com/vinicgobbi/post-install/internal/engine"
	"github.com/vinicgobbi/post-install/internal/pins"
	"github.com/vinicgobbi/post-install/internal/runlog"
	"github.com/vinicgobbi/post-install/internal/runner"
	"github.com/vinicgobbi/post-install/internal/sessao"
	"github.com/vinicgobbi/post-install/internal/sysinfo"
)

var atualizarGolden = flag.Bool("update", false, "regrava os arquivos de testdata/golden")

// ---- Máquina falsa ----

type hostFalso struct {
	arquivos fstest.MapFS
	binarios map[string]bool
	// comandos: chave (veja chaveComando) -> stdout. Ausente = o comando
	// falha (código de saída 1).
	comandos map[string]string
	// http: URL -> corpo (HTTP 200). Ausente = HTTP 404.
	http map[string]string

	mu          sync.Mutex
	semResposta map[string]bool
	// gravado recebe o conteúdo de cada arquivo gravado no dry-run (veja
	// runner.Gravador).
	gravado func(path, content string)
}

func (h *hostFalso) Gravado(path, content string) {
	if h.gravado != nil {
		h.gravado(path, content)
	}
}

// chaveComando identifica uma consulta. Os scripts rodados como o usuário
// (su -s /bin/bash - usuario -c) viram "[usuario] <script>", sem o trecho fixo que o
// runner põe em volta (o da sessão D-Bus, que termina no primeiro "fi", e o
// subshell).
func chaveComando(name string, args []string) string {
	if name == "su" && len(args) == 6 && args[0] == "-s" && args[2] == "-" && args[4] == "-c" {
		script := args[5]
		if _, depois, ok := strings.Cut(script, "fi\n"); ok {
			script = depois
		}
		if s, ok := strings.CutPrefix(script, "(\n"); ok {
			script, _ = strings.CutSuffix(s, "\n)")
		}
		return "[" + args[3] + "] " + strings.TrimSpace(script)
	}
	return strings.Join(append([]string{name}, args...), " ")
}

func (h *hostFalso) anotar(s string) {
	h.mu.Lock()
	h.semResposta[s] = true
	h.mu.Unlock()
}

func (h *hostFalso) Consultar(name string, args []string) ([]byte, []byte, error) {
	k := chaveComando(name, args)
	if out, ok := h.comandos[k]; ok {
		return []byte(out), nil, nil
	}
	h.anotar("comando: " + k)
	return nil, nil, errors.New("exit status 1")
}

func (h *hostFalso) LookPath(name string) (string, error) {
	if h.binarios[name] {
		return "/usr/bin/" + name, nil
	}
	return "", fmt.Errorf("exec: %q: executable file not found in $PATH", name)
}

func (h *hostFalso) FS() fs.FS { return h.arquivos }

func (h *hostFalso) Transport() http.RoundTripper { return h }

func (h *hostFalso) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	corpo, ok := h.http[u]
	status := http.StatusOK
	if !ok {
		h.anotar("GET " + u)
		status, corpo = http.StatusNotFound, "não encontrado"
	}
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(corpo)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

// travasLivres nunca acham o gerenciador de pacotes ocupado: o teste não lê
// as travas da máquina real.
type travasLivres struct{}

func (travasLivres) Ocupada(string, []string) (string, bool, error) { return "", false, nil }

// ---- Cenários ----

type cenario struct {
	nome      string
	sys       sysinfo.Info
	host      *hostFalso
	forcar    []string
	wallpaper string
}

const (
	dirPacote = "/opt/post-install"
	homeAna   = "/home/ana"
	sha       = "0000000000000000000000000000000000000000000000000000000000000000"
)

var ubuntus = map[string]sysinfo.Info{
	"22.04": {Familia: sysinfo.Ubuntu, ID: "ubuntu", PrettyName: "Ubuntu 22.04.5 LTS", VersionID: "22.04", UbuntuVersion: "22.04", Codename: "jammy", MSRepoVersion: "22.04", MSRepoCodename: "jammy", Arch: "amd64", Desktop: sysinfo.GNOME},
	"24.04": {Familia: sysinfo.Ubuntu, ID: "ubuntu", PrettyName: "Ubuntu 24.04.3 LTS", VersionID: "24.04", UbuntuVersion: "24.04", Codename: "noble", MSRepoVersion: "24.04", MSRepoCodename: "noble", Arch: "amd64", Desktop: sysinfo.GNOME},
	"26.04": {Familia: sysinfo.Ubuntu, ID: "ubuntu", PrettyName: "Ubuntu 26.04.1 LTS", VersionID: "26.04", UbuntuVersion: "26.04", Codename: "resolute", MSRepoVersion: "26.04", MSRepoCodename: "resolute", Arch: "amd64", Desktop: sysinfo.GNOME},
}

var gnomeShell = map[string]string{"22.04": "42", "24.04": "46", "26.04": "50"}

// fixturesConfig são os arquivos de testdata/config copiados para Config/
// (os mesmos caminhos).
var fixturesConfig = []string{core.ArqExtensoes, core.ArqExtensoesDconf, core.ArqAtalhosGNOME, core.ArqAtalhosCinnamon, core.ArqFavoritos, core.ArqPastas, core.ArqPainelKDE, core.ArqPainelKDEViews, core.ArqOpenLogi, core.ArqXCompose}

func arq(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s), Mode: 0o644} }

// ubuntuLimpo é um Ubuntu Desktop recém-instalado: GNOME, snaps do Firefox
// e do Thunderbird, sem zsh, flatpak, PHP etc., e com rede.
func ubuntuLimpo(t *testing.T, versao string) cenario {
	sys := ubuntus[versao]
	shell := gnomeShell[versao]
	h := &hostFalso{
		arquivos: fstest.MapFS{
			"etc/subuid":   arq("ana:100000:65536\n"),
			"etc/subgid":   arq("ana:100000:65536\n"),
			"proc/cpuinfo": arq("flags\t\t: fpu vme vmx sse sse2\n"),
			"usr/share/gnome-shell/extensions/ubuntu-dock@ubuntu.com/metadata.json": arq("{}"),
			"usr/share/applications/org.gnome.Nautilus.desktop":                     arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;Utility;Core;FileManager;\n"),
			"usr/share/applications/org.gnome.Settings.desktop":                     arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;Settings;\n"),
			"usr/share/applications/oculto.desktop":                                 arq("[Desktop Entry]\nType=Application\nNoDisplay=true\n"),
			"var/lib/snapd/desktop/applications/firefox_firefox.desktop":            arq("[Desktop Entry]\nType=Application\nCategories=Network;WebBrowser;\n"),
			"usr/share/desktop-directories/Game.directory":                          arq("[Desktop Entry]\nName=Games\n"),
		},
		binarios: map[string]bool{"gnome-shell": true, "gnome-extensions": true, "snap": true, "add-apt-repository": true, "gpg": true},
		comandos: map[string]string{
			"getent -s files passwd ana":              "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n",
			"getent passwd ana":                       "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n",
			"getent group kvm":                        "kvm:x:993:\n",
			"getent group docker":                     "docker:x:984:\n", // criado pelos pacotes do Docker, que o dry-run não instala
			"id -u ana":                               "1000\n",
			"snap list firefox":                       "firefox 140.0 6000 latest/stable mozilla** -\n",
			"snap list thunderbird":                   "thunderbird 140.0 800 latest/stable canonical** -\n",
			"nmcli -g NAME,UUID,TYPE connection show": "Wired connection 1:0d3f1c9e-0000-4000-8000-000000000001:802-3-ethernet\n",
			"gnome-shell --version":                   "GNOME Shell " + shell + ".1\n",
			"[ana] gsettings get org.gnome.shell enabled-extensions":  "['ubuntu-dock@ubuntu.com', 'ding@rastersoft.com']\n",
			"[ana] gsettings get org.gnome.shell disabled-extensions": "@as []\n",
		},
		http: map[string]string{
			"http://mirrors.ubuntu.com/mirrors.txt":            "http://br.archive.ubuntu.com/ubuntu/\n",
			"https://ifconfig.co/country":                      "Brazil\n",
			"https://launchpad.net/ubuntu/+archivemirrors":     "<tr class=\"head\"><th colspan=\"2\">Brazil</th></tr>\n<tr><td><a href=\"https://mirror.exemplo.br/ubuntu/\">x</a></td></tr>\n<tr class=\"head\"><th colspan=\"2\">Canada</th></tr>\n",
			"https://launchpad.net/ubuntu/+archivemirrors-rss": "<link>http://mirror.exemplo.ca/ubuntu/</link>\n",
			// O Release da -updates de cada mirror: o br.archive em dia e o
			// mirror.exemplo.br (o único com HTTPS) dois meses atrás,
			// descartado. Só um em dia, para o escolhido não depender do
			// tempo medido.
			"http://br.archive.ubuntu.com/ubuntu/dists/" + sys.Codename + "-updates/Release": "Origin: Ubuntu\nDate: Sun, 20 Dec 2026 15:43:36 UTC\n",
			"https://mirror.exemplo.br/ubuntu/dists/" + sys.Codename + "-updates/Release":    "Origin: Ubuntu\nDate: Tue, 20 Oct 2026 15:43:36 UTC\n",

			"https://gitea.com/api/v1/repos/gitea/cli/releases/latest":                                   `{"tag_name":"v2.1.0"}`,
			"https://gitea.com/gitea/cli/releases/download/v2.1.0/gitea-cli-2.1.0-linux-amd64.xz.sha256": sha + "  gitea-cli-2.1.0-linux-amd64.xz\n",
			"https://api.github.com/repos/git-ecosystem/git-credential-manager/releases/latest": `{"assets":[
				{"name":"gcm-linux_amd64.2.6.1.tar.gz","browser_download_url":"https://github.com/git-ecosystem/git-credential-manager/releases/download/v2.6.1/gcm-linux_amd64.2.6.1.tar.gz","digest":"sha256:` + sha + `"},
				{"name":"gcm-linux-x64-2.6.1.deb","browser_download_url":"https://github.com/git-ecosystem/git-credential-manager/releases/download/v2.6.1/gcm-linux-x64-2.6.1.deb","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/storytold/craft-launcher/releases/latest": `{"assets":[
				{"name":"artcraft-launcher-0.20.7-linux-aarch64.AppImage","browser_download_url":"https://github.com/storytold/craft-launcher/releases/download/v0.20.7/artcraft-launcher-0.20.7-linux-aarch64.AppImage","digest":"sha256:` + sha + `"},
				{"name":"artcraft-launcher-0.20.7-linux-x86_64.AppImage","browser_download_url":"https://github.com/storytold/craft-launcher/releases/download/v0.20.7/artcraft-launcher-0.20.7-linux-x86_64.AppImage","digest":"sha256:` + sha + `"},
				{"name":"artcraft-launcher-0.20.7-linux-x86_64.AppImage.asc","browser_download_url":"https://github.com/storytold/craft-launcher/releases/download/v0.20.7/artcraft-launcher-0.20.7-linux-x86_64.AppImage.asc","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/AprilNEA/OpenLogi/releases/latest": `{"assets":[
				{"name":"openlogi-v0.9.0-linux-amd64.deb","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.deb","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.deb.minisig","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.deb.minisig","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.flatpak","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.flatpak","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.pkg.tar.zst","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.pkg.tar.zst","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.rpm","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.rpm","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-arm64.deb","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-arm64.deb","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/vinicgobbi/gf75/releases/latest": `{"assets":[
				{"name":"gf75-0.8.1-1.x86_64.rpm","browser_download_url":"https://github.com/vinicgobbi/gf75/releases/download/v0.8.1/gf75-0.8.1-1.x86_64.rpm","digest":"sha256:` + sha + `"},
				{"name":"gf75_0.8.1_amd64.deb","browser_download_url":"https://github.com/vinicgobbi/gf75/releases/download/v0.8.1/gf75_0.8.1_amd64.deb","digest":"sha256:` + sha + `"},
				{"name":"SHA256SUMS","browser_download_url":"https://github.com/vinicgobbi/gf75/releases/download/v0.8.1/SHA256SUMS","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/vinicgobbi/deploy-tools/releases/latest": `{"assets":[
				{"name":"deploy-dev-linux-amd64","browser_download_url":"https://github.com/vinicgobbi/deploy-tools/releases/download/v1.0.0/deploy-dev-linux-amd64","digest":"sha256:` + sha + `"},
				{"name":"deploy-dev-linux-amd64.sha256","browser_download_url":"https://github.com/vinicgobbi/deploy-tools/releases/download/v1.0.0/deploy-dev-linux-amd64.sha256","digest":""}]}`,
			"https://extensions.gnome.org/extension-info/?uuid=compativel%40exemplo.test":   `{"shell_version_map":{"` + shell + `":{"pk":101},"40":{"pk":11}}}`,
			"https://extensions.gnome.org/extension-info/?uuid=incompativel%40exemplo.test": `{"shell_version_map":{"40":{"pk":22},"41":{"pk":23}}}`,
		},
		semResposta: map[string]bool{},
	}
	if versao == "22.04" {
		h.arquivos["etc/apt/sources.list"] = arq("deb http://archive.ubuntu.com/ubuntu/ jammy main restricted\ndeb http://security.ubuntu.com/ubuntu/ jammy-security main restricted\n")
		h.arquivos["usr/share/applications/org.gnome.Terminal.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;System;TerminalEmulator;\n")
	} else {
		h.arquivos["etc/apt/sources.list"] = arq("# Ubuntu sources have moved to /etc/apt/sources.list.d/ubuntu.sources\n")
		h.arquivos["etc/apt/sources.list.d/ubuntu.sources"] = arq("Types: deb\nURIs: http://archive.ubuntu.com/ubuntu/\nSuites: " + sys.Codename + " " + sys.Codename + "-updates\nComponents: main restricted\n")
		h.comandos["apt-cache show libfuse2t64"] = "Package: libfuse2t64\n"
		terminal := "org.gnome.Terminal.desktop"
		if versao == "26.04" {
			terminal = "org.gnome.Ptyxis.desktop"
		}
		h.arquivos["usr/share/applications/"+terminal] = arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;System;TerminalEmulator;\n")
	}
	for _, nome := range fixturesConfig {
		b, err := os.ReadFile(filepath.Join("testdata/config", nome))
		if err != nil {
			t.Fatal(err)
		}
		h.arquivos[strings.TrimPrefix(dirPacote, "/")+"/Config/"+nome] = arq(string(b))
	}
	return cenario{nome: "ubuntu-" + versao + "-limpo", sys: sys, host: h, wallpaper: dirPacote + "/Wallpapers/paisagem.jpg"}
}

// ubuntuConfigurado é um Ubuntu 26.04 onde o post-install já rodou e com os
// casos menos comuns: conta de domínio sem faixa de subuid, sem rede para os
// mirrors e o tea, perfil OpenVPN legível por todos, CPU sem VT-x, extensão
// incompatível forçada.
func ubuntuConfigurado(t *testing.T) cenario {
	c := ubuntuLimpo(t, "26.04")
	c.nome = "ubuntu-26.04-configurado"
	c.forcar = []string{"incompativel@exemplo.test"}
	c.wallpaper = ""
	h := c.host
	for _, b := range []string{"batcat", "zsh", "flatpak", "make", "curl", "php"} {
		h.binarios[b] = true
	}
	delete(h.binarios, "add-apt-repository")
	for _, k := range []string{"getent -s files passwd ana", "snap list firefox", "snap list thunderbird"} {
		delete(h.comandos, k)
	}
	h.comandos["getent group libvirt"] = "libvirt:x:130:ana\n"
	h.comandos["dpkg -s network-manager-openvpn"] = "Status: install ok installed\n"
	h.comandos["flatpak info "+gnome.Gradia] = "Gradia\n"
	h.comandos[`php -r echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;`] = "8.4"
	h.comandos["nmcli -g NAME,UUID,TYPE connection show"] = "Wired connection 1:0d3f1c9e-0000-4000-8000-000000000001:802-3-ethernet\nempresa:0d3f1c9e-0000-4000-8000-000000000002:vpn\nescritorio:0d3f1c9e-0000-4000-8000-000000000003:802-11-wireless\n"
	h.comandos["[ana] gsettings get org.gnome.shell enabled-extensions"] = "['ubuntu-dock@ubuntu.com', 'compativel@exemplo.test']\n"
	h.comandos["[ana] gsettings get org.gnome.shell disabled-extensions"] = "['ding@rastersoft.com']\n"
	for _, u := range []string{"http://mirrors.ubuntu.com/mirrors.txt", "https://ifconfig.co/country",
		"https://launchpad.net/ubuntu/+archivemirrors", "https://launchpad.net/ubuntu/+archivemirrors-rss",
		"https://gitea.com/api/v1/repos/gitea/cli/releases/latest"} {
		delete(h.http, u)
	}
	// Na reexecução, só o mirror atual (o archive.ubuntu.com) responde: ele fica.
	delete(h.http, "http://br.archive.ubuntu.com/ubuntu/dists/resolute-updates/Release")
	delete(h.http, "https://mirror.exemplo.br/ubuntu/dists/resolute-updates/Release")
	h.http["http://archive.ubuntu.com/ubuntu/dists/resolute-updates/Release"] = "Origin: Ubuntu\nDate: Sun, 20 Dec 2026 15:43:36 UTC\n"
	h.arquivos["etc/subuid"] = arq("outro:100000:65536\n")
	delete(h.arquivos, "etc/subgid")
	h.arquivos["proc/cpuinfo"] = arq("flags\t\t: fpu vme sse sse2\n")
	// O Solaar de uma versão anterior do post-install (PPA e Flatpak, com a
	// regra UDEV), que o módulo openlogi remove.
	h.comandos["dpkg -s solaar"] = "Status: install ok installed\n"
	h.comandos["flatpak info io.github.pwr_solaar.solaar"] = "Solaar\n"
	h.arquivos["etc/apt/sources.list.d/solaar-unifying-ubuntu-stable-resolute.sources"] = arq("Types: deb\n")
	h.arquivos["etc/udev/rules.d/42-logitech-unify-permissions.rules"] = arq("# regra do Solaar\n")
	h.arquivos["usr/share/applications/firefox.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=Network;WebBrowser;\n")
	delete(h.arquivos, "var/lib/snapd/desktop/applications/firefox_firefox.desktop")
	ovpn := strings.TrimPrefix(dirPacote, "/") + "/OVPN/"
	h.arquivos[ovpn+"empresa.ovpn"] = arq("client\nremote vpn.exemplo.test 1194\ndhcp-option DNS 10.0.0.1\ndhcp-option DOMAIN corp.exemplo.test\n")
	h.arquivos[ovpn+"escritorio.ovpn"] = &fstest.MapFile{Data: []byte("client\n"), Mode: 0o600}
	comConfigClaude(h)
	comConfigZsh(h)
	return c
}

// comConfigZsh põe em Config/comum/zsh do pacote um alias e o tema, que o
// módulo shell copia para o custom do Oh My Zsh, e responde a leitura do
// ~/.zshrc (ainda o template do Oh My Zsh) e a última release das Nerd
// Fonts.
func comConfigZsh(h *hostFalso) {
	zsh := strings.TrimPrefix(dirPacote, "/") + "/Config/" + core.DirZsh + "/"
	h.arquivos[zsh+"aliases.zsh"] = arq("alias cls=\"clear\"\n")
	h.arquivos[zsh+"themes/detail.zsh-theme"] = arq("PROMPT='%n> '\n")
	h.comandos[`[ana] printf '%s\n' '<<<post-install:zshrc>>>'; cat "$HOME/.zshrc"; printf '%s' '<<<post-install:fim>>>'`] =
		"<<<post-install:zshrc>>>\nexport ZSH=\"$HOME/.oh-my-zsh\"\nZSH_THEME=\"robbyrussell\"\nplugins=(git)\nsource $ZSH/oh-my-zsh.sh\n<<<post-install:fim>>>"
	h.http["https://api.github.com/repos/ryanoasis/nerd-fonts/releases/latest"] =
		`{"assets":[{"name":"FiraCode.tar.xz","browser_download_url":"https://github.com/ryanoasis/nerd-fonts/releases/download/v9.9.9/FiraCode.tar.xz","digest":"sha256:` + sha + `"}]}`
}

// comConfigClaude põe na pasta Claude/ do pacote um CLAUDE.md e um agente
// (o README.md da pasta não é copiado).
func comConfigClaude(h *hostFalso) {
	claude := strings.TrimPrefix(dirPacote, "/") + "/Claude/"
	h.arquivos[claude+"README.md"] = arq("# Configuração do Claude Code\n")
	h.arquivos[claude+"CLAUDE.md"] = arq("# Instruções gerais\n")
	h.arquivos[claude+"agents/revisor.md"] = arq("---\nname: revisor\n---\n")
}

// fedoraLimpo é um Fedora Workstation recém-instalado: GNOME, Flatpak,
// git, Firefox e Thunderbird em RPM, sem zsh, e com rede. Só rodam os
// módulos da lista do Fedora.
func fedoraLimpo(t *testing.T, versao string) cenario {
	sys := sysinfo.Info{Familia: sysinfo.Fedora, ID: "fedora", PrettyName: "Fedora Linux " + versao + " (Workstation Edition)",
		VersionID: versao, MSRepoVersion: "10", Arch: "amd64", Desktop: sysinfo.GNOME}
	h := &hostFalso{
		arquivos: fstest.MapFS{
			"etc/subuid":   arq("ana:524288:65536\n"),
			"etc/subgid":   arq("ana:524288:65536\n"),
			"proc/cpuinfo": arq("flags\t\t: fpu vme vmx sse sse2\n"),
			"usr/share/applications/org.gnome.Nautilus.desktop": arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;Utility;Core;FileManager;\n"),
			"usr/share/applications/org.gnome.Ptyxis.desktop":   arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;System;TerminalEmulator;\n"),
			"usr/share/applications/firefox.desktop":            arq("[Desktop Entry]\nType=Application\nCategories=Network;WebBrowser;\n"),
		},
		binarios: map[string]bool{"gnome-shell": true, "gnome-extensions": true, "flatpak": true, "git": true, "curl": true},
		comandos: map[string]string{
			"getent -s files passwd ana": "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n",
			"getent passwd ana":          "ana:x:1000:1000:Ana:/home/ana:/bin/bash\n",
			"id -u ana":                  "1000\n",
			"gnome-shell --version":      "GNOME Shell 50.1\n",
			"[ana] gsettings get org.gnome.shell enabled-extensions":  "@as []\n",
			"[ana] gsettings get org.gnome.shell disabled-extensions": "@as []\n",
			"rpm -q NetworkManager-openvpn-gnome":                     "NetworkManager-openvpn-gnome-1.12.5-1.fc44.x86_64\n",
			"getent group kvm":                                        "kvm:x:36:qemu\n",
			"getent group docker":                                     "docker:x:984:\n",
			"nmcli -g NAME,UUID,TYPE connection show":                 "Wired connection 1:0d3f1c9e-0000-4000-8000-000000000001:802-3-ethernet\n",
			"rpm -qa libreoffice*":                                    "libreoffice-core-26.8.1.1-1.fc44.x86_64\nlibreoffice-writer-26.8.1.1-1.fc44.x86_64\n",
		},
		http: map[string]string{
			"https://gitea.com/api/v1/repos/gitea/cli/releases/latest":                                   `{"tag_name":"v2.1.0"}`,
			"https://extensions.gnome.org/extension-info/?uuid=compativel%40exemplo.test":                `{"shell_version_map":{"50":{"pk":101},"40":{"pk":11}}}`,
			"https://extensions.gnome.org/extension-info/?uuid=incompativel%40exemplo.test":              `{"shell_version_map":{"40":{"pk":22},"41":{"pk":23}}}`,
			"https://extensions.gnome.org/extension-info/?uuid=dash-to-dock%40micxgx.gmail.com":          `{"shell_version_map":{"50":{"pk":301},"49":{"pk":300}}}`,
			"https://gitea.com/gitea/cli/releases/download/v2.1.0/gitea-cli-2.1.0-linux-amd64.xz.sha256": sha + "  gitea-cli-2.1.0-linux-amd64.xz\n",
			"https://api.github.com/repos/git-ecosystem/git-credential-manager/releases/latest": `{"assets":[
				{"name":"gcm-linux-x64-3.0.2-symbols.tar.gz","browser_download_url":"https://github.com/git-ecosystem/git-credential-manager/releases/download/v3.0.2/gcm-linux-x64-3.0.2-symbols.tar.gz","digest":"sha256:` + sha + `"},
				{"name":"gcm-linux-x64-3.0.2.deb","browser_download_url":"https://github.com/git-ecosystem/git-credential-manager/releases/download/v3.0.2/gcm-linux-x64-3.0.2.deb","digest":"sha256:` + sha + `"},
				{"name":"gcm-linux-x64-3.0.2.tar.gz","browser_download_url":"https://github.com/git-ecosystem/git-credential-manager/releases/download/v3.0.2/gcm-linux-x64-3.0.2.tar.gz","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/storytold/craft-launcher/releases/latest": `{"assets":[
				{"name":"artcraft-launcher-0.20.7-linux-aarch64.AppImage","browser_download_url":"https://github.com/storytold/craft-launcher/releases/download/v0.20.7/artcraft-launcher-0.20.7-linux-aarch64.AppImage","digest":"sha256:` + sha + `"},
				{"name":"artcraft-launcher-0.20.7-linux-x86_64.AppImage","browser_download_url":"https://github.com/storytold/craft-launcher/releases/download/v0.20.7/artcraft-launcher-0.20.7-linux-x86_64.AppImage","digest":"sha256:` + sha + `"},
				{"name":"artcraft-launcher-0.20.7-linux-x86_64.AppImage.asc","browser_download_url":"https://github.com/storytold/craft-launcher/releases/download/v0.20.7/artcraft-launcher-0.20.7-linux-x86_64.AppImage.asc","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/AprilNEA/OpenLogi/releases/latest": `{"assets":[
				{"name":"openlogi-v0.9.0-linux-amd64.deb","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.deb","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.deb.minisig","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.deb.minisig","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.flatpak","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.flatpak","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.pkg.tar.zst","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.pkg.tar.zst","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-amd64.rpm","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-amd64.rpm","digest":"sha256:` + sha + `"},
				{"name":"openlogi-v0.9.0-linux-arm64.deb","browser_download_url":"https://github.com/AprilNEA/OpenLogi/releases/download/v0.9.0/openlogi-v0.9.0-linux-arm64.deb","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/vinicgobbi/gf75/releases/latest": `{"assets":[
				{"name":"gf75-0.8.1-1.x86_64.rpm","browser_download_url":"https://github.com/vinicgobbi/gf75/releases/download/v0.8.1/gf75-0.8.1-1.x86_64.rpm","digest":"sha256:` + sha + `"},
				{"name":"gf75_0.8.1_amd64.deb","browser_download_url":"https://github.com/vinicgobbi/gf75/releases/download/v0.8.1/gf75_0.8.1_amd64.deb","digest":"sha256:` + sha + `"},
				{"name":"SHA256SUMS","browser_download_url":"https://github.com/vinicgobbi/gf75/releases/download/v0.8.1/SHA256SUMS","digest":"sha256:` + sha + `"}]}`,
			"https://api.github.com/repos/vinicgobbi/deploy-tools/releases/latest": `{"assets":[
				{"name":"deploy-dev-linux-amd64","browser_download_url":"https://github.com/vinicgobbi/deploy-tools/releases/download/v1.0.0/deploy-dev-linux-amd64","digest":"sha256:` + sha + `"},
				{"name":"deploy-dev-linux-amd64.sha256","browser_download_url":"https://github.com/vinicgobbi/deploy-tools/releases/download/v1.0.0/deploy-dev-linux-amd64.sha256","digest":""}]}`,
		},
		semResposta: map[string]bool{},
	}
	for _, nome := range fixturesConfig {
		b, err := os.ReadFile(filepath.Join("testdata/config", nome))
		if err != nil {
			t.Fatal(err)
		}
		h.arquivos[strings.TrimPrefix(dirPacote, "/")+"/Config/"+nome] = arq(string(b))
	}
	return cenario{nome: "fedora-" + versao + "-limpo", sys: sys, host: h, wallpaper: dirPacote + "/Wallpapers/paisagem.jpg"}
}

// mintLimpo é um Linux Mint 22.2 (Cinnamon, base Ubuntu 24.04)
// recém-instalado: sem GNOME Shell nem snap, com o Flatpak, o Nemo e os
// repositórios do Mint e da base Ubuntu num arquivo só, de uma linha.
func mintLimpo(t *testing.T) cenario {
	c := mintBase(t, "24.04", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, PrettyName: "Linux Mint 22.2", VersionID: "22.2",
		Codename: "noble", UbuntuVersion: "24.04", MSRepoVersion: "24.04", MSRepoCodename: "noble", Arch: "amd64", Desktop: sysinfo.Cinnamon})
	c.nome = "mint-22-limpo"
	h := c.host
	h.arquivos["etc/apt/sources.list.d/official-package-repositories.list"] = arq(
		"deb http://packages.linuxmint.com zara main upstream import backport\n\n" +
			"deb http://archive.ubuntu.com/ubuntu noble main restricted universe multiverse\n" +
			"deb http://archive.ubuntu.com/ubuntu noble-updates main restricted universe multiverse\n" +
			"deb http://security.ubuntu.com/ubuntu/ noble-security main restricted universe multiverse\n")
	// O Terminal do Mint vem marcado só para o GNOME, mas o menu do Cinnamon o mostra.
	h.arquivos["usr/share/applications/org.gnome.Terminal.desktop"] = arq("[Desktop Entry]\nType=Application\nTryExec=gnome-terminal\nOnlyShowIn=GNOME;Unity;\nCategories=GNOME;GTK;System;TerminalEmulator;\n")
	h.binarios["gnome-terminal"] = true
	return c
}

// mint27Limpo é um Linux Mint 27 (Cinnamon 6.8, base Ubuntu 26.04)
// recém-instalado: o terminal padrão é o Velocitty (sem o gnome-terminal) e
// os repositórios oficiais estão no formato deb822 do mintsources.
func mint27Limpo(t *testing.T) cenario {
	c := mintBase(t, "26.04", sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDMint, PrettyName: "Linux Mint 27", VersionID: "27",
		Codename: "resolute", UbuntuVersion: "26.04", MSRepoVersion: "26.04", MSRepoCodename: "resolute", Arch: "amd64", Desktop: sysinfo.Cinnamon})
	c.nome = "mint-27-limpo"
	h := c.host
	delete(h.arquivos, "usr/share/applications/org.gnome.Ptyxis.desktop")
	h.arquivos["etc/apt/sources.list.d/official-package-repositories.sources"] = arq(
		"Types: deb\nURIs: http://packages.linuxmint.com\nSuites: adrien\nComponents: main upstream import backport\n\n" +
			"Types: deb\nURIs: http://archive.ubuntu.com/ubuntu/\nSuites: resolute resolute-updates resolute-backports\nComponents: main restricted universe multiverse\n\n" +
			"Types: deb\nURIs: http://security.ubuntu.com/ubuntu/\nSuites: resolute-security\nComponents: main restricted universe multiverse\n")
	// Com o ufw ativo, as portas do KDE Connect são liberadas.
	h.binarios["ufw"] = true
	h.comandos["ufw status"] = "Status: active\n"
	h.arquivos["usr/share/applications/org.x.velocitty.desktop"] = arq("[Desktop Entry]\nType=Application\nName=Velocitty\nCategories=GTK;System;TerminalEmulator;\n")
	return c
}

// mintBase transforma o Ubuntu da versão dada num Linux Mint recém-instalado
// com Cinnamon: sem GNOME Shell nem snap, com o Flatpak e o Nemo, apps de
// programação, um app Flatpak e a barra de tarefas já criada. As fontes do
// APT ficam a cargo de cada versão.
func mintBase(t *testing.T, versao string, sys sysinfo.Info) cenario {
	c := ubuntuLimpo(t, versao)
	c.sys = sys
	h := c.host
	h.binarios = map[string]bool{"cinnamon": true, "flatpak": true, "add-apt-repository": true, "gpg": true}
	for _, k := range []string{"snap list firefox", "snap list thunderbird", "gnome-shell --version",
		"[ana] gsettings get org.gnome.shell enabled-extensions", "[ana] gsettings get org.gnome.shell disabled-extensions"} {
		delete(h.comandos, k)
	}
	for _, f := range []string{"usr/share/gnome-shell/extensions/ubuntu-dock@ubuntu.com/metadata.json",
		"var/lib/snapd/desktop/applications/firefox_firefox.desktop", "usr/share/applications/org.gnome.Nautilus.desktop",
		"usr/share/applications/org.gnome.Settings.desktop", "etc/apt/sources.list.d/ubuntu.sources"} {
		delete(h.arquivos, f)
	}
	h.arquivos["etc/apt/sources.list"] = arq("")
	h.arquivos["usr/share/applications/nemo.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;Utility;Core;\n")
	h.arquivos["usr/share/applications/cinnamon-settings.desktop"] = arq("[Desktop Entry]\nType=Application\nOnlyShowIn=X-Cinnamon;\nCategories=Settings;\n")
	h.arquivos["usr/share/applications/firefox.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=Network;WebBrowser;\n")
	h.arquivos["usr/share/applications/so-no-kde.desktop"] = arq("[Desktop Entry]\nType=Application\nOnlyShowIn=KDE;\n")
	h.arquivos["home/ana/.local/share/flatpak/exports/share/applications/io.github.nolight132.sonora.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=AudioVideo;Audio;Player;\n")
	// Apps de programação, que vão para os favoritos do menu em ordem alfabética.
	h.arquivos["usr/share/applications/code.desktop"] = arq("[Desktop Entry]\nName=Visual Studio Code\nType=Application\nCategories=TextEditor;Development;IDE;\n")
	h.arquivos["var/lib/flatpak/exports/share/applications/io.dbeaver.DBeaverCommunity.desktop"] = arq("[Desktop Entry]\nType=Application\nName=DBeaver CE\nCategories=Development;Database;\n")
	// O painel padrão do Mint, com o applet de teclado à direita.
	h.comandos["[ana] gsettings get org.cinnamon enabled-applets"] = "['panel1:left:0:menu@cinnamon.org:0', 'panel1:left:1:separator@cinnamon.org:1', 'panel1:left:2:grouped-window-list@cinnamon.org:2', " +
		"'panel1:right:0:systray@cinnamon.org:3', 'panel1:right:1:xapp-status@cinnamon.org:4', 'panel1:right:2:notifications@cinnamon.org:5', " +
		"'panel1:right:3:keyboard@cinnamon.org:6', 'panel1:right:4:network@cinnamon.org:7', 'panel1:right:5:sound@cinnamon.org:8', 'panel1:right:6:calendar@cinnamon.org:9']\n"
	// A barra de tarefas do painel, que o Cinnamon cria no primeiro login.
	h.arquivos["home/ana/.config/cinnamon/spices/grouped-window-list@cinnamon.org/2.json"] = arq(`{"pinned-apps": {"type": "generic", "default": ["nemo.desktop"], "value": ["nemo.desktop"]}}`)
	// O tea de uma versão anterior do post-install, que o gt substitui.
	h.comandos["test -e "+terminal.TeaAntigo] = ""
	return c
}

// zorinLimpo é um Zorin OS 18 Core (GNOME, base Ubuntu 24.04) recém-instalado:
// a barra de tarefas e o AppIndicator do Zorin no lugar da dock do Ubuntu.
func zorinLimpo(t *testing.T) cenario {
	c := ubuntuLimpo(t, "24.04")
	c.nome = "zorin-18-limpo"
	c.sys = sysinfo.Info{Familia: sysinfo.Ubuntu, ID: sysinfo.IDZorin, PrettyName: "Zorin OS 18", VersionID: "18",
		Codename: "noble", UbuntuVersion: "24.04", MSRepoVersion: "24.04", MSRepoCodename: "noble", Arch: "amd64", Desktop: sysinfo.GNOME}
	h := c.host
	delete(h.arquivos, "usr/share/gnome-shell/extensions/ubuntu-dock@ubuntu.com/metadata.json")
	h.arquivos["usr/share/gnome-shell/extensions/zorin-taskbar@zorinos.com/metadata.json"] = arq("{}")
	h.arquivos["usr/share/applications/zorin-so.desktop"] = arq("[Desktop Entry]\nType=Application\nOnlyShowIn=zorin;\nCategories=Settings;\n")
	h.comandos["[ana] gsettings get org.gnome.shell enabled-extensions"] = "['zorin-taskbar@zorinos.com', 'zorin-menu@zorinos.com']\n"
	return c
}

// cachyosLimpo é um CachyOS recém-instalado com o desktop dado: paru e
// cachyos-rate-mirrors já instalados, sem Flatpak nem LibreOffice, com um
// pacote órfão. No GNOME, o button-layout vem só com o fechar; no KDE, só
// rodam os módulos do KDE no lugar dos do GNOME.
func cachyosLimpo(t *testing.T, desktop sysinfo.Desktop) cenario {
	c := fedoraLimpo(t, "44")
	nome := map[sysinfo.Desktop]string{sysinfo.KDE: "kde", sysinfo.GNOME: "gnome"}[desktop]
	c.nome = "cachyos-" + nome + "-limpo"
	c.sys = sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDCachyOS, PrettyName: "CachyOS", Arch: "amd64", Desktop: desktop}
	h := c.host
	h.binarios = map[string]bool{"git": true, "curl": true, "paru": true, "cachyos-rate-mirrors": true}
	for _, k := range []string{"rpm -q NetworkManager-openvpn-gnome", "rpm -qa libreoffice*"} {
		delete(h.comandos, k)
	}
	h.comandos["pacman -Qq"] = "base\nlinux-cachyos\nfirefox\n"
	h.comandos["pacman -Qdtq"] = "orfao-um\norfao-dois\n"
	// O tea, instalado pelo pacman antes de sair dos repositórios.
	h.comandos["pacman -Q tea"] = "tea 0.11.1-1\n"
	h.comandos["getent group kvm"] = "kvm:x:992:\n"
	delete(h.arquivos, "usr/share/applications/org.gnome.Ptyxis.desktop")
	if desktop == sysinfo.KDE {
		h.binarios["plasmashell"] = true
		delete(h.arquivos, "usr/share/applications/org.gnome.Nautilus.desktop")
		h.arquivos["usr/share/applications/org.kde.dolphin.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=Qt;KDE;System;FileManager;\n")
		comSDDM(h, "etc/sddm.conf.d/kde_settings.conf")
		return c
	}
	h.binarios["gnome-shell"] = true
	h.binarios["gnome-extensions"] = true
	h.arquivos["usr/share/applications/org.gnome.Console.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=GNOME;GTK;System;TerminalEmulator;\n")
	h.comandos["[ana] gsettings get org.gnome.desktop.wm.preferences button-layout"] = "'appmenu:close'\n"
	return c
}

// archLimpo é um Arch Linux com GNOME recém-instalado: sem o reflector, o
// paru, o Flatpak nem o Chaotic-AUR no pacman.conf.
func archLimpo(t *testing.T) cenario {
	c := cachyosLimpo(t, sysinfo.GNOME)
	c.nome = "arch-gnome-limpo"
	c.sys = sysinfo.Info{Familia: sysinfo.Arch, ID: sysinfo.IDArch, PrettyName: "Arch Linux", Arch: "amd64", Desktop: sysinfo.GNOME}
	h := c.host
	delete(h.binarios, "paru")
	delete(h.binarios, "cachyos-rate-mirrors")
	delete(h.comandos, "pacman -Q tea")
	h.comandos["pacman -Qq"] = "base\nlinux\n"
	h.arquivos["etc/pacman.conf"] = arq(pacmanConfArch)
	return c
}

// pacmanConfArch é um /etc/pacman.conf reduzido, com uma opção do usuário.
const pacmanConfArch = "[options]\nHoldPkg = pacman glibc\nParallelDownloads = 5\nSigLevel = Required DatabaseOptional\n\n" +
	"[core]\nInclude = /etc/pacman.d/mirrorlist\n\n[extra]\nInclude = /etc/pacman.d/mirrorlist\n"

// fedoraKDELimpo é um Fedora KDE Plasma recém-instalado: o Plasma no lugar
// do GNOME, o Dolphin e o plugin OpenVPN ainda não instalado.
func fedoraKDELimpo(t *testing.T) cenario {
	c := fedoraLimpo(t, "44")
	c.nome = "fedora-44-kde-limpo"
	c.sys.PrettyName = "Fedora Linux 44 (KDE Plasma Desktop Edition)"
	c.sys.Desktop = sysinfo.KDE
	h := c.host
	delete(h.binarios, "gnome-shell")
	delete(h.binarios, "gnome-extensions")
	h.binarios["plasmashell"] = true
	delete(h.comandos, "rpm -q NetworkManager-openvpn-gnome")
	delete(h.arquivos, "usr/share/applications/org.gnome.Nautilus.desktop")
	delete(h.arquivos, "usr/share/applications/org.gnome.Ptyxis.desktop")
	h.arquivos["usr/share/applications/org.kde.dolphin.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=Qt;KDE;System;FileManager;\n")
	// O Fedora 44 KDE troca o SDDM pelo Plasma Login Manager.
	h.binarios["plasmalogin"] = true
	h.comandos["getent passwd plasmalogin"] = "plasmalogin:x:961:961:PLASMALOGIN Greeter Account:/var/lib/plasmalogin:/usr/sbin/nologin\n"
	return c
}

// silverblueLimpo é um Fedora Silverblue recém-instalado: o Fedora
// Workstation em imagem (rpm-ostree), com o Firefox, o git, o curl, o Podman
// e o plugin OpenVPN na imagem, sem zsh, distrobox nem make, e os grupos do
// sistema só em /usr/lib/group.
func silverblueLimpo(t *testing.T) cenario {
	c := fedoraLimpo(t, "45")
	c.nome = "silverblue-45-limpo"
	c.sys.Familia = sysinfo.FedoraAtomico
	c.sys.PrettyName = "Fedora Linux 45.20261120.0 (Silverblue)"
	c.sys.Desktop = sysinfo.GNOME
	h := c.host
	h.binarios["rpm-ostree"] = true
	h.binarios["podman"] = true
	// Como depois do módulo camadas (o dry-run não instala nada), para o
	// golden mostrar também a parte da box no módulo shell.
	h.binarios["zsh"] = true
	delete(h.comandos, "rpm -qa libreoffice*")
	for _, p := range []string{"firefox", "git", "curl", "podman", "NetworkManager-openvpn-gnome", "python3-gobject", "wl-clipboard"} {
		h.comandos["rpm -q "+p] = p + "-1.0-1.fc45.x86_64\n"
	}
	h.comandos["getent group libvirt"] = "libvirt:x:968:\n"
	h.arquivos["etc/group"] = arq("root:x:0:\nwheel:x:10:ana\nana:x:1000:\n")
	h.arquivos["usr/lib/group"] = arq("root:x:0:\nkvm:x:36:qemu\nlibvirt:x:968:\n")
	comConfigClaude(h)
	comConfigZsh(h)
	return c
}

// kubuntuLimpo é um Kubuntu recém-instalado: o os-release do Ubuntu, o
// Plasma no lugar do GNOME, o Dolphin e o Konsole, sem o Flatpak.
func kubuntuLimpo(t *testing.T) cenario {
	c := ubuntuLimpo(t, "26.04")
	c.nome = "kubuntu-26.04-limpo"
	c.sys.Desktop = sysinfo.KDE
	h := c.host
	delete(h.binarios, "gnome-shell")
	delete(h.binarios, "gnome-extensions")
	h.binarios["plasmashell"] = true
	for nome := range h.arquivos {
		if strings.HasPrefix(nome, "usr/share/applications/org.gnome.") {
			delete(h.arquivos, nome)
		}
	}
	h.arquivos["usr/share/applications/org.kde.dolphin.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=Qt;KDE;System;FileManager;\n")
	h.arquivos["usr/share/applications/org.kde.konsole.desktop"] = arq("[Desktop Entry]\nType=Application\nCategories=Qt;KDE;System;TerminalEmulator;\n")
	comSDDM(h, "etc/sddm.conf")
	return c
}

// comSDDM põe o SDDM na máquina, com o tema Breeze escolhido em conf.
func comSDDM(h *hostFalso, conf string) {
	h.binarios["sddm"] = true
	h.arquivos[conf] = arq("[Theme]\nCurrent=breeze\n")
	h.arquivos["usr/share/sddm/themes/breeze/theme.conf"] = arq("[General]\nbackground=/usr/share/wallpapers/Next/contents/images/5120x2880.png\n")
}

func cenarios(t *testing.T) []cenario {
	return []cenario{
		ubuntuLimpo(t, "22.04"),
		ubuntuLimpo(t, "24.04"),
		ubuntuLimpo(t, "26.04"),
		ubuntuConfigurado(t),
		kubuntuLimpo(t),
		fedoraLimpo(t, "44"),
		fedoraKDELimpo(t),
		silverblueLimpo(t),
		mintLimpo(t),
		mint27Limpo(t),
		zorinLimpo(t),
		cachyosLimpo(t, sysinfo.KDE),
		cachyosLimpo(t, sysinfo.GNOME),
		archLimpo(t),
	}
}

// ---- Execução ----

// normalizar troca valores que mudam sem alterar o comportamento dos módulos
// (commits e versões fixados, atualizados pelo workflow pins.yml) por nomes
// fixos, para esses PRs não exigirem regravar os golden.
func normalizar(s string) string {
	var aur []string
	for pkg, pin := range pins.AUR {
		// O commit inteiro (no git checkout) antes do curto (na mensagem).
		aur = append(aur, pin.Commit, "<commit AUR "+pkg+">", pin.Commit[:7], "<commit AUR "+pkg+">")
	}
	s = strings.NewReplacer(aur...).Replace(s)
	return strings.NewReplacer(
		runner.Marca, "<data-hora>",
		pins.OhMyZsh.Commit, "<ohMyZshCommit>",
		pins.PluginsZsh[0].Commit, "<zshAutosuggestionsCommit>",
		pins.PluginsZsh[1].Commit, "<zshSyntaxHighlightingCommit>",
		pins.VSCodeNautilus.Commit, "<vscodeNautilusCommit>",
		pins.CopiarCaminho.Commit, "<copypathCommit>",
		pins.SpicesApplets.Commit, "<spicesAppletsCommit>",
	).Replace(s)
}

// conteudoGolden formata o conteúdo de um arquivo gravado, uma linha "  | "
// por linha.
func conteudoGolden(content string) string {
	var b strings.Builder
	linhas := strings.Split(content, "\n")
	semQuebra := linhas[len(linhas)-1] != ""
	if !semQuebra {
		linhas = linhas[:len(linhas)-1]
	}
	for _, l := range linhas {
		b.WriteString(strings.TrimRight("  | "+l, " ") + "\n")
	}
	if semQuebra {
		b.WriteString("  (sem quebra de linha no fim)\n")
	}
	return b.String()
}

// responderFixo é o respondedor falso: com a seleção como está, responde
// cada pergunta da sessão com a resposta do tipo dela (a zero, se não
// houver) até não sobrar nenhuma.
func responderFixo(t *testing.T, s *sessao.Sessao, respostas map[sessao.TipoPergunta]sessao.Resposta) {
	t.Helper()
	s.SelecaoConfirmada()
	for range 20 {
		p, ok := s.Proxima()
		if !ok {
			if s.Impedida() {
				t.Fatalf("a execução ficou impedida: %v", s.Avisos())
			}
			return
		}
		if err := s.Responder(respostas[p.Tipo]); err != nil {
			t.Fatalf("Responder(%v): %v", p.Tipo, err)
		}
	}
	t.Fatal("a sessão não parou de perguntar")
}

func rodarCenario(t *testing.T, c cenario) string {
	var (
		out strings.Builder
		mu  sync.Mutex
	)
	log, err := runlog.New("", "")
	if err != nil {
		t.Fatal(err)
	}
	log.SetSink(func(e runlog.Entry) {
		mu.Lock()
		fmt.Fprintf(&out, "[%s] %s\n", e.Level, e.Text)
		mu.Unlock()
	})
	// O conteúdo de cada arquivo vem logo abaixo da linha "escrever": uma
	// mudança no que é gravado aparece no diff, não só no tamanho.
	c.host.gravado = func(_, content string) {
		mu.Lock()
		defer mu.Unlock()
		out.WriteString(conteudoGolden(content))
	}
	sys := c.sys
	distro, err := Para(&sys)
	if err != nil {
		t.Fatal(err)
	}
	// O usuário ana executou o sudo e existe na máquina: é o que a sessão
	// consulta para sugeri-lo e conferir a resposta.
	c.host.comandos["logname"] = "ana\n"
	c.host.comandos["id -u -- ana"] = "1000\n"
	// A identidade atual do Git, que a sessão lê para sugerir na pergunta.
	c.host.comandos["git config --file /home/ana/.gitconfig --get user.name"] = "Ana\n"
	c.host.comandos["git config --file /home/ana/.gitconfig --get user.email"] = "ana@antigo.test\n"
	configDir := dirPacote + "/Config"
	pr := sessao.Preparo{Interativo: true}
	if c.wallpaper == "" {
		// Sem papel de parede no cenário: o --wallpaper none, que mantém o
		// módulo marcado sem alterar o fundo.
		pr.PapelDeParedeDado = true
	} else {
		pr.PapeisDeParede = []string{c.wallpaper}
	}
	s := sessao.Nova(sessao.Config{
		Sys:                &sys,
		Distro:             distro,
		Log:                log,
		DryRun:             true,
		WorkDir:            "/tmp/post-install-teste",
		OVPNDir:            dirPacote + "/OVPN",
		ClaudeDir:          dirPacote + "/Claude",
		ConfigDir:          configDir,
		Host:               c.host,
		Travas:             travasLivres{},
		Modulos:            distro.ModulosPara(&sys),
		Getenv:             func(string) string { return "" },
		VerificarExtensoes: VerificarExtensoes(&sys, core.CaminhoConfig(configDir, false, core.ArqExtensoes)),
		Preparo:            pr,
	})
	s.MarcarTodos()
	responderFixo(t, s, map[sessao.TipoPergunta]sessao.Resposta{
		sessao.PerguntaUsuario:       {Usuario: "ana"},
		sessao.PerguntaIdentidadeGit: {IdentidadeGit: core.IdentidadeGit{Nome: "Ana D'Ávila", Email: "ana@exemplo.test"}},
		sessao.PerguntaPapelDeParede: {PapelDeParede: c.wallpaper},
		sessao.PerguntaExtensoes:     {Extensoes: c.forcar},
		sessao.PerguntaConfirmacao:   {Sim: true},
	})
	mods := s.Selecionados()
	esc := s.Escolhas()

	fmt.Fprintf(&out, "# Cenário %s: %s, usuário ana, dry-run\n", c.nome, sys.PrettyName)
	s.Executar(context.Background(), esc, mods, func(ev any) {
		mu.Lock()
		defer mu.Unlock()
		switch ev := ev.(type) {
		case engine.ModuleStartEvent:
			m := mods[ev.Index]
			fmt.Fprintf(&out, "\n== %s (%s)\n", m.ID, m.Title)
		case engine.ModuleDoneEvent:
			if ev.Result.Status == engine.Failed {
				fmt.Fprintf(&out, "=> ERRO: %v\n", ev.Result.Err)
			}
		}
	})

	pend := make([]string, 0, len(c.host.semResposta))
	for k := range c.host.semResposta {
		pend = append(pend, k)
	}
	slices.Sort(pend)
	out.WriteString("\n== Consultas que o cenário não responde (falham na máquina falsa)\n")
	for _, p := range pend {
		out.WriteString(p + "\n")
	}
	return normalizar(out.String())
}

func TestGolden(t *testing.T) {
	for _, c := range cenarios(t) {
		t.Run(c.nome, func(t *testing.T) {
			got := rodarCenario(t, c)
			arquivo := filepath.Join("testdata", "golden", c.nome+".txt")
			if *atualizarGolden {
				if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(arquivo, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(arquivo)
			if err != nil {
				t.Fatalf("%v (rode com -update para criar)", err)
			}
			if got != string(want) {
				t.Errorf("o dry-run do cenário %s mudou em relação a %s.\n"+
					"Se a mudança for intencional, rode: go test ./internal/plataforma -run TestGolden -update\n%s",
					c.nome, arquivo, diffLinhas(string(want), got))
			}
		})
	}
}

// diffLinhas mostra as primeiras linhas que diferem (sem dependências
// externas: basta para localizar a mudança).
func diffLinhas(want, got string) string {
	a, b := strings.Split(want, "\n"), strings.Split(got, "\n")
	var out strings.Builder
	n := 0
	for i := 0; i < max(len(a), len(b)) && n < 20; i++ {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			fmt.Fprintf(&out, "linha %d:\n  - %s\n  + %s\n", i+1, x, y)
			n++
		}
	}
	return out.String()
}
