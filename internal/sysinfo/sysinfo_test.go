package sysinfo

import (
	"bufio"
	"slices"
	"strings"
	"testing"
)

func kv(s string) map[string]string {
	return parseKV(bufio.NewScanner(strings.NewReader(s)))
}

func TestFromRelease(t *testing.T) {
	tests := []struct {
		name       string
		osRelease  string
		familia    Familia
		codename   string
		msVersion  string
		msCodename string
		// ubuntuVersion vazio = não confere (casos antigos, ou o Fedora).
		ubuntuVersion string
		warnings      int
		naoTestada    bool
		wantErr       bool
	}{
		{name: "ubuntu jammy", osRelease: `ID=ubuntu
ID_LIKE=debian
VERSION_ID="22.04"
VERSION_CODENAME=jammy
UBUNTU_CODENAME=jammy`, familia: Ubuntu, codename: "jammy", msVersion: "22.04", msCodename: "jammy", ubuntuVersion: "22.04"},
		{name: "ubuntu noble", osRelease: `ID=ubuntu
ID_LIKE=debian
VERSION_ID="24.04"
VERSION_CODENAME=noble
UBUNTU_CODENAME=noble`, familia: Ubuntu, codename: "noble", msVersion: "24.04"},
		{name: "ubuntu resolute", osRelease: `ID=ubuntu
VERSION_ID="26.04"
UBUNTU_CODENAME=resolute`, familia: Ubuntu, codename: "resolute", msVersion: "26.04"},
		{name: "ubuntu futuro usa fallback e pede confirmação", osRelease: `ID=ubuntu
VERSION_ID="26.10"
UBUNTU_CODENAME=zesty2`, familia: Ubuntu, codename: "zesty2", msVersion: "26.04", msCodename: "resolute", ubuntuVersion: "26.10", warnings: 2, naoTestada: true},
		{name: "ubuntu focal nao suportado", osRelease: `ID=ubuntu
VERSION_ID="20.04"
UBUNTU_CODENAME=focal`, wantErr: true},
		{name: "ubuntu interina antiga nao suportada", osRelease: `ID=ubuntu
VERSION_ID="25.04"
UBUNTU_CODENAME=plucky`, wantErr: true},
		{name: "mint 22 pela base noble", osRelease: `ID=linuxmint
ID_LIKE="ubuntu debian"
VERSION_ID="22.2"
VERSION_CODENAME=zara
UBUNTU_CODENAME=noble`, familia: Ubuntu, codename: "noble", msVersion: "24.04", ubuntuVersion: "24.04"},
		{name: "mint 27 pela base resolute", osRelease: `ID=linuxmint
ID_LIKE="ubuntu debian"
VERSION_ID="27"
VERSION_CODENAME=adrien
UBUNTU_CODENAME=resolute`, familia: Ubuntu, codename: "resolute", msVersion: "26.04", ubuntuVersion: "26.04"},
		{name: "mint 21 pela base jammy", osRelease: `ID=linuxmint
VERSION_ID="21.3"
VERSION_CODENAME=virginia
UBUNTU_CODENAME=jammy`, familia: Ubuntu, codename: "jammy", msVersion: "22.04", ubuntuVersion: "22.04"},
		{name: "mint com base fora do suporte", osRelease: `ID=linuxmint
VERSION_ID="20.3"
UBUNTU_CODENAME=focal`, wantErr: true},
		{name: "lmde nao suportado", osRelease: `ID=linuxmint
ID_LIKE=debian
VERSION_ID="7"
VERSION_CODENAME=gigi
DEBIAN_CODENAME=trixie`, wantErr: true},
		{name: "zorin 18 pela base noble", osRelease: `ID=zorin
ID_LIKE="ubuntu debian"
VERSION_ID="18"
VERSION_CODENAME=noble
UBUNTU_CODENAME=noble`, familia: Ubuntu, codename: "noble", msVersion: "24.04", ubuntuVersion: "24.04"},
		{name: "zorin 17 pela base jammy", osRelease: `ID=zorin
VERSION_ID="17"
UBUNTU_CODENAME=jammy`, familia: Ubuntu, codename: "jammy", msVersion: "22.04", ubuntuVersion: "22.04"},
		{name: "cachyos rolling", osRelease: `NAME="CachyOS Linux"
PRETTY_NAME="CachyOS"
ID=cachyos
ID_LIKE=arch
BUILD_ID=rolling`, familia: Arch},
		{name: "arch puro", osRelease: `NAME="Arch Linux"
PRETTY_NAME="Arch Linux"
ID=arch
BUILD_ID=rolling`, familia: Arch},
		{name: "endeavouros nao suportado", osRelease: `ID=endeavouros
ID_LIKE=arch
BUILD_ID=rolling`, wantErr: true},
		{name: "manjaro nao suportado", osRelease: `ID=manjaro
ID_LIKE=arch`, wantErr: true},
		{name: "pop nao suportado", osRelease: `ID=pop
ID_LIKE="ubuntu debian"
UBUNTU_CODENAME=noble`, wantErr: true},
		{name: "debian nao suportado", osRelease: `ID=debian
VERSION_ID="12"
VERSION_CODENAME=bookworm`, wantErr: true},
		{name: "fedora workstation", osRelease: `ID=fedora
VERSION_ID=44
VARIANT_ID=workstation
PRETTY_NAME="Fedora Linux 44 (Workstation Edition)"`, familia: Fedora, msVersion: "10"},
		{name: "fedora futuro pede confirmação", osRelease: "ID=fedora\nVERSION_ID=99\nVARIANT_ID=workstation", familia: Fedora, msVersion: "10", warnings: 1, naoTestada: true},
		{name: "fedora fora de manutenção", osRelease: "ID=fedora\nVERSION_ID=40\nVARIANT_ID=workstation", wantErr: true},
		{name: "fedora sem variante", osRelease: "ID=fedora\nVERSION_ID=44", wantErr: true},
		{name: "fedora silverblue", osRelease: "ID=fedora\nVERSION_ID=44\nVARIANT_ID=silverblue", familia: FedoraAtomico, msVersion: "10"},
		{name: "silverblue futuro pede confirmação", osRelease: "ID=fedora\nVERSION_ID=99\nVARIANT_ID=silverblue", familia: FedoraAtomico, msVersion: "10", warnings: 1, naoTestada: true},
		{name: "silverblue fora de manutenção", osRelease: "ID=fedora\nVERSION_ID=40\nVARIANT_ID=silverblue", wantErr: true},
		{name: "fedora kde", osRelease: "ID=fedora\nVERSION_ID=44\nVARIANT_ID=kde", familia: Fedora, msVersion: "10"},
		{name: "fedora kinoite", osRelease: "ID=fedora\nVERSION_ID=44\nVARIANT_ID=kinoite", wantErr: true},
		{name: "fedora xfce", osRelease: "ID=fedora\nVERSION_ID=44\nVARIANT_ID=xfce", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := fromRelease(kv(tt.osRelease))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("esperava erro, veio %+v", info)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if info.Familia != tt.familia || info.Codename != tt.codename || info.MSRepoVersion != tt.msVersion ||
				len(info.Warnings) != tt.warnings || info.NaoTestada != tt.naoTestada {
				t.Errorf("resultado inesperado: %+v", info)
			}
			if tt.msCodename != "" && info.MSRepoCodename != tt.msCodename {
				t.Errorf("MSRepoCodename = %q, esperado %q", info.MSRepoCodename, tt.msCodename)
			}
			if tt.ubuntuVersion != "" && info.UbuntuVersion != tt.ubuntuVersion {
				t.Errorf("UbuntuVersion = %q, esperado %q", info.UbuntuVersion, tt.ubuntuVersion)
			}
		})
	}
}

// A edição KDE do Fedora sai da leitura do os-release com o desktop esperado
// (o conferirDesktop exige o Plasma); a Workstation, sem desktop definido.
func TestFedoraKDE(t *testing.T) {
	kde, err := fromRelease(kv("ID=fedora\nVERSION_ID=44\nVARIANT_ID=kde"))
	if err != nil || kde.Desktop != KDE {
		t.Errorf("Fedora KDE: Desktop = %q, erro %v", kde.Desktop, err)
	}
	ws, err := fromRelease(kv("ID=fedora\nVERSION_ID=44\nVARIANT_ID=workstation"))
	if err != nil || ws.Desktop != "" {
		t.Errorf("Fedora Workstation: Desktop = %q, erro %v", ws.Desktop, err)
	}
}

// O Mint exige o Cinnamon; as outras, o GNOME Shell (o que recusa o Mint
// MATE/Xfce e o Zorin Lite).
func TestConferirDesktop(t *testing.T) {
	tests := []struct {
		id      string
		bins    []string
		want    Desktop
		wantErr bool
	}{
		{id: "ubuntu", bins: []string{"gnome-shell"}, want: GNOME},
		{id: "ubuntu", bins: []string{"cinnamon"}, wantErr: true},
		{id: "ubuntu", bins: []string{"plasmashell"}, want: KDE},
		{id: "ubuntu", bins: []string{"plasmashell", "gnome-shell"}, want: GNOME},
		{id: IDZorin, bins: []string{"plasmashell"}, wantErr: true},
		{id: IDZorin, bins: []string{"gnome-shell"}, want: GNOME},
		{id: IDZorin, bins: []string{"xfce4-session"}, wantErr: true},
		{id: IDMint, bins: []string{"cinnamon"}, want: Cinnamon},
		{id: IDMint, bins: []string{"cinnamon", "gnome-shell"}, want: Cinnamon},
		{id: IDMint, bins: []string{"mate-session"}, wantErr: true},
		{id: "fedora", bins: []string{"gnome-shell"}, want: GNOME},
		{id: "fedora-kde", bins: []string{"plasmashell"}, want: KDE},
		{id: "fedora-kde", bins: []string{"gnome-shell"}, wantErr: true},
		{id: "silverblue", bins: []string{"gnome-shell"}, want: GNOME},
		{id: "silverblue", bins: []string{"plasmashell"}, wantErr: true},
		{id: IDCachyOS, bins: []string{"plasmashell"}, want: KDE},
		{id: IDCachyOS, bins: []string{"gnome-shell"}, want: GNOME},
		{id: IDCachyOS, bins: []string{"plasmashell", "gnome-shell"}, want: KDE},
		{id: IDCachyOS, bins: []string{"Hyprland"}, wantErr: true},
		{id: IDArch, bins: []string{"gnome-shell"}, want: GNOME},
		{id: IDArch, bins: []string{"plasmashell", "gnome-shell"}, want: GNOME},
		{id: IDArch, bins: []string{"plasmashell"}, wantErr: true},
		{id: IDArch, bins: []string{"Hyprland"}, wantErr: true},
	}
	for _, tt := range tests {
		info := &Info{ID: tt.id, PrettyName: tt.id}
		switch tt.id {
		case IDArch, IDCachyOS:
			info.Familia = Arch
		case "fedora-kde":
			info.Familia, info.Desktop = Fedora, KDE
		case "silverblue":
			info.Familia = FedoraAtomico
		}
		err := conferirDesktop(info, func(bin string) bool { return slices.Contains(tt.bins, bin) })
		if tt.wantErr {
			if err == nil {
				t.Errorf("%s com %v: esperava erro", tt.id, tt.bins)
			}
			continue
		}
		if err != nil || info.Desktop != tt.want {
			t.Errorf("%s com %v: Desktop = %q, erro %v; esperado %q", tt.id, tt.bins, info.Desktop, err, tt.want)
		}
	}
}

// O ostree tem que bater com o os-release: o Silverblue só com ele, o
// Workstation e o KDE só sem ele.
func TestConferirOstree(t *testing.T) {
	for _, tt := range []struct {
		familia Familia
		ostree  bool
		wantErr bool
	}{
		{FedoraAtomico, true, false},
		{FedoraAtomico, false, true},
		{Fedora, true, true},
		{Fedora, false, false},
		{Ubuntu, false, false},
	} {
		err := conferirOstree(&Info{Familia: tt.familia, PrettyName: "x"}, func() bool { return tt.ostree })
		if (err != nil) != tt.wantErr {
			t.Errorf("%s com ostree=%v: erro %v, esperava erro = %v", tt.familia, tt.ostree, err, tt.wantErr)
		}
	}
}

// As listas de versoes.go precisam estar em ordem crescente: a última é a
// referência para "mais nova que as testadas".
func TestVersoesEmOrdem(t *testing.T) {
	for i := 1; i < len(ubuntuSuportadas); i++ {
		if compararVersoes(ubuntuSuportadas[i-1].Versao, ubuntuSuportadas[i].Versao) >= 0 {
			t.Errorf("ubuntuSuportadas fora de ordem: %v", ubuntuSuportadas)
		}
	}
	for i := 1; i < len(fedoraSuportadas); i++ {
		if compararVersoes(fedoraSuportadas[i-1].Versao, fedoraSuportadas[i].Versao) >= 0 {
			t.Errorf("fedoraSuportadas fora de ordem: %v", fedoraSuportadas)
		}
	}
	if len(ubuntuSuportadas) == 0 || len(fedoraSuportadas) == 0 {
		t.Error("lista de versões vazia")
	}
}

func TestJuntar(t *testing.T) {
	for in, want := range map[string]string{"": "", "a": "a", "a,b": "a e b", "a,b,c": "a, b e c"} {
		var itens []string
		if in != "" {
			itens = strings.Split(in, ",")
		}
		if got := juntar(itens); got != want {
			t.Errorf("juntar(%q) = %q, esperado %q", in, got, want)
		}
	}
}

func TestSummary(t *testing.T) {
	if s := (&Info{PrettyName: "Ubuntu 26.04 LTS", Codename: "resolute"}).Summary(); s != "Ubuntu 26.04 LTS (resolute)" {
		t.Errorf("Summary do Ubuntu = %q", s)
	}
	if s := (&Info{PrettyName: "Fedora Linux 44 (Workstation Edition)"}).Summary(); s != "Fedora Linux 44 (Workstation Edition)" {
		t.Errorf("Summary do Fedora = %q", s)
	}
	cachy := &Info{Familia: Arch, ID: IDCachyOS, PrettyName: "CachyOS", Desktop: KDE}
	if s := cachy.Summary(); s != "CachyOS (KDE Plasma)" {
		t.Errorf("Summary do CachyOS = %q", s)
	}
	kubuntu := &Info{Familia: Ubuntu, ID: "ubuntu", PrettyName: "Ubuntu 26.04 LTS", Codename: "resolute", Desktop: KDE}
	if s := kubuntu.Summary(); s != "Kubuntu (Ubuntu 26.04 LTS, resolute)" {
		t.Errorf("Summary do Kubuntu = %q", s)
	}
	mint := &Info{ID: IDMint, PrettyName: "Linux Mint 22.2", Codename: "noble", UbuntuVersion: "24.04"}
	if s := mint.Summary(); s != "Linux Mint 22.2 (base Ubuntu 24.04, noble)" {
		t.Errorf("Summary do Mint = %q", s)
	}
}
