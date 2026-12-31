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
# O contêiner não tem sessão gráfica nem rpm-ostree: os módulos do desktop e o
# Silverblue ficam de fora.
#
# Com o módulo docker na lista, o systemd roda como o PID 1, para o serviço
# iniciar de verdade, e no fim o Docker é usado como o usuário alvo. Isso
# exige um contêiner --privileged, que tem acesso ao kernel da máquina: rode
# numa máquina descartável (como a do CI). Sem ele, não há systemd.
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

# rodar_dentro roda como root, num contêiner da imagem, o script da entrada.
rodar_dentro() {
	"$motor" run --rm -i -v "$binario:/post-install:ro" -e MODULOS="$modulos" "$imagem" bash -s
}

# rodar_com_systemd é o rodar_dentro com o systemd como o PID 1. Os serviços
# que mexeriam no hardware ou no kernel da máquina ficam mascarados. Os dados
# do Docker ficam em volumes, porque o overlayfs não funciona sobre outro, e o
# /usr/lib/modules é o do kernel em uso, como numa máquina de verdade.
rodar_com_systemd() {
	local nome=reexecucao-$$ opcoes=(--privileged --cgroupns=private --tmpfs /run)
	[ "$motor" = docker ] || opcoes=(--privileged --systemd=always)
	# Roda dentro do contêiner: instala o systemd, se faltar, e passa a ele.
	local preparo
	preparo=$(
		cat <<'PREPARO'
set -e
mkdir -p /etc/systemd/system
for s in systemd-udevd.service systemd-udev-trigger.service systemd-udevd-kernel.socket \
	systemd-udevd-control.socket systemd-modules-load.service systemd-sysctl.service \
	systemd-resolved.service systemd-networkd.service systemd-timesyncd.service \
	systemd-oomd.service apparmor.service getty.target console-getty.service; do
	ln -sf /dev/null "/etc/systemd/system/$s"
done
if command -v apt-get >/dev/null; then
	for tentativa in 1 2 3 4 5; do
		apt-get -qq update && break
		[ "$tentativa" -lt 5 ] || exit 1
		sleep 30
	done
	DEBIAN_FRONTEND=noninteractive apt-get -qq install -y systemd systemd-sysv dbus >/dev/null
elif command -v dnf >/dev/null; then
	dnf -q install -y systemd >/dev/null
fi
exec /sbin/init --unit=multi-user.target
PREPARO
	)
	# shellcheck disable=SC2064 # o nome é o de agora
	trap "'$motor' rm -f -v '$nome' >/dev/null 2>&1 || true" EXIT
	"$motor" run -d --name "$nome" "${opcoes[@]}" \
		-v "$binario:/post-install:ro" -v /lib/modules:/usr/lib/modules:ro \
		-v /var/lib/docker -v /var/lib/containerd \
		"$imagem" bash -c "$preparo" >/dev/null
	local estado=
	until [ "$estado" = running ] || [ "$estado" = degraded ]; do
		if [ "$("$motor" inspect -f '{{.State.Running}}' "$nome")" != true ] || [ "$SECONDS" -gt 420 ]; then
			echo "O systemd não subiu no contêiner:" >&2
			"$motor" logs "$nome" 2>&1 | tail -n 40 >&2
			return 1
		fi
		sleep 2
		estado=$("$motor" exec "$nome" systemctl is-system-running 2>/dev/null) || true
	done
	"$motor" exec -i -e MODULOS="$modulos" "$nome" bash -s
}

case ",$modulos," in
*,docker,*) executar=rodar_com_systemd ;;
*) executar=rodar_dentro ;;
esac

# O script abaixo roda dentro do contêiner, como root.
"$executar" <<'DENTRO'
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

case ",$MODULOS," in
*,docker,*)
	# Numa falha, o log do serviço diz o motivo.
	trap '[ $? -eq 0 ] || journalctl -u docker -u containerd --no-pager -n 60 >&2' EXIT
	;;
esac

rodar 1
estado > /tmp/estado1
rodar 2
estado > /tmp/estado2
if ! diff -u /tmp/estado1 /tmp/estado2; then
	echo "A segunda execução mudou o estado acima." >&2
	exit 1
fi
echo "A segunda execução não mudou nada."

case ",$MODULOS," in
*,docker,*)
	# O su abre uma sessão nova, já com o grupo docker. A imagem vai fixada
	# pelo digest (hello-world:latest).
	systemctl is-enabled docker
	systemctl is-active docker
	su - ana -c 'set -e; docker version; docker compose version; docker buildx version
		docker run --rm hello-world@sha256:8c1bdbe92e92a6c632bd8ece95b3547a40c7607df1e44fd91f649a030a4abdd1'
	echo "O Docker funciona sem sudo para o usuário."
	;;
esac
DENTRO
