#!/usr/bin/env bash
# Confere se há versão nova de cada código de terceiros/pessoal fixado no
# post-install e, se houver, atualiza o pin no lugar. Usado pelo workflow
# .github/workflows/pins.yml (que abre um PR com o resultado), mas também
# roda à mão a partir da raiz do repositório.
#
# Pins conferidos:
#   - internal/pins/pins.go: pares <nome>Repo/<nome>Commit (último
#     commit da branch principal), inclusive os PKGBUILDs do AUR (aur<Nome>)
#   - Config/gnome/extensoes.txt: linhas "uuid url commit" (último commit)
#   - internal/comum/solaar/solaar.go + 42-logitech-unify-permissions.rules: regra
#     UDEV do Solaar (última tag estável)
#
# O resumo das mudanças (em Markdown, para o corpo do PR) vai para o arquivo
# em $PINS_RESUMO (padrão: pins-resumo.md).
set -euo pipefail

PINS="internal/pins/pins.go"
APPS="internal/comum/solaar/solaar.go"
EXTENSOES="Config/gnome/extensoes.txt"
REGRA="internal/comum/solaar/42-logitech-unify-permissions.rules"
RESUMO="${PINS_RESUMO:-pins-resumo.md}"

: >"$RESUMO"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

anotar() { echo "- $*" | tee -a "$RESUMO"; }

# URL web do repositório (sem .git), para os links de comparação.
web() { echo "${1%.git}"; }

# Link para revisar o que mudou entre dois commits. No AUR (cgit), o diff
# do PKGBUILD; nos outros, a comparação do GitHub.
comparar() {
    local repo="$1" atual="$2" novo="$3"
    if [[ "$repo" == https://aur.archlinux.org/* ]]; then
        local pkg="${repo#https://aur.archlinux.org/}"
        pkg="${pkg%.git}"
        echo "https://aur.archlinux.org/cgit/aur.git/diff/?h=${pkg}&id=${novo}&id2=${atual}"
    else
        echo "$(web "$repo")/compare/$atual...$novo"
    fi
}

# Commit do HEAD do repositório. O ls-remote casa o padrão "HEAD" com o fim
# de qualquer ref (o AUR devolve a linha duas vezes): só a ref HEAD exata
# vale, e o resultado tem de ser um SHA-1 completo, que vai num sed.
ultimo_commit() {
    local sha
    sha="$(git ls-remote "$1" HEAD | awk '$2 == "HEAD" { print $1; exit }')"
    if [[ ! "$sha" =~ ^[0-9a-f]{40}$ ]]; then
        echo "aviso: HEAD de $1 não é um commit (\"$sha\")" >&2
        return 0
    fi
    echo "$sha"
}

# Última tag que casa com o padrão (ERE), em ordem de versão.
ultima_tag() {
    git ls-remote --tags --refs "$1" | sed 's#.*refs/tags/##' | grep -E "$2" | sort -V | tail -1
}

# ---- Commits fixados em pins.go ----
while read -r nome atual; do
    repo="$(sed -nE "s/^\s*${nome}Repo\s*=\s*\"([^\"]+)\".*/\1/p" "$PINS")"
    if [[ -z "$repo" ]]; then
        echo "aviso: ${nome}Repo não encontrado em $PINS" >&2
        continue
    fi
    novo="$(ultimo_commit "$repo")"
    if [[ -n "$novo" && "$novo" != "$atual" ]]; then
        sed -i "s/$atual/$novo/" "$PINS"
        anotar "**${nome}**: [\`${atual:0:7}...${novo:0:7}\`]($(comparar "$repo" "$atual" "$novo"))"
    fi
done < <(sed -nE 's/^\s*(\w+)Commit\s*=\s*"([0-9a-f]{40})".*/\1 \2/p' "$PINS")

# ---- Commits fixados em extensoes.txt ----
while read -r uuid repo atual; do
    novo="$(ultimo_commit "$repo")"
    if [[ -n "$novo" && "$novo" != "$atual" ]]; then
        sed -i "s/$atual/$novo/" "$EXTENSOES"
        anotar "**${uuid}**: [\`${atual:0:7}...${novo:0:7}\`]($(web "$repo")/compare/$atual...$novo)"
    fi
done < <(grep -E '^[^#-]\S*\s+https://\S+\s+[0-9a-f]{40}\s*$' "$EXTENSOES" || true)

# ---- Regra UDEV do Solaar ----
solaar_atual="$(sed -nE 's/^const Tag = "([^"]+)".*/\1/p' "$APPS")"
solaar_novo="$(ultima_tag https://github.com/pwr-Solaar/Solaar.git '^[0-9]+\.[0-9]+\.[0-9]+$')"
if [[ -n "$solaar_novo" && "$solaar_novo" != "$solaar_atual" ]]; then
    curl -fsSL --proto '=https' "https://raw.githubusercontent.com/pwr-Solaar/Solaar/$solaar_novo/rules.d-uinput/42-logitech-unify-permissions.rules" -o "$TMP/regra"
    sed -i "s/^const Tag = \"$solaar_atual\"/const Tag = \"$solaar_novo\"/" "$APPS"
    if cmp -s "$TMP/regra" "$REGRA"; then
        anotar "**Solaar**: $solaar_atual → $solaar_novo (regra UDEV sem mudanças)"
    else
        cp "$TMP/regra" "$REGRA"
        anotar "**Solaar**: $solaar_atual → $solaar_novo — **a regra UDEV mudou** (roda como root: revise o diff com atenção)"
    fi
fi

if [[ ! -s "$RESUMO" ]]; then
    echo "Todos os pins já estão na versão mais recente."
fi
