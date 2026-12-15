package modules

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/flatpak"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
)

// instalarTailscalePacote configura o repositório oficial do Tailscale
// (pkgs.tailscale.com, assinado) e instala o pacote — o mesmo que o
// install.sh deles faz, mas sem executar um script baixado como root.
func instalarTailscalePacote(c *Ctx) error {
	const (
		base    = "https://pkgs.tailscale.com/stable/ubuntu"
		keyring = "/usr/share/keyrings/tailscale-archive-keyring.gpg"
	)
	codename := c.Sys.Codename
	return step(
		func() error {
			err := repo.InstalarChaveAPT(c, base+"/"+codename+".noarmor.gpg", keyring, fprTailscale)
			if err != nil {
				return errorf("repositório do Tailscale indisponível para o Ubuntu %s: %w", codename, err)
			}
			return nil
		},
		func() error {
			return c.WriteFile("/etc/apt/sources.list.d/tailscale.list",
				"deb [signed-by="+keyring+"] "+base+" "+codename+" main\n", 0o644)
		},
		func() error { return c.Run("apt", "update") },
		func() error { return install(c, "tailscale") },
	)
}

var tailscale = Module{
	ID:    "tailscale",
	Grupo: GrupoRede,
	Title: "Tailscale + Trayscale",
	Desc:  "Tailscale (VPN mesh, pelo repositório oficial) e o cliente gráfico Trayscale via Flatpak",
	Run: func(c *Ctx) error {
		return instalarTailscale(c, instalarTailscalePacote, flatpak.Flathub)
	},
	Arch: &Variante{
		Desc: "Tailscale (VPN mesh, pelo pacote dos repositórios oficiais) e o cliente gráfico Trayscale via Flatpak",
		Run: func(c *Ctx) error {
			return instalarTailscale(c, func(c *Ctx) error { return install(c, "tailscale") }, flatpak.Flathub)
		},
	},
	Fedora: &Variante{
		Run: func(c *Ctx) error {
			return instalarTailscale(c, instalarTailscaleRPM, flatpak.FlathubCompleto)
		},
	},
	// O daemon fica no host: o pacote entra pelas camadas, com o mesmo
	// repositório RPM (o rpm-ostree lê o /etc/yum.repos.d).
	Silverblue: &Variante{
		Camadas:         []string{"tailscale"},
		PrepararCamadas: configurarRepoTailscaleRPM,
		Run: func(c *Ctx) error {
			return instalarTailscale(c, func(c *Ctx) error { return install(c, "tailscale") }, flatpak.FlathubCompleto)
		},
	},
}

// instalarTailscaleRPM segue https://pkgs.tailscale.com/stable/#fedora.
func instalarTailscaleRPM(c *Ctx) error {
	return step(
		func() error { return configurarRepoTailscaleRPM(c) },
		func() error { return install(c, "tailscale") },
	)
}

// configurarRepoTailscaleRPM grava o repositório RPM oficial, com a mesma
// chave do Ubuntu (conferida antes) e os metadados assinados.
func configurarRepoTailscaleRPM(c *Ctx) error {
	chave, err := repo.InstalarChaveRPM(c, "https://pkgs.tailscale.com/stable/fedora/repo.gpg", "tailscale.gpg", fprTailscale)
	if err != nil {
		return errorf("repositório do Tailscale indisponível: %w", err)
	}
	return repo.RepoRPM(c, "tailscale", "Tailscale stable", "https://pkgs.tailscale.com/stable/fedora/$basearch", chave, "repo_gpgcheck=1")
}

func instalarTailscale(c *Ctx, pacote, flathub func(*Ctx) error) error {
	c.Log.Infof("Instalando o Tailscale e o Trayscale...")
	err := step(
		func() error { return pacote(c) },
		func() error { return c.Run("systemctl", "enable", "--now", "tailscaled") },
		func() error { return flathub(c) },
		func() error { return flatpak.Instalar(c, "dev.deedles.Trayscale") },
		func() error { return c.Run("tailscale", "set", "--operator="+c.User) },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("Tailscale instalado e '%s' definido como operator.", c.User)
	return nil
}

var firewall = Module{
	ID:    "firewall",
	Grupo: GrupoRede,
	Title: "Firewall (ufw)",
	Desc:  "Instala o ufw e uma interface gráfica: o gufw (no Kubuntu, o plasma-firewall, das Configurações do Plasma); não ativa o firewall nem cria regras",
	Run: func(c *Ctx) error {
		// O plasma-firewall do Kubuntu usa o ufw. No CachyOS com KDE, segue
		// o gufw.
		gui := "gufw"
		if ehKDE(c) && !ehArch(c) {
			gui = "plasma-firewall"
		}
		c.Log.Infof("Instalando o ufw e o %s...", gui)
		if err := install(c, "ufw", gui); err != nil {
			return err
		}
		c.Log.Successf("ufw e %s instalados.", gui)
		return nil
	},
	Arch: &Variante{},
	// O Fedora usa o firewalld, que já vem ativo (o ufw conflitaria com ele);
	// o equivalente ao gufw é o firewall-config no GNOME e o plasma-firewall
	// (o módulo de firewall das Configurações do Plasma) no KDE. A zona
	// padrão fica como está, como no Ubuntu o módulo não cria regras.
	Fedora: &Variante{
		Title: "Firewall (firewalld)",
		Desc:  "Instala a interface gráfica do firewalld que já vem ativo no Fedora: o firewall-config no GNOME e o plasma-firewall no KDE (não muda a zona nem cria regras)",
		Run: func(c *Ctx) error {
			gui := "firewall-config"
			if ehKDE(c) {
				gui = "plasma-firewall"
			}
			c.Log.Infof("Instalando o %s...", gui)
			if err := install(c, gui); err != nil {
				return err
			}
			c.Log.Successf("%s instalado; o firewalld segue com a configuração padrão do Fedora.", gui)
			return nil
		},
	},
	Silverblue: &Variante{Camadas: []string{"firewall-config"}},
}

var ovpn = Module{
	ID:    "ovpn",
	Grupo: GrupoRede,
	Title: "Importar perfis OpenVPN",
	Desc:  "Instala o plugin OpenVPN do NetworkManager e importa os .ovpn de ./OVPN (aplicando DNS/domínio quando presentes no arquivo)",
	Run: func(c *Ctx) error {
		c.Log.Infof("Importando perfis OpenVPN para o NetworkManager...")
		if err := instalarPluginOpenVPN(c); err != nil {
			return err
		}

		arquivos, _ := c.Glob(filepath.Join(c.OVPNDir, "*.ovpn"))
		if len(arquivos) == 0 {
			c.Log.Warnf("Nenhum arquivo .ovpn encontrado em %s — pulando importação.", c.OVPNDir)
			return nil
		}

		return importarOVPN(c, arquivos)
	},
	Arch:       &Variante{},
	Fedora:     &Variante{},
	Silverblue: &Variante{Camadas: []string{"NetworkManager-openvpn-gnome"}},
}

// importarOVPN importa cada .ovpn no NetworkManager, substituindo a VPN de
// mesmo nome de uma execução anterior.
func importarOVPN(c *Ctx, arquivos []string) error {
	for _, arquivo := range arquivos {
		nome := strings.TrimSuffix(filepath.Base(arquivo), ".ovpn")
		avisarPermissaoOVPN(c, arquivo)

		// Reimporta para continuar idempotente em reexecuções, mas só
		// substitui uma conexão com esse nome que seja mesmo uma VPN,
		// para não levar junto uma conexão cabeada/Wi-Fi homônima.
		antes := conexoesNM(c)
		antigas, outroTipo := vpnsComNome(antes, nome)
		if outroTipo != "" {
			c.Log.Warnf("Já existe uma conexão '%s' do tipo %s (não VPN): pulando %s para não sobrescrevê-la.", nome, outroTipo, filepath.Base(arquivo))
			continue
		}
		// A antiga só sai depois de a nova estar importada: se a
		// importação falhar, o usuário não fica sem a VPN.
		if !c.Try("nmcli", "connection", "import", "type", "openvpn", "file", arquivo) {
			c.Log.Warnf("Falha ao importar %s, pulando (a conexão atual, se houver, foi mantida).", arquivo)
			continue
		}
		uuid := conexaoNova(antes, conexoesNM(c), nome)
		switch {
		case uuid == "" && c.DryRun:
			uuid = "<uuid da importada>"
		case uuid == "":
			c.Log.Warnf("Não encontrei a conexão '%s' importada; as anteriores com esse nome foram mantidas.", nome)
			continue
		}

		// DNS e domínio de busca nem sempre são preenchidos pela importação
		// automática do plugin; quando o .ovpn declara essas diretivas,
		// aplica manualmente.
		conteudo, err := c.ReadFile(arquivo)
		if err != nil {
			return err
		}
		dns, dominios := opcoesDNS(string(conteudo))
		if len(dns) > 0 {
			c.Try("nmcli", "connection", "modify", "uuid", uuid, "ipv4.dns", strings.Join(dns, " "))
		}
		if len(dominios) > 0 {
			c.Try("nmcli", "connection", "modify", "uuid", uuid, "ipv4.dns-search", strings.Join(dominios, " "))
		}
		for _, antiga := range antigas {
			if !c.Try("nmcli", "connection", "delete", "uuid", antiga) {
				c.Log.Warnf("Não foi possível remover a conexão '%s' anterior (%s): ficaram duas com esse nome.", nome, antiga)
			}
		}
		c.Log.Successf("Perfil '%s' importado.", nome)
	}
	return nil
}

// conexaoNM é uma conexão do NetworkManager.
type conexaoNM struct{ nome, uuid, tipo string }

// conexoesNM lista as conexões do NetworkManager.
func conexoesNM(c *Ctx) []conexaoNM {
	saida, _ := c.Output("nmcli", "-g", "NAME,UUID,TYPE", "connection", "show")
	return lerConexoesNM(saida)
}

// lerConexoesNM interpreta a saída de "nmcli -g NAME,UUID,TYPE connection
// show". No modo -g, ":" e "\" dentro dos valores vêm escapados com "\".
func lerConexoesNM(saida string) []conexaoNM {
	var out []conexaoNM
	for _, linha := range strings.Split(saida, "\n") {
		if linha == "" {
			continue
		}
		var campos []string
		var atual strings.Builder
		for i := 0; i < len(linha); i++ {
			switch {
			case linha[i] == '\\' && i+1 < len(linha):
				i++
				atual.WriteByte(linha[i])
			case linha[i] == ':':
				campos = append(campos, atual.String())
				atual.Reset()
			default:
				atual.WriteByte(linha[i])
			}
		}
		campos = append(campos, atual.String())
		if len(campos) == 3 {
			out = append(out, conexaoNM{campos[0], campos[1], campos[2]})
		}
	}
	return out
}

// vpnsComNome devolve os UUIDs das VPNs com esse nome e, se houver uma
// conexão de outro tipo com o mesmo nome, o tipo dela.
func vpnsComNome(conexoes []conexaoNM, nome string) (uuids []string, outroTipo string) {
	for _, cx := range conexoes {
		switch {
		case cx.nome != nome:
		case cx.tipo == "vpn":
			uuids = append(uuids, cx.uuid)
		default:
			outroTipo = cx.tipo
		}
	}
	return uuids, outroTipo
}

// conexaoNova devolve o UUID da VPN com esse nome que aparece em depois e
// não em antes (vazio se não houver exatamente uma).
func conexaoNova(antes, depois []conexaoNM, nome string) string {
	velhas := map[string]bool{}
	for _, cx := range antes {
		velhas[cx.uuid] = true
	}
	var novas []string
	for _, cx := range depois {
		if cx.nome == nome && cx.tipo == "vpn" && !velhas[cx.uuid] {
			novas = append(novas, cx.uuid)
		}
	}
	if len(novas) != 1 {
		return ""
	}
	return novas[0]
}

// avisarPermissaoOVPN avisa quando um .ovpn (que costuma trazer chave privada
// e certificados embutidos) pode ser lido por qualquer usuário da máquina.
func avisarPermissaoOVPN(c *Ctx, arquivo string) {
	if info, err := c.Stat(arquivo); err == nil && info.Mode().Perm()&0o004 != 0 {
		c.Log.Warnf("%s pode ser lido por qualquer usuário (permissão %o) e costuma conter chaves privadas: considere 'chmod 600'.", filepath.Base(arquivo), info.Mode().Perm())
	}
}

// O pacote "-gnome" traz o diálogo de autenticação GTK; no Fedora KDE, o
// plasma-nm-openvpn traz o do Plasma (no Arch e no Kubuntu, o plugin do
// NetworkManager basta: o plasma-nm já inclui o OpenVPN).
func instalarPluginOpenVPN(c *Ctx) error {
	if ehArch(c) {
		if pacoteInstalado(c, "networkmanager-openvpn") {
			return nil
		}
		return install(c, "networkmanager-openvpn")
	}
	if ehFedora(c) {
		// No KDE, o diálogo é o do plasma-nm, não o GTK.
		pkgs := []string{"NetworkManager-openvpn-gnome"}
		if ehKDE(c) {
			pkgs = []string{"NetworkManager-openvpn", "plasma-nm-openvpn"}
		}
		if pacoteInstalado(c, pkgs[len(pkgs)-1]) {
			return nil
		}
		return install(c, pkgs...)
	}
	if pacoteInstalado(c, "network-manager-openvpn") {
		return nil
	}
	if ehKDE(c) {
		return install(c, "network-manager-openvpn")
	}
	return install(c, "network-manager-openvpn", "network-manager-openvpn-gnome")
}

var (
	reDNS    = regexp.MustCompile(`(?m)^\s*dhcp-option\s+DNS\s+(\S+)`)
	reDomain = regexp.MustCompile(`(?m)^\s*dhcp-option\s+DOMAIN(?:-SEARCH)?\s+(\S+)`)
)

// opcoesDNS extrai as diretivas "dhcp-option DNS" e "dhcp-option DOMAIN" /
// "DOMAIN-SEARCH" de um arquivo .ovpn.
func opcoesDNS(conteudo string) (dns, dominios []string) {
	for _, m := range reDNS.FindAllStringSubmatch(conteudo, -1) {
		dns = append(dns, m[1])
	}
	for _, m := range reDomain.FindAllStringSubmatch(conteudo, -1) {
		dominios = append(dominios, m[1])
	}
	return dns, dominios
}

var virtManager = Module{
	ID:    "virt_manager",
	Grupo: GrupoRede,
	Title: "virt-manager (QEMU/KVM)",
	Desc:  "QEMU/KVM, libvirt e a interface gráfica virt-manager para máquinas virtuais",
	// "qemu-kvm" virou pacote virtual em versões recentes do Ubuntu;
	// "qemu-system-x86" é o pacote real que o provê.
	Run: func(c *Ctx) error {
		return instalarVirtManagerLibvirtd(c, "qemu-system-x86", "libvirt-daemon-system", "libvirt-clients", "bridge-utils", "virt-manager")
	},
	// O libvirt do Arch usa o libvirtd monolítico (como o Ubuntu); o
	// dnsmasq faz o DHCP da rede padrão.
	Arch: &Variante{
		Run: func(c *Ctx) error {
			return instalarVirtManagerLibvirtd(c, "virt-manager", "qemu-desktop", "libvirt", "dnsmasq")
		},
	},
	Fedora: &Variante{
		Run: instalarVirtManagerFedora,
	},
	Silverblue: &Variante{
		Desc:    "QEMU/KVM e libvirt no host e a interface gráfica virt-manager pelo Flatpak, para máquinas virtuais",
		Camadas: pacotesLibvirt,
		Run:     instalarVirtManagerSilverblue,
	},
}

// instalarVirtManagerLibvirtd instala os pacotes e ativa o libvirtd
// monolítico (Ubuntu e Arch).
func instalarVirtManagerLibvirtd(c *Ctx, pkgs ...string) error {
	c.Log.Infof("Instalando virt-manager (QEMU/KVM + libvirt)...")
	avisarSemVirtualizacao(c)
	err := step(
		func() error { return install(c, pkgs...) },
		func() error { return c.Run("systemctl", "enable", "--now", "libvirtd") },
		func() error { return addUserToGroup(c, "libvirt") },
		func() error { return addUserToGroup(c, "kvm") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("virt-manager instalado. '%s' foi adicionado aos grupos libvirt/kvm (é preciso reabrir a sessão para valer).", c.User)
	return nil
}

// driversLibvirt são os daemons modulares que o virt-manager usa com o QEMU
// (https://libvirt.org/daemons.html): no Fedora o libvirt roda assim, cada
// driver no seu virt<driver>d, iniciado pelos sockets do systemd, em vez do
// libvirtd monolítico do Ubuntu.
var driversLibvirt = []string{"qemu", "network", "nodedev", "nwfilter", "secret", "storage"}

func socketsLibvirt() []string {
	var out []string
	for _, d := range driversLibvirt {
		out = append(out, "virt"+d+"d.socket", "virt"+d+"d-ro.socket", "virt"+d+"d-admin.socket")
	}
	return out
}

func instalarVirtManagerFedora(c *Ctx) error {
	c.Log.Infof("Instalando virt-manager (QEMU/KVM + libvirt)...")
	avisarSemVirtualizacao(c)
	pkgs := append([]string{"virt-manager"}, pacotesLibvirt...)
	err := step(
		func() error { return install(c, pkgs...) },
		func() error { return c.Run("systemctl", append([]string{"enable", "--now"}, socketsLibvirt()...)...) },
		func() error { return addUserToGroup(c, "libvirt") },
		func() error { return addUserToGroup(c, "kvm") },
	)
	if err != nil {
		return err
	}
	c.Log.Successf("virt-manager instalado. '%s' foi adicionado aos grupos libvirt/kvm (é preciso reabrir a sessão para valer).", c.User)
	return nil
}

// avisarSemVirtualizacao avisa quando a CPU não anuncia VT-x/AMD-V.
func avisarSemVirtualizacao(c *Ctx) {
	if cpu, err := c.ReadFile("/proc/cpuinfo"); err == nil &&
		!strings.Contains(string(cpu), "vmx") && !strings.Contains(string(cpu), "svm") {
		c.Log.Warnf("CPU sem suporte a virtualização por hardware (VT-x/AMD-V) ou não habilitado na BIOS/UEFI — o KVM pode não funcionar.")
	}
}
