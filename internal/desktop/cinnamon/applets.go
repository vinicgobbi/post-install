package cinnamon

import (
	"slices"
	"strconv"
	"strings"

	"github.com/vinicgobbi/post-install/internal/comum/gvariant"
	"github.com/vinicgobbi/post-install/internal/comum/repo"
	"github.com/vinicgobbi/post-install/internal/core"
)

// Applets: o Cinnamon não roda as extensões do GNOME Shell, e os
// equivalentes das que o GNOME usa para lock keys (lockkeys@vaina.lt) e KDE
// Connect (GSConnect) são applets da Cinnamon Spices, mais o próprio KDE
// Connect. spices é o repositório da Cinnamon Spices no commit fixado. É o
// extensoes_gnome do Cinnamon.
func Applets(spices repo.Pin) core.Module {
	return core.Module{
		ID:    "extensoes_gnome",
		Grupo: core.GrupoGNOME,
		Title: "Applets do Cinnamon: lock keys e KDE Connect",
		Desc:  "Instala o KDE Connect e os applets da Cinnamon Spices de lock keys (betterlock) e do KDE Connect, coloca os dois no painel, adiciona 'Enviar pelo KDE Connect' ao Nemo e libera as portas do KDE Connect no ufw, se ele estiver ativo",
		Run:   func(c *core.Ctx) error { return instalarApplets(c, spices) },
	}
}

// appletsCinnamon são os applets da Cinnamon Spices instalados e colocados no
// painel, na ordem em que ficam nele.
var appletsCinnamon = []string{
	"betterlock",          // indicador de Caps Lock e Num Lock
	"kdecapplet@joejoetv", // dispositivos do KDE Connect
}

// ancoraApplets é o applet do painel à esquerda do qual os applets
// novos entram (o de teclado, que vem no painel padrão do Mint).
const ancoraApplets = "keyboard@cinnamon.org"

// portasKDEConnect são as portas que o KDE Connect usa para achar e falar com
// os dispositivos (TCP e UDP).
const portasKDEConnect = "1714:1764"

func instalarApplets(c *core.Ctx, spices repo.Pin) error {
	c.Log.Infof("Instalando o KDE Connect e os applets do Cinnamon...")
	if err := step(
		func() error { return c.Pacotes.Instalar(c, nil, "kdeconnect") },
		func() error { return garantir(c, "git", "git") },
		func() error { return c.AsUser(scriptApplets(spices, appletsCinnamon)) },
		func() error { return c.AsUser(scriptAcaoKDEConnect) },
	); err != nil {
		return err
	}

	out, err := c.OutputAsUser("gsettings get org.cinnamon enabled-applets")
	if err != nil {
		return err
	}
	atual := gvariant.ParseStrv(out)
	if novo := incluirApplets(atual, appletsCinnamon, ancoraApplets); !slices.Equal(novo, atual) {
		if err := c.AsUser("gsettings set org.cinnamon enabled-applets " + shQuote(gvariant.Strv(novo))); err != nil {
			return err
		}
		c.Log.Infof("Applets colocados no painel.")
	} else {
		c.Log.Infof("Applets já estavam no painel.")
	}

	if err := liberarKDEConnectNoUfw(c); err != nil {
		return err
	}
	c.Log.Successf("KDE Connect e applets do Cinnamon instalados (o indicador de lock keys só funciona na sessão X11).")
	return nil
}

// scriptApplets baixa só as pastas dos applets do repositório da
// Cinnamon Spices, no commit fixado (spices), e as copia para
// ~/.local/share/cinnamon/applets (substituindo uma versão anterior).
func scriptApplets(spices repo.Pin, uuids []string) string {
	var pastas, copias strings.Builder
	for _, u := range uuids {
		pastas.WriteString(" " + shQuote("/"+u+"/files/"))
		copias.WriteString("rm -rf \"$dest\"/" + shQuote(u) + "\n")
		copias.WriteString("cp -r \"$tmp\"/" + shQuote(u+"/files/"+u) + " \"$dest\"/\n")
	}
	return `set -e
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone --quiet --filter=blob:none --no-checkout --depth 1 ` + shQuote(spices.Repo) + ` "$tmp"
git -C "$tmp" sparse-checkout set --no-cone` + pastas.String() + `
git -C "$tmp" fetch --quiet --depth 1 --filter=blob:none origin ` + shQuote(spices.Commit) + `
git -C "$tmp" -c advice.detachedHead=false checkout --quiet ` + shQuote(spices.Commit) + `
dest="$HOME/.local/share/cinnamon/applets"
mkdir -p "$dest"
` + copias.String()
}

// scriptAcaoKDEConnect grava a ação do Nemo que envia os arquivos
// selecionados para um dispositivo pareado no KDE Connect. A janela de
// escolha usa o xenity (Mint 27) ou o zenity (Mint 22); com um dispositivo
// só, envia direto.
const scriptAcaoKDEConnect = `set -e
dir="$HOME/.local/share/nemo/actions"
mkdir -p "$dir"
cat > "$dir/post-install-kdeconnect.sh" <<'ACAO'
#!/bin/bash
# Envia os arquivos para um dispositivo do KDE Connect (ação do Nemo do post-install).
dialogo=$(command -v xenity || command -v zenity) || exit 1
declare -A ids
while read -r id nome; do
    [ -n "$id" ] && ids["$nome"]=$id
done < <(kdeconnect-cli --id-name-only --list-available 2>/dev/null)
if [ ${#ids[@]} -eq 0 ]; then
    "$dialogo" --error --text="Nenhum dispositivo disponível.\n\nConfira o KDE Connect no celular e tente de novo."
    exit 1
fi
if [ ${#ids[@]} -eq 1 ]; then
    escolhido="${!ids[*]}"
else
    escolhido=$("$dialogo" --list --title="Enviar pelo KDE Connect" --text="Escolha o dispositivo:" --column="Dispositivo" "${!ids[@]}") || exit 0
fi
[ -n "$escolhido" ] || exit 0
for arquivo in "$@"; do
    kdeconnect-cli --device "${ids[$escolhido]}" --share "$arquivo"
done
ACAO
chmod 0755 "$dir/post-install-kdeconnect.sh"
cat > "$dir/post-install-kdeconnect.nemo_action" <<ACAO
[Nemo Action]
Name=Enviar pelo KDE Connect
Comment=Envia os arquivos selecionados para um dispositivo pareado no KDE Connect
Exec=$dir/post-install-kdeconnect.sh %F
Icon-Name=kdeconnect
Selection=notnone
Extensions=nodirs;
Quote=double
Dependencies=kdeconnect-cli;
ACAO
`

// liberarKDEConnectNoUfw abre as portas do KDE Connect se o ufw estiver
// ativo; inativo (ou ausente), o firewall fica como está.
func liberarKDEConnectNoUfw(c *core.Ctx) error {
	if !c.Exists("ufw") {
		return nil
	}
	out, err := c.Output("ufw", "status")
	if err != nil || !strings.Contains(out, "Status: active") {
		return nil
	}
	c.Log.Infof("ufw ativo: liberando as portas %s (TCP e UDP) do KDE Connect...", portasKDEConnect)
	return step(
		func() error { return c.Run("ufw", "allow", portasKDEConnect+"/tcp", "comment", "KDE Connect") },
		func() error { return c.Run("ufw", "allow", portasKDEConnect+"/udp", "comment", "KDE Connect") },
	)
}

// incluirApplets acrescenta ao enabled-applets do Cinnamon os applets que
// ainda não estão em nenhum painel, à esquerda da âncora (na mesma zona do
// mesmo painel) ou, sem ela, no começo da zona direita do panel1. As
// entradas têm o formato "painel:zona:ordem:uuid:instância"; a ordem da zona
// é renumerada e cada applet novo ganha a próxima instância livre.
func incluirApplets(atual, uuids []string, ancora string) []string {
	type entrada struct {
		campos []string
		ordem  int
	}
	var entradas []entrada
	presentes := map[string]bool{}
	maiorID := 0
	painel, zona := "panel1", "right"
	achouAncora := false
	for _, e := range atual {
		campos := strings.Split(e, ":")
		ordem := -1
		if len(campos) >= 5 {
			presentes[campos[3]] = true
			ordem, _ = strconv.Atoi(campos[2])
			if id, err := strconv.Atoi(campos[4]); err == nil && id > maiorID {
				maiorID = id
			}
			if campos[3] == ancora && !achouAncora {
				painel, zona, achouAncora = campos[0], campos[1], true
			}
		}
		entradas = append(entradas, entrada{campos, ordem})
	}

	var novos []string
	for _, u := range uuids {
		if !presentes[u] {
			novos = append(novos, u)
		}
	}
	if len(novos) == 0 {
		return slices.Clone(atual)
	}

	// Os índices das entradas da zona, na ordem atual.
	var zonaIdx []int
	for i, e := range entradas {
		if len(e.campos) >= 5 && e.campos[0] == painel && e.campos[1] == zona {
			zonaIdx = append(zonaIdx, i)
		}
	}
	slices.SortStableFunc(zonaIdx, func(a, b int) int { return entradas[a].ordem - entradas[b].ordem })
	pos := 0
	if achouAncora {
		pos = slices.IndexFunc(zonaIdx, func(i int) bool { return entradas[i].campos[3] == ancora })
	}
	for _, u := range novos {
		maiorID++
		entradas = append(entradas, entrada{campos: []string{painel, zona, "0", u, strconv.Itoa(maiorID)}})
	}
	novosIdx := make([]int, len(novos))
	for i := range novos {
		novosIdx[i] = len(entradas) - len(novos) + i
	}
	ordemZona := slices.Concat(zonaIdx[:pos], novosIdx, zonaIdx[pos:])
	for n, i := range ordemZona {
		entradas[i].campos[2] = strconv.Itoa(n)
	}

	out := make([]string, len(entradas))
	for i, e := range entradas {
		out[i] = strings.Join(e.campos, ":")
	}
	return out
}
