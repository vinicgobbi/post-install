#!/usr/bin/env bash
# Roda os módulos dados duas vezes num contêiner da imagem dada e falha se a
# segunda execução falhar ou mudar alguma coisa: pacotes instalados ou
# arquivos de /etc, /usr/local e da home do usuário.
#
#   scripts/reexecucao.sh IMAGEM MODULOS BINARIO
#
# O BINARIO é o post-install compilado (estático). Usa o docker ou, sem ele,
# o podman.
#
# O contêiner não tem sessão gráfica, systemd nem rpm-ostree: os módulos do
# desktop, os serviços (libvirtd, tailscaled) e o Silverblue ficam de fora.
set -euo pipefail

if [ $# -ne 3 ]; then
	echo "uso: $0 IMAGEM MODULOS BINARIO" >&2
	exit 2
fi
imagem=$1
modulos=$2
binario=$(realpath "$3")

motor=docker
command -v docker >/dev/null || motor=podman

# O script abaixo roda dentro do contêiner, como root.
"$motor" run --rm -i -v "$binario:/post-install:ro" -e MODULOS="$modulos" "$imagem" bash -s <<'DENTRO'
set -euo pipefail

# O post-install só aceita os sistemas com desktop: o contêiner ganha um
# gnome-shell falso e, no Fedora, a variante Workstation. Os certificados
# e o usuário alvo vêm de qualquer instalação de verdade.
printf '#!/bin/sh\n' > /usr/bin/gnome-shell
chmod +x /usr/bin/gnome-shell
if command -v apt-get >/dev/null; then
	# Um espelho no meio da sincronização falha o update ("Mirror sync in
	# progress?"): tenta de novo algumas vezes antes de desistir.
	for tentativa in 1 2 3 4 5; do
		apt-get -qq update >/dev/null && break
		[ "$tentativa" -lt 5 ] || exit 1
		echo "apt-get update falhou (tentativa $tentativa); de novo em 30 s." >&2
		sleep 30
	done
	DEBIAN_FRONTEND=noninteractive apt-get -qq install -y ca-certificates >/dev/null
elif command -v pacman >/dev/null; then
	# A imagem vem sem o chaveiro do pacman, que toda instalação tem, e com
	# pacotes da data em que foi gerada.
	pacman-key --init >/dev/null 2>&1
	pacman-key --populate archlinux >/dev/null 2>&1
	# O diffutils, usado no fim deste script, também não vem na imagem.
	pacman -Syu --needed --noconfirm diffutils >/dev/null
else
	sed -i 's/^VARIANT_ID=.*/VARIANT_ID=workstation/; s/^VARIANT=.*/VARIANT="Workstation Edition"/' /usr/lib/os-release
fi
useradd -m ana

# estado lista os pacotes e o hash dos arquivos de /etc, /usr/local e da
# home, menos os que mudam sozinhos a cada execução (caches, logs e o
# chaveiro do pacman).
estado() {
	if command -v dpkg-query >/dev/null; then
		dpkg-query -W -f '${Package} ${Version}\n'
	elif command -v pacman >/dev/null; then
		pacman -Q
	else
		rpm -qa | sort
	fi
	find /etc /usr/local /home/ana -xdev -type f \
		-not -path '/home/ana/.cache/*' \
		-not -path '/home/ana/.local/state/*' \
		-not -path '/home/ana/.local/share/post-install/*' \
		-not -path '/etc/pacman.d/gnupg/*' \
		-not -name 'ld.so.cache' \
		-print0 | sort -z | xargs -0 -r sha256sum
}

rodar() {
	echo "::group::execução $1"
	/post-install --no-tui --no-update-check --yes --user ana --log-dir /tmp --modules "$MODULOS"
	echo "::endgroup::"
}

rodar 1
estado > /tmp/estado1
rodar 2
estado > /tmp/estado2
if ! diff -u /tmp/estado1 /tmp/estado2; then
	echo "A segunda execução mudou o estado acima." >&2
	exit 1
fi
echo "A segunda execução não mudou nada."
DENTRO
