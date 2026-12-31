# POST — Pós-instalação com TUI

Binário em Go, com interface interativa no terminal (TUI), para configurar uma
workstation Ubuntu, Kubuntu, Fedora (Workstation, KDE Plasma ou Silverblue), Linux Mint (Cinnamon), Zorin OS (Core), CachyOS (KDE Plasma ou GNOME) ou Arch Linux (GNOME) recém-instalada: mirrors, atualização do sistema, Docker,
VSCode, Go, PHP + SQL Server, ferramentas de terminal (gh, gt (Gitea CLI), nmap, pipx, ffmpeg,
bashtop, FUSE 2 para AppImages), Flatpaks (incluindo jogos — Steam, Heroic,
ProtonPlus, PrismLauncher), AppImages (ArtCraft Launcher), Tailscale + Trayscale, Chrome, Bitwarden,
temas e ícones Yaru (com todas as variantes do tema nos apps Flatpak),
extensões e atalhos do GNOME, o ambiente do usuário (zsh,
Oh My Zsh com plugins, tema e aliases, FiraCode Nerd Font), mise com Node + pnpm e Rust (eza, topgrade, cargo-update), Claude Code, deploy-dev, importação de perfis OpenVPN, a configuração do Claude Code (pasta `Claude/`) e as extensões "Abrir com o
VSCode"/"Copiar caminho" no Nautilus.

## Sistemas suportados

- **Ubuntu com GNOME** (`ID=ubuntu` no `/etc/os-release` e o `gnome-shell`
  instalado), nas **LTS com suporte padrão** — hoje **22.04 (jammy), 24.04
  (noble) e 26.04 (resolute)**;
- **Kubuntu** (o mesmo `ID=ubuntu`, com o `plasmashell` instalado e sem o
  `gnome-shell`; com os dois, vale o GNOME), nas mesmas LTS. Os módulos são
  os do Ubuntu, com a variante do KDE no desktop (veja
  [No KDE Plasma](#no-kde-plasma));
- **Fedora Workstation** (`ID=fedora` e `VARIANT_ID=workstation`) e
  **Fedora KDE Plasma** (`VARIANT_ID=kde` e o `plasmashell` instalado), nas
  **versões em manutenção** — hoje **44 e 45**. Todos os módulos existem
  no Workstation, com os mesmos IDs; veja [No Fedora](#no-fedora) o que muda
  em cada um e [No KDE Plasma](#no-kde-plasma) o que muda no KDE;
- **Fedora Silverblue** (`ID=fedora`, `VARIANT_ID=silverblue`, o
  `/run/ostree-booted` e o `gnome-shell`), nas mesmas versões do Fedora. Os
  apps vêm do Flatpak, as ferramentas de terminal e de desenvolvimento de uma
  distrobox e o resto, em camadas do rpm-ostree; veja
  [No Fedora Silverblue](#no-fedora-silverblue);
- **Linux Mint com Cinnamon** (`ID=linuxmint` e o `cinnamon` instalado) e
  **Zorin OS Core** (`ID=zorin` e o `gnome-shell` instalado), nas versões com
  **base** numa das LTS do Ubuntu da lista (pelo `UBUNTU_CODENAME`) — hoje o
  Mint 21.x, 22.x e 27 (base Ubuntu 26.04) e o Zorin OS 17 e 18. Veja
  [No Linux Mint e no Zorin OS](#no-linux-mint-e-no-zorin-os);
- **CachyOS com KDE Plasma ou GNOME** (`ID=cachyos` e o `plasmashell` ou o
  `gnome-shell` instalado; com os dois, vale o KDE). É rolling, então não há
  lista de versões. Veja [No CachyOS](#no-cachyos);
- **Arch Linux com GNOME** (`ID=arch` e o `gnome-shell` instalado; com o KDE
  também instalado, vale o GNOME). Só com o KDE ou outro desktop, o programa
  para. Também é rolling. Veja [No Arch Linux](#no-arch-linux).

A lista de versões fica em
[`internal/sysinfo/versoes.go`](internal/sysinfo/versoes.go) e é mantida
pelo workflow `versoes.yml` (veja [Versões suportadas](#versões-suportadas)).

Qualquer outro sistema faz o programa parar com uma mensagem clara em vez de
continuar em um estado incerto — inclusive outros derivados do Ubuntu
(Pop!_OS, elementary...), as outras edições do Mint e do Zorin (MATE, Xfce,
Lite e o LMDE, com base Debian), um Mint ou Zorin com base fora da lista,
os outros sabores (Xubuntu, Lubuntu...), versões
fora do suporte padrão ou interinas entre as LTS suportadas, as outras
variantes atômicas do Fedora (Kinoite...), os outros derivados do Arch
(Manjaro, EndeavourOS...), o Arch sem o GNOME e o CachyOS com outros desktops
(Hyprland, Cosmic...).

**Versões mais novas que as da lista** (ex.: o Ubuntu 26.10, ou uma LTS que
saiu depois da release do post-install) podem funcionar, mas não foram
testadas: o programa avisa e pede confirmação antes de seguir (na TUI, uma
tela com "Sair" como padrão; no modo texto, `[s/N]`). Sem terminal
interativo, segue só com `--allow-untested-version` ou `--yes`; no
`--dry-run`, que não altera nada, só avisa. Nelas, o Ubuntu usa o
repositório da Microsoft da última LTS da lista (compatível).

### Firefox e Thunderbird sem snap

No Ubuntu, os pacotes `firefox` e `thunderbird` do repositório oficial são só
pacotes de transição que instalam a versão snap. Por isso:

- o módulo `firefox_thunderbird` segue a instrução oficial da Mozilla para o
  [repositório APT](https://packages.mozilla.org/apt) dela: chave em
  `/etc/apt/keyrings/packages.mozilla.org.asc`, conferência do fingerprint
  (`35BAA0B33E9EB396F59CA838C0BA5CE6DC6315A3`), repositório com as suítes
  `mozilla` (Firefox) e `thunderbird-deb` (Thunderbird) — em
  `mozilla.sources` (deb822) do Ubuntu 26.04 em diante, ou `mozilla.list` no
  24.04 e anteriores — e `/etc/apt/preferences.d/mozilla` com prioridade 1000
  para `packages.mozilla.org`;
- em seguida, instala os `.deb` da Mozilla (com
  `--allow-downgrades`, já que o pacote de transição tem epoch maior) e, depois,
  remove os snaps de ambos, se instalados. Antes de remover, copia o perfil do
  snap para `~/.mozilla/firefox` / `~/.thunderbird` quando o usuário ainda não
  tem um. A remoção é sem `--purge`, então o snapd guarda um snapshot por
  alguns dias.

## No Fedora

Os módulos têm os mesmos IDs e as mesmas flags nas duas distribuições; no
Fedora, cada um usa o `dnf` e os pacotes e repositórios RPM equivalentes.
Os repositórios de terceiros são gravados em `/etc/yum.repos.d` (com os
nomes das instruções oficiais) e as chaves, conferidas pelo fingerprint, em
`/etc/pki/rpm-gpg`; o dnf as importa na primeira instalação.

| ID | No Fedora |
|----|-----------|
| `mirrors` | `fastestmirror=True` e `max_parallel_downloads=10` em `/etc/dnf/libdnf5.conf.d/50-post-install.conf` (o Fedora já usa o metalink; o `/etc/dnf/dnf.conf` continua prevalecendo) |
| `atualizacao` / `limpeza` | `dnf upgrade --refresh` / `dnf autoremove` + `dnf clean all` |
| `ferramentas` | `gh` pelo repositório RPM oficial; `btop` (o `bashtop` não existe no Fedora), `ffmpeg-free` e `fuse-libs` |
| `shell` | igual (o `chsh` vem do `util-linux`) |
| `firefox_thunderbird` | os RPM do próprio Fedora (sem snap) |
| `chrome` | repositório RPM do Google, com a assinatura de cada pacote conferida |
| `bitwarden` | o `.rpm` oficial |
| `remover_libreoffice` | `dnf remove`, só se houver algo instalado |
| `flatpaks` / `flatpaks_jogos` | Flathub ativado e sem filtro |
| `openlogi` | o `.rpm` da release (SHA-256 conferido), que traz a regra do udev e o agente; remove o `solaar`/`solaar-udev` |
| `gf75` | o `.rpm` da release (SHA-256 conferido), que traz a regra do udev |
| `git_gcm` | o `.tar.gz` da release, no mesmo layout do `.deb` (`/usr/local/share/gcm-core`) |
| `docker` | repositório RPM oficial do Docker; remove antes o `moby-engine`, o `docker-cli` e o `podman-docker` do Fedora, se instalados (veja [Docker](#docker)) |
| `vscode` / `mise` | repositórios RPM oficiais |
| `php_sqlserver` | repositório da Microsoft para o **RHEL** (a Microsoft não publica para o Fedora; o módulo avisa), extensões em `/etc/php.d` |
| `rust` | dependências de compilação do Fedora |
| `tailscale` | repositório RPM oficial |
| `firewall` | a interface do firewalld, que o Fedora já traz ativo: `firewall-config` no GNOME e `plasma-firewall` no KDE (a zona padrão não muda) |
| `virt_manager` | libvirt com os daemons modulares (`virtqemud`...), o padrão do Fedora |
| `temas_yaru` | só os **ícones** Yaru-dark; o tema é o **adw-gtk3-dark** (o visual do libadwaita nos apps GTK 3), também nos Flatpaks; e os botões de **minimizar e maximizar** voltam às janelas (`button-layout` `appmenu:minimize,maximize,close`) |
| `extensoes` | no lugar da dock, do AppIndicator e do Tiling Assistant do Ubuntu, as equivalentes do extensions.gnome.org (veja [Extensões do GNOME](#extensões-do-gnome)) |
| `nautilus` | `nautilus-python` e `python3-gobject` |
| `ovpn` | `NetworkManager-openvpn-gnome`; no KDE, `NetworkManager-openvpn` e `plasma-nm-openvpn` (o diálogo do Plasma) |
| `go`, `node`, `claude_code`, `deploy_dev`, `papel_parede`, `atalhos`, `menu_apps` | iguais |

No **Fedora KDE Plasma**, os módulos do desktop seguem a variante do KDE
(veja [No KDE Plasma](#no-kde-plasma)) e o `temas_yaru` fica indisponível:
o Plasma mantém o tema dele.

## No Fedora Silverblue

No Silverblue o `/usr` é só leitura e não há `dnf` no host. Cada módulo
segue um destes caminhos, nesta ordem de preferência:

1. **Flatpak** para os apps gráficos;
2. a **distrobox `dev`** para as ferramentas de terminal e de
   desenvolvimento;
3. **camadas do rpm-ostree** no host só para o que não roda num container:
   daemons, regras do udev, extensões do Nautilus e temas.

### A distrobox `dev`

O módulo `box_dev` cria a box com a imagem
`registry.fedoraproject.org/fedora-toolbox:<versão do host>`. A box é um
Fedora, então os módulos que rodam nela usam **o mesmo código do Fedora
Workstation** (dnf, `.repo` e chaves conferidas pelo fingerprint). O runner
manda cada comando para dentro dela com
`su - usuário -c 'distrobox enter --name dev -- sudo …'` (veja
[`internal/runner/box.go`](internal/runner/box.go)). Os downloads continuam
no host, e a box os enxerga pela raiz do host montada em `/run/host`.

- **Home própria** em `~/.local/share/distrobox/dev`, para a configuração da
  box não se misturar com a do host. Por isso o módulo `shell` instala o
  Zsh e o Oh My Zsh **nos dois lados** (a Nerd Font, só no host), e a ativação do
  mise vai só para o `.zshrc` da box.
- A pasta **Projetos** (ou Projects) é montada no mesmo caminho do host, com
  um link na home da box. Assim, o "Abrir com o VSCode" do Nautilus passa
  um caminho que existe lá dentro.
- O **`~/.ssh`** do host é montado **só para leitura** no `~/.ssh` da box.
  Por isso o ssh não consegue gravar o `known_hosts` lá dentro.
- O **VSCode** é exportado para o menu de apps do host e como o comando
  `code`, em `~/.local/bin` e com um link em `/usr/local/bin`
  (`distrobox-export`).
- O **podman** da box é o do host (`distrobox-host-exec`), então o
  `podman-compose` e os dev containers usam os mesmos containers.

### Camadas do host

Cada módulo declara os pacotes de que precisa no host. O módulo `camadas`
junta os dos módulos marcados e instala só os que faltam, numa transação
única: `rpm-ostree install --idempotent --apply-live`. O `--apply-live`
aplica os pacotes no sistema em uso, então os módulos seguintes já os
encontram. O `camadas` roda antes do `atualizacao`, porque o `--apply-live`
não funciona por cima de um deployment com base nova. No host, o
`c.install` só confere se o pacote está lá: se faltar, é erro. Ao terminar,
**reinicie** para entrar no sistema atualizado pelo `rpm-ostree upgrade`.

| ID | No Silverblue |
|----|---------------|
| `camadas` | (só no Silverblue) os pacotes do host, numa transação só |
| `atualizacao` / `limpeza` | `rpm-ostree upgrade` + `flatpak update` / `flatpak uninstall --unused`, `rpm-ostree cleanup -m` e `dnf clean all` na box |
| `box_dev` | (só no Silverblue) cria a distrobox `dev` (o `distrobox` entra pelas camadas) |
| `ferramentas`, `git_gcm`, `vscode`, `go`, `mise`, `node`, `php_sqlserver`, `rust`, `claude_code`, `deploy_dev` | na box, como no Fedora; o nome e o e-mail do `git_gcm` vão também para o Git do host |
| `shell` | Zsh e zoxide (camadas) e Oh My Zsh no host, e também na box; a Nerd Font só no host |
| `firefox_thunderbird` | o Firefox já vem na imagem; o Thunderbird pelo Flatpak |
| `chrome` / `bitwarden` | Flatpak (`com.google.Chrome` / `com.bitwarden.desktop`) |
| `openlogi` | o bundle `.flatpak` da release (SHA-256 conferido), com a regra do udev copiada para `/etc/udev/rules.d`; remove o Flatpak do Solaar |
| `openlogi_config` | a configuração vai para `~/.var/app/org.openlogi.OpenLogi/config/openlogi/` (o Flatpak não vê a home), e o app aberto é fechado antes (`flatpak kill`) |
| `gf75` | indisponível: não há Flatpak do GF75 |
| `podman` | (só no Silverblue, no lugar do `docker`) o da imagem, só com a configuração; na box, o `podman-compose` usando o Podman do host |
| `tailscale` | camada (o `.repo` oficial é gravado antes da transação) + Trayscale pelo Flatpak |
| `firewall`, `ovpn`, `temas_yaru`, `nautilus` | como no Fedora, com os pacotes nas camadas |
| `virt_manager` | QEMU/KVM e libvirt nas camadas; o virt-manager pelo Flatpak. Os grupos `libvirt` e `kvm` são copiados de `/usr/lib/group` para o `/etc/group` antes do `usermod` |
| `extensoes` | igual, com o `make` nas camadas (extensões instaladas do git) |
| `appimages` | igual, no host, com o FUSE 2 (`fuse-libs`) nas camadas |
| `mirrors`, `remover_libreoffice` | indisponíveis |
| `papel_parede`, `atalhos`, `menu_apps` | iguais |

O **Kinoite** (KDE) ainda não é suportado. As variantes do KDE já existem,
então ele deve entrar como a mesma família, com `Desktop=KDE`.

## No Linux Mint e no Zorin OS

Os dois usam o `apt` e os repositórios da base Ubuntu, então os módulos
funcionam como no Ubuntu da base (ex.: o Mint 22 e o Zorin OS 18 como o
Ubuntu 24.04, e o Mint 27 como o 26.04): o codinome, o repositório da Microsoft, o formato do
repositório da Mozilla e a origem do mise seguem a base. A TUI mostra, por
exemplo, `Linux Mint 22.2 (base Ubuntu 24.04, noble)`.

Nos dois:

| ID | No Mint e no Zorin |
|----|--------------------|
| `mirrors` | só os repositórios da base Ubuntu mudam (no Mint, em `/etc/apt/sources.list.d/official-package-repositories.list`, ou no `.sources`, em deb822, se o Mint 27 adotar esse formato); o do Mint ou do Zorin fica como está |
| `firefox_thunderbird` | também pelo repositório da Mozilla (prioridade 1000), no lugar dos `.deb` da distribuição; sem snaps, a remoção deles não faz nada |
| `mise` | com base anterior à 26.04, pelo repositório APT oficial (`mise.jdx.dev/deb`, chave conferida), já que o `extrepo` não reconhece a distribuição |
| `temas_yaru` | **indisponível**: o tema e os ícones da distribuição (Mint-Y, temas do Zorin) ficam como estão |

No **Zorin OS** (GNOME), o resto é igual ao Ubuntu; o `extensoes`
ativa a barra de tarefas e o AppIndicator que vêm com o Zorin no lugar da
dock e do AppIndicator do Ubuntu, sem baixar o Dash to Dock por cima da
barra (veja [Extensões do GNOME](#extensões-do-gnome)).

No **Linux Mint** (Cinnamon), os módulos do desktop têm uma variante do
Cinnamon, com os mesmos IDs, e há um só do Mint, o `ptyxis`:

| ID | No Mint |
|----|---------|
| `flatpaks` | só o Flathub e a lista de apps (o Mint já traz o Flatpak, e a loja dele mostra os Flatpaks); sem o GNOME Software com o plugin snap, que puxaria o snapd que o Mint bloqueia; sem o Gradia, já que a captura de tela no Cinnamon é do Flameshot |
| `papel_parede` | `org.cinnamon.desktop.background` |
| `atalhos` | **Atalhos do Cinnamon**: `Config/cinnamon/atalhos.dconf` carregado em `/org/cinnamon/`. Print e Shift+Super+S abrem o [Flameshot](https://flameshot.org/) (seleção de área com anotação, instalado pelo apt) na sessão X11; no Cinnamon, o portal ignora o modo interativo do Gradia e devolve a tela inteira. Na sessão Wayland, onde o Flameshot não é garantido, o Print faz a captura padrão do Cinnamon e o Shift+Super+S captura uma área com ela (`cinnamon-screenshot` no Mint 27, `gnome-screenshot` antes); a sessão é conferida a cada captura. Shift+Print e Alt+Print continuam com o Cinnamon; Super+L bloqueia a tela, além do Ctrl+Alt+L padrão, e o Looking Glass, que usava o Super+L, fica só no Alt+F2 → `lg` |
| `nautilus` | **Nemo**: ações do Nemo (`~/.local/share/nemo/actions`) "Abrir com o VSCode" (na seleção ou no fundo da pasta) e "Copiar caminho", e a pasta Projetos |
| `ptyxis` | (só no Mint, com base 26.04 ou mais recente: o Mint 27) instala o [Ptyxis](https://gitlab.gnome.org/chergert/ptyxis) pelo apt e o põe como terminal padrão do Cinnamon (`org.cinnamon.desktop.default-applications.terminal`), no lugar do Velocitty, que continua instalado: o "Abrir no terminal" do Nemo abre a pasta no Ptyxis, e o Ctrl+Alt+T também passa a abri-lo. O `x-terminal-emulator` do sistema não muda. Só vem marcado no perfil `completo`. Para desfazer: `gsettings reset-recursively org.cinnamon.desktop.default-applications.terminal` |
| `menu_apps` | os **favoritos do menu** (`org.cinnamon favorite-apps`) ficam com os apps de programação, em ordem alfabética do nome: os que no GNOME iriam para a pasta `[Development]` de `pastas.txt` (mesmas categorias). Os **apps fixados na barra de tarefas** do painel (`pinned-apps` do applet `grouped-window-list`, em `~/.config/cinnamon/spices/`; os Flatpaks levam o sufixo `:flatpak`) vêm de `favoritos.txt`, com as alternativas do Mint. A barra é recarregada na hora se a sessão estiver aberta; sem a configuração dela, criada no primeiro login no Cinnamon, ela fica como está. O menu do Cinnamon não tem pastas |
| `extensoes` | **Applets do Cinnamon**, no lugar das extensões de lock keys e do GSConnect: o `kdeconnect` (apt) e os applets da [Cinnamon Spices](https://cinnamon-spices.linuxmint.com/) `betterlock` (Caps Lock e Num Lock no painel; só funciona na sessão X11) e `kdecapplet@joejoetv` (dispositivos do KDE Connect), baixados do repositório oficial no commit fixado em `pins.go` e colocados no painel à esquerda do applet de teclado (sem duplicar). Também adiciona ao Nemo a ação "Enviar pelo KDE Connect" (com o `zenity` ou o `xenity`) e, se o ufw estiver ativo, libera as portas 1714 a 1764 (TCP e UDP) do KDE Connect |

## No CachyOS

O CachyOS é da família Arch: os módulos usam o `pacman` (`-S --needed
--noconfirm`) e os repositórios oficiais (do Arch e do CachyOS). O que só
existe no **AUR** — o Google Chrome (`google-chrome`), o VSCode da Microsoft
(`visual-studio-code-bin`) e, no `php_sqlserver`, o `msodbcsql`, o
`mssql-tools` e o `php-sqlsrv` — é compilado pelo `makepkg`, sem dar ao
usuário nenhum poder de root:

1. o PKGBUILD é clonado **como o usuário alvo**, no commit fixado em
   [`pins.go`](internal/pins/pins.go). Quando o PKGBUILD muda, o workflow
   `pins.yml` abre um PR com o link do diff no AUR: esse PR é a revisão do
   PKGBUILD, que roda nas instalações;
2. as dependências do `.SRCINFO` que faltarem entram como root, dos
   repositórios oficiais (`pacman -S --needed --asdeps`);
3. o `makepkg` compila como o usuário (ele não roda como root), numa pasta
   que só ele acessa;
4. o pacote gerado é copiado para o diretório de trabalho do root (sem
   seguir links) e instalado de lá com o `pacman -U`.

Se o pacote já estiver instalado na versão do commit fixado, nada é
compilado. As versões anteriores liberavam o `pacman` sem senha num
`/etc/sudoers.d/90-post-install-aur` durante o `paru`; se uma execução
delas morreu no meio, o arquivo é removido no início da execução seguinte,
em qualquer distribuição.

O padrão do CachyOS é o fish; o módulo `shell` troca para o Zsh como nas
outras distribuições, e os scripts como o usuário rodam sempre no bash (veja
`c.AsUser` em [Adicionando ou editando um módulo](#adicionando-ou-editando-um-módulo)).
O tema do CachyOS não muda.

| ID | No CachyOS |
|----|------------|
| `mirrors` | `cachyos-rate-mirrors`, que mede e reordena os mirrors do Arch e do CachyOS |
| `atualizacao` / `limpeza` | `pacman -Syu` / remove os órfãos (`pacman -Qdtq`, se houver) e `pacman -Sc` |
| `ferramentas` | `github-cli`, `gitea-cli` (o `gt`), `nmap`, `python-pipx`, `ffmpeg`, `btop` e `fuse2`, todos dos repositórios oficiais; remove o pacote `tea`, que saiu dos repositórios |
| `firefox_thunderbird` / `bitwarden` / `go` / `mise` / `tailscale` | pacotes dos repositórios oficiais (o Trayscale continua pelo Flatpak) |
| `docker` | `docker`, `docker-buildx` e `docker-compose`, dos repositórios oficiais; remove antes o `podman-docker`, se instalado (veja [Docker](#docker)) |
| `openlogi` | o `.pkg.tar.zst` da release (SHA-256 conferido) pelo `pacman -U`, sem compilar o PKGBUILD do AUR; remove o `solaar` |
| `gf75` | indisponível: não há pacote do GF75 para o Arch |
| `chrome` / `vscode` | AUR (`google-chrome`, `visual-studio-code-bin`) |
| `remover_libreoffice` | `pacman -Rns`, só se houver algum pacote `libreoffice*` |
| `flatpaks` | só o Flatpak, o Flathub e a lista de apps (o Discover e o GNOME Software já mostram os Flatpaks) |
| `git_gcm` | o `.tar.gz` da release, como no Fedora |
| `php_sqlserver` | PHP e Composer dos repositórios; `msodbcsql`, `mssql-tools` e `php-sqlsrv` do AUR; as extensões entram em `/etc/php/conf.d` só se o PHP ainda não as carregar |
| `rust` | dependências de compilação do Arch (`base-devel`...) |
| `firewall` | `ufw` + `gufw` (não ativa nem cria regras) |
| `ovpn` | `networkmanager-openvpn` |
| `virt_manager` | `virt-manager`, `qemu-desktop`, `libvirt` e `dnsmasq`, com o `libvirtd` |
| `temas_yaru` | no GNOME, **só os botões** de minimizar e maximizar, se ainda não estiverem; no KDE, **indisponível** |

No **GNOME**, os outros módulos do desktop (papel de parede, extensões,
atalhos, Nautilus, favoritos e pastas) funcionam como no Fedora. No **KDE
Plasma**, eles têm a variante do KDE (veja [No KDE Plasma](#no-kde-plasma)).

## No Arch Linux

Só com GNOME, por enquanto. Os módulos são os [do CachyOS](#no-cachyos), com
os mesmos IDs, menos o que muda abaixo. A origem de cada programa, em ordem de
prioridade:

1. os aplicativos gráficos da lista de `internal/config/flatpaks.go`, pelo
   **Flatpak** (Flathub e, no caso do Sonora, o repositório do projeto);
2. as ferramentas de sistema e o que precisa de integração nativa
   (Bitwarden, Firefox, Docker...), pelos **repositórios oficiais**;
3. o que só existe no AUR, pelo binário do
   **[Chaotic-AUR](https://aur.chaotic.cx)**, se houver;
4. o resto, compilado do **AUR** no commit fixado, como no CachyOS.

| ID | No Arch |
|----|---------|
| `mirrors` | `reflector`: entre os 20 mirrors HTTPS sincronizados por último (nas últimas 12 horas), ordena pela velocidade. Como ela é medida na hora, a ordem pode mudar de uma execução para outra |
| `chaotic_aur` | configura o Chaotic-AUR (só existe no Arch; veja abaixo) |
| `paru` | instala o `paru` pelo Chaotic-AUR, para uso do usuário (só existe no Arch). O post-install não o executa nem cria regra no sudoers |
| `chrome` / `vscode` | Chaotic-AUR (`google-chrome`, `visual-studio-code-bin`) |
| `php_sqlserver` | como no CachyOS: o `msodbcsql`, o `mssql-tools` e o `php-sqlsrv` não estão no Chaotic-AUR e são compilados do AUR |
| `node` | instala antes a `libatomic`, que o binário do Node usa e que no Arch é um pacote à parte |
| `nautilus` | `nautilus-python`, o nome atual do `python-nautilus` |
| `temas_yaru` | só os botões de minimizar e maximizar |

O `chaotic_aur` roda logo depois da atualização, e o `paru`, o `chrome` e o
`vscode` dependem dele (marcar um deles o marca junto). Ele segue as
[instruções oficiais](https://aur.chaotic.cx/docs):

1. baixa a chave primária, confere o fingerprint inteiro (fixado em
   `internal/comum/repo/fingerprints.go`) e só então a assina no chaveiro do
   pacman;
2. instala o `chaotic-keyring` e o `chaotic-mirrorlist` pela URL, com a
   assinatura exigida pelo pacman;
3. acrescenta a seção `[chaotic-aur]` no fim do `/etc/pacman.conf` (com
   [backup](#backups)), sem mexer no resto: os repositórios oficiais têm
   prioridade;
4. sincroniza com o `pacman -Syu`, nunca só com o `-Sy`.

Já configurado, ele não altera nada. Os pacotes do Chaotic-AUR são compilados
por terceiros: para não usá-lo, `--skip chaotic_aur,paru,chrome,vscode`.

## No KDE Plasma

No Kubuntu, no CachyOS com KDE e no Fedora KDE, os módulos do desktop têm
uma variante do KDE, com os mesmos IDs (e o tema da distribuição não muda):

| ID | No KDE |
|----|--------|
| `papel_parede` | `plasma-apply-wallpaperimage` (precisa da sessão do Plasma aberta), e a mesma imagem na tela de bloqueio e na tela de login (Plasma Login ou SDDM; veja [Papel de parede](#papel-de-parede)) |
| `atalhos` | **Atalhos do KDE**: o Print continua com o Spectacle; Meta+Shift+S captura uma região (junto do padrão Meta+Shift+Print) e Meta+Shift+R grava uma região, no `kglobalshortcutsrc`, e o volume muda de 2 em 2% (`VolumeStep` no `plasmaparc`, como o `volume-step` do GNOME); Meta+. abre o seletor de emojis (`plasma-emojier`) e as bordas da tela ficam desativadas (o canto superior esquerdo deixa de abrir a Visão geral: `BorderActivate=9` no `kwinrc`); valem a partir do próximo login |
| `nautilus` | **Dolphin**: service menus (`~/.local/share/kio/servicemenus`) "Abrir com o VSCode" e "Copiar caminho", e a pasta Projetos (diretório XDG) |
| `menu_apps` | **Painéis do Plasma**: troca os painéis da máquina pelos de `Config/kde/painel.appletsrc` e `Config/kde/painel.plasmashellrc`, exatamente como na máquina de referência (veja abaixo) |
| `extensoes` | **indisponível**: as extensões do GNOME não rodam no Plasma |

No Kubuntu, o que muda fora do desktop: o `flatpaks` instala o backend de
Flatpak do Discover (`plasma-discover-backend-flatpak`) no lugar do GNOME
Software, o `firewall` usa o `plasma-firewall` (das Configurações do
Plasma, que usa o ufw) no lugar do gufw, o `ovpn` só instala o
`network-manager-openvpn` (o `plasma-nm` já traz o diálogo do OpenVPN) e
o Spectacle é o pacote `kde-spectacle`.

### Painéis do Plasma

O modelo guarda todas as seções dos painéis da máquina de referência, sem
mudar nada: os widgets e a ordem deles, os apps fixados, a bandeja do
sistema (o que fica visível e o que fica no menu expandido), a configuração
de cada widget e as views (espessura, flutuante...). São dois painéis
iguais, um por monitor: o do segundo monitor aparece quando ele for
conectado, mesmo que não esteja na hora da instalação (o scripting do
`plasmashell` não cria painel em monitor ausente, por isso os arquivos são
gravados direto). O módulo para o `plasmashell`, tira os painéis atuais (e
as views deles) do `~/.config/plasma-org.kde.plasma.desktop-appletsrc` e do
`~/.config/plasmashellrc`, acrescenta os do modelo (a área de trabalho e o
papel de parede ficam) e o inicia de novo, se a sessão estiver aberta (senão,
os painéis aparecem no próximo login). Se algum ID do modelo já estiver em
uso na máquina, os IDs do modelo são renumerados.

Para atualizar o modelo, configure os painéis no Plasma e rode, da raiz do
repositório, `scripts/exportar-painel-kde.sh`.

## Módulos

Os módulos ficam em grupos, mostrados nessa ordem na TUI e no `--list`, e
rodam de cima para baixo. Cada um é autocontido: configura o próprio
repositório, se precisar, e instala o que usa, então pode ser marcado ou
desmarcado sozinho.

| Grupo | ID | O que faz |
|-------|----|-----------|
| Sistema | `mirrors` | aponta o APT para o mirror do Ubuntu mais rápido medido na rede entre os que estão em dia, preferindo os que atendem por HTTPS, inclusive quando o atual é um mirror escolhido à mão (veja [Mirrors do Ubuntu](#mirrors-do-ubuntu)); o `security.ubuntu.com` fica (as atualizações de segurança saem dele primeiro) e, sem nenhum mirror respondendo, os repositórios ficam como estão |
| | `camadas` | (só no Silverblue) os pacotes do host, numa transação só do rpm-ostree |
| | `atualizacao` | `apt-get update` + `apt-get upgrade --with-new-pkgs` |
| | `box_dev` | (só no Silverblue) cria a distrobox de desenvolvimento |
| | `chaotic_aur` | (só no Arch Linux) repositório Chaotic-AUR, com a chave conferida pelo fingerprint |
| | `cedilha` | faz `'` + `c` virar `ç` no layout US Internacional: com o sistema em inglês, sai `ć`. Copia `Config/comum/XCompose` para o `~/.XCompose`, com backup datado do anterior, e vale a partir do próximo login. Não muda o layout do teclado; quem digita `ć` pode usar `--skip cedilha` |
| Terminal | `ferramentas` | git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI, pela última release em gitea.com/gitea/cli, conferindo o SHA-256), nmap, pipx, ffmpeg, bashtop, FUSE 2. Remove o `/usr/local/bin/tea` instalado por versões anteriores (o tea foi arquivado e substituído pelo gt, que não lê os logins dele: rode `gt auth login`) |
| | `paru` | (só no Arch Linux) o AUR helper `paru`, para uso do usuário |
| | `shell` | Zsh como shell padrão, com o Oh My Zsh e os plugins zsh-autosuggestions e zsh-syntax-highlighting (commits fixados), o zoxide (pacote da distro), o tema e os aliases de `Config/comum/zsh/` no custom do Oh My Zsh e a FiraCode Nerd Font (última release, SHA-256 conferido) para os ícones do `ls`. Um `~/.zshrc` que não carrega o Oh My Zsh vai para `~/.zshrc.pre-oh-my-zsh` e é recriado a partir do template dele; depois, o módulo garante os plugins, o tema e o `~/.local/bin` no PATH, com backup datado do anterior |
| Aplicativos | `firefox_thunderbird` | `.deb` da Mozilla no lugar dos snaps |
| | `chrome` | Google Chrome |
| | `bitwarden` | Bitwarden desktop nativo |
| | `remover_libreoffice` | remove o LibreOffice nativo (vem como Flatpak) |
| | `flatpaks` | Flathub, GNOME Software com Flatpak e a lista de apps (Postman, Obsidian, OBS Studio, Telegram, LibreOffice, Gear Lever...; veja [`flatpaks.go`](internal/config/flatpaks.go)). O [Sonora](https://github.com/sonorahq/sonora), player de música que não está no Flathub, é instalado só para o usuário (`flatpak install --user`), pelo `.flatpakref` do projeto. O Discord já vem com o Rich Presence funcionando para os programas de fora do Flatpak: um link do socket dele no caminho padrão (`$XDG_RUNTIME_DIR/discord-ipc-0`), recriado a cada login por `~/.config/user-tmpfiles.d/discord-rpc.conf` ([wiki do pacote](https://github.com/flathub/com.discordapp.Discord/wiki/Rich-Precense-%28discord-rpc%29)). O Spotify e o Vesktop de versões anteriores não são removidos |
| | `flatpaks_jogos` | Steam, Heroic, ProtonPlus, PrismLauncher |
| | `appimages` | ArtCraft Launcher (AppImage da última release), no padrão do [Gear Lever](https://flathub.org/apps/it.mijorus.gearlever), que o gerencia, e no menu de apps (veja [AppImages](#appimages)) |
| | `openlogi` | OpenLogi (`.deb` da última release, no lugar do Solaar, que é removido junto da PPA), regra UDEV e agente iniciando com a sessão |
| | `openlogi_config` | troca `~/.config/openlogi/config.toml` pelo de `Config/comum/openlogi/config.toml` (botões, roda lateral e anel de ações do mouse do autor, pelo número de série), com backup datado do anterior; o agente para durante a cópia, para não regravar a configuração que tem em memória. Igual, não mexe em nada |
| | `gf75` | [GF75](https://github.com/vinicgobbi/gf75) (`.deb` da última release, SHA-256 conferido), que controla a iluminação do teclado Epomaker x Aula F75, com a regra UDEV. Depois de instalar, reconecte o cabo do teclado. Só aparece em x86_64, no Ubuntu 24.04 ou mais recente (e no Mint e no Zorin com essa base) e no Fedora |
| Desenvolvimento | `git_gcm` | Git Credential Manager, com o chaveiro do GNOME, e o nome e o e-mail dos seus commits (`user.name` e `user.email` globais), perguntados antes da execução |
| | `docker` | Docker Engine, Buildx e Compose v2 (`docker compose`) pelo repositório oficial; usuário no grupo `docker` (veja [Docker](#docker)). No Silverblue, o módulo é o `podman` |
| | `vscode` | VSCode (repositório da Microsoft) |
| | `go` | Go (`golang`) |
| | `mise` | mise (extrepo ou PPA oficial), ativado no `.zshrc`/`.bashrc` |
| | `node` | Node LTS + pnpm pelo mise |
| | `php_sqlserver` | PHP, Composer, msodbcsql18/mssql-tools18 e sqlsrv/pdo_sqlsrv |
| | `rust` | Rust stable pelo mise; eza, topgrade, cargo-update |
| | `claude_code` | Claude Code pelo repositório apt assinado da Anthropic (chave conferida pelo fingerprint; no Fedora e na box do Silverblue, o dnf; no CachyOS e no Arch, que não têm repositório oficial, o instalador `install.sh`, com aviso), com a configuração de `Claude/` copiada para `~/.claude`. Quem já tem o instalador nativo em `~/.local/bin/claude` fica com ele |
| | `deploy_dev` | deploy-dev |
| Rede e virtualização | `tailscale` | Tailscale (repositório oficial) + Trayscale |
| | `firewall` | ufw + gufw (no Kubuntu, plasma-firewall; não ativa o firewall) |
| | `ovpn` | importa os `.ovpn` de `OVPN/` no NetworkManager |
| | `virt_manager` | QEMU/KVM, libvirt e virt-manager |
| Desktop e aparência | `temas_yaru` | temas e ícones Yaru, sincronizados com os apps Flatpak |
| | `papel_parede` | aplica o papel de parede escolhido |
| | `extensoes` | extensões de `Config/gnome/extensoes.txt` e as preferências delas |
| | `atalhos` | atalhos de `Config/gnome/atalhos.dconf` |
| | `nautilus` | "Abrir com o VSCode", "Copiar caminho" e a pasta Projetos |
| | `ptyxis` | (só no Linux Mint 27) Ptyxis como terminal padrão do Cinnamon e do Nemo |
| | `menu_apps` | favoritos e pastas do menu de apps |
| Finalização | `limpeza` | `apt-get autoremove` + `apt-get clean` |

O `shell` roda antes do `mise` porque o instalador do Oh My Zsh troca o
`~/.zshrc`, e o `mise` acrescenta a ativação nele. Desmarcado o `shell`, ele
escreve só nos arquivos que existirem (`.zshrc`/`.bashrc`). `node` e `rust`
dependem do `mise` e o marcam junto.

Os IDs `atalhos`, `menu_apps` e `extensoes` se chamavam `atalhos_gnome`,
`apps_gnome` e `extensoes_gnome` (o grupo, "GNOME e aparência"), de quando só
havia o GNOME. Os nomes antigos continuam valendo em `--modules` e
`--skip`, com um aviso.

Se outro programa estiver usando o gerenciador de pacotes (a atualização
automática, logo depois da instalação do sistema, a loja de aplicativos ou
outro terminal), o post-install avisa quem é e espera a liberação antes de
rodar a etapa, em qualquer distribuição: o apt e o dpkg, o dnf e o rpm, o
pacman e o rpm-ostree. A espera vai até 30 minutos, e o Ctrl+C cancela. Se
a etapa falhar porque a trava foi tomada no meio do caminho, ela roda de
novo depois da liberação. No pacman, um `db.lck` sem nenhum programa
rodando sobrou de uma execução interrompida: aí não adianta esperar, e o
aviso diz como apagá-lo.

No Ubuntu e derivados, o `apt-get update` também tenta de novo, até 6
vezes, com 1 minuto entre elas, quando um espelho está no meio da
sincronização ("Mirror sync in progress?"). Numa atualização, o arquivo de
configuração que você alterou é mantido sem pergunta (`--force-confold`).

### Perfis

Sem `--modules`, os módulos marcados são os do perfil (`--perfil`):

| Perfil | Marca |
|--------|-------|
| `essencial` (padrão) | Sistema, Terminal, Aplicativos, Desktop e aparência e Finalização |
| `dev` | o essencial mais o Desenvolvimento |
| `completo` | tudo, inclusive Rede e virtualização e os módulos com ⚠ |

Os módulos com ⚠ removem algo, trocam uma configuração do usuário ou
instalam algo pessoal do autor, e só vêm marcados no `completo`:
`remover_libreoffice`, `flatpaks_jogos`, `shell` (o tema e os aliases do autor no `~/.zshrc`),
`deploy_dev` e `menu_apps` (substitui os favoritos e as pastas do menu; no
KDE, os painéis), além do `openlogi_config` (a configuração do mouse do autor)
e do `gf75` (só serve ao teclado Epomaker x Aula F75, e a regra do udev deixa os
programas do usuário lerem parte da digitação) e, no Mint, do `ptyxis` (troca o
terminal padrão). Na TUI, eles aparecem com ⚠, e a confirmação lista os que
estiverem marcados, com o motivo. Qualquer um pode ser marcado à mão ou
pelo `--modules`.

## Mirrors do Ubuntu

No Ubuntu, no Kubuntu, no Mint e no Zorin, o módulo `mirrors` escolhe o
mirror dos repositórios da base Ubuntu assim:

1. **O mirror atual** é lido pela suíte (`resolute`, `resolute-updates`,
   `resolute-backports`...), e não pelo endereço. Assim também entra um
   mirror escolhido à mão ou numa execução anterior. O `security.ubuntu.com`,
   o `ubuntu-ports` e os repositórios do Mint ficam como estão.
2. **Os candidatos** são o mirror do GeoIP da Canonical, os mirrors do país
   do IP público (pela página de mirrors do Launchpad), uma amostra global do
   Launchpad, o mirror atual e o `archive.ubuntu.com`. Cada um é testado por
   HTTP e por HTTPS.
3. **A medição** baixa de cada candidato o `Release` da suíte `-updates` e
   guarda o tempo e a data dele (`Date:`). O `Release` da suíte base não
   serve: ele é de quando a versão saiu e não muda mais.
4. **Os mirrors desatualizados saem**:
   - quem está há mais de 24 horas sem uma publicação do Ubuntu. O atraso
     conta de quando saiu a publicação mais antiga que falta no mirror, e
     não da diferença de data para o mais atualizado: o Ubuntu publica em
     intervalos irregulares, e um mirror que só não tem a publicação de uma
     hora atrás não está "um dia atrasado";
   - quem está mais de 7 dias atrás do mais atualizado, de qualquer forma;
   - quem o prober do Launchpad marca com um dia ou mais de atraso. Ele é só
     uma segunda opinião: chega a marcar como em dia mirrors parados há
     meses.
5. **O escolhido** é o mais rápido entre os que sobram por HTTPS ou, sem
   nenhum por HTTPS, o mais rápido por HTTP. Se for o atual, nada muda.

Antes de trocar, o arquivo de fontes anterior é copiado para
`/var/backups/post-install/<data>/` (o caminho sai no log). Para voltar ao
mirror antigo, copie-o de volta e rode `sudo apt update`.

## Docker

O módulo `docker` instala o Docker Engine, o Buildx e o Compose v2, inicia o
serviço e põe o usuário no grupo `docker`. **Saia da sessão e entre de novo**
para usar o `docker` sem `sudo`.

- **Repositório:** o oficial do Docker no apt e no dnf (no Mint e no Zorin,
  com o codinome da base Ubuntu) e os da distribuição no CachyOS e no Arch.
- **Pacotes conflitantes:** antes, ele remove só os que estiverem
  instalados: os da lista da documentação do
  [Ubuntu](https://docs.docker.com/engine/install/ubuntu/) e do
  [Fedora](https://docs.docker.com/engine/install/fedora/) e os que ela não
  cita, mas impedem a instalação (o Moby do Fedora e o `podman-docker`). O
  `/var/lib/docker` e o `/var/lib/containerd` não são apagados.
- **No Arch e no CachyOS**, se o kernel tiver sido atualizado sem reiniciar,
  o Docker pode não iniciar. O módulo avisa, e ele inicia no próximo boot.

O módulo entrou no lugar do `podman`, que só continua no
[Silverblue](#no-fedora-silverblue). Quem já usa o Podman não perde nada: o
pacote, os containers, as imagens e a configuração ficam. Nas outras
distribuições, `--modules podman` só mostra um aviso e não instala o Docker no
lugar, e `--skip podman` pula o `docker`.

Dois riscos para conhecer:

- **O grupo `docker` equivale a acesso root.** Quem está nele consegue montar
  `/` num container e alterar qualquer arquivo da máquina, sem senha.
- **As portas publicadas ignoram o firewall.** O Docker cria as próprias
  regras, e uma porta aberta com `-p 8080:80` (ou `ports:` no Compose) fica
  acessível pela rede mesmo que o ufw ou o firewalld a bloqueie. Para usá-la
  só na própria máquina, publique em `127.0.0.1`: `-p 127.0.0.1:8080:80`.
  Veja a [documentação](https://docs.docker.com/engine/network/packet-filtering-firewalls/).

## mise (Node, pnpm, Rust)

O módulo `mise` instala o [mise](https://mise.jdx.dev) pelo repositório
oficial, como indica a documentação dele: pelo `extrepo` no Ubuntu 22.04 e
24.04 e pela PPA `jdxcode/mise` do 26.04 em diante. A linha
`eval "$(mise activate zsh)"` (ou `bash`) vai para o `~/.zshrc` e o
`~/.bashrc`.

As ferramentas ficam como globais do usuário em `~/.config/mise/config.toml`
(`mise use -g`): `node@lts` e `pnpm@latest` (módulo `node`) e `rust@stable`
(módulo `rust`). Para atualizar, use
`mise upgrade`. Para fixar outra versão num projeto, use `mise use node@22`
dentro dele, o que grava um `mise.toml` no projeto.

Ao rodar de novo numa máquina configurada por uma versão anterior, o módulo
`node` tira dos rc as linhas do fnm que o post-install tinha escrito. A pasta
`~/.local/share/fnm` fica como está e pode ser apagada à mão.

O módulo `ruby` (Ruby, Bundler e Jekyll) foi removido. Numa máquina em que ele
já rodou, o Ruby continua no mise: `mise unuse -g ruby` o tira da
configuração global e apaga a instalação, e o `~/.default-gems` e o
`~/.bundle/config` podem ser apagados à mão. As linhas do `GEM_HOME` que
versões bem antigas escreviam nos rc também ficam e podem ser apagadas à mão.

## Como usar

### Pacote da release

Cada release publica um pacote com o binário e a estrutura de pastas pronta:

```
post-install-linux-amd64.tar.gz
└── post-install/
    ├── post-install      # binário
    ├── OVPN/README.md    # coloque aqui os .ovpn a importar
    ├── Claude/README.md  # coloque aqui o CLAUDE.md (e o resto do ~/.claude)
    ├── Wallpapers/       # papéis de parede oferecidos na TUI
    ├── Config/           # configuração dos desktops (veja abaixo)
    │   ├── comum/        #   favoritos.txt e pastas.txt (menu de apps do GNOME e do Cinnamon), zsh/ (aliases e tema do Oh My Zsh) e XCompose (cedilha)
    │   ├── gnome/        #   atalhos.dconf, extensoes.txt e extensoes.dconf
    │   ├── cinnamon/     #   atalhos.dconf
    │   └── kde/          #   painel.appletsrc e painel.plasmashellrc (modelo do painel)
    ├── logs/             # logs de cada execução
    └── README.md
```

```bash
tar -xzf post-install-linux-amd64.tar.gz
cp ~/meus-perfis/*.ovpn post-install/OVPN/   # opcional
cp ~/.claude/CLAUDE.md post-install/Claude/   # opcional
sudo ./post-install/post-install
```

Até a 4.0.0, esses arquivos ficavam todos na pasta `GNOME/`. Quem atualiza
a partir de uma dessas versões recebe o binário novo, mas não a `Config/`:
as versões antigas só atualizam a `GNOME/` e a `Wallpapers/`. Até a
próxima atualização, feita pelo binário novo, o post-install lê os arquivos
da `GNOME/`, com um aviso; quando a `Config/` chega, ele apaga da `GNOME/`
os arquivos que o pacote punha lá (um arquivo seu fica, com a pasta).

Por padrão o binário procura `OVPN/`, `Claude/` e `Wallpapers/` e grava em `logs/`
**ao lado dele mesmo**, então funciona a partir de qualquer diretório. A release também
traz o binário solto (`post-install-linux-amd64`) e um `.sha256` para cada
arquivo. Só `amd64` é suportado.

### Verificando o download

O `.sha256` só prova que o arquivo chegou inteiro (ele vem da mesma release).
Para provar que o binário foi compilado pela action deste repositório, a
partir do código da tag, cada release tem um **atestado de proveniência**
(Sigstore), verificável com o [GitHub CLI](https://cli.github.com/):

```bash
sha256sum -c post-install-linux-amd64.tar.gz.sha256
gh attestation verify post-install-linux-amd64.tar.gz --repo vinicgobbi/post-install
```

Releases anteriores a essa mudança não têm atestado.

### Fluxo da TUI

1. Mostra o sistema detectado (distribuição e versão). Se houver uma versão mais
   nova do post-install, a primeira tela oferece atualizar agora ou ignorar (veja [Atualização](#atualização)).
2. Pergunta para qual usuário do sistema configurar o ambiente. O usuário
   que executou o `sudo` é detectado (`SUDO_USER`, `PKEXEC_UID` ou `logname`,
   nunca `root`) e vem como primeira opção; a segunda, "Outro usuário…", abre
   um campo para digitar o nome. Sem usuário detectado, o campo aparece direto.
   O nome é validado (inclusive contas de domínio). No modo texto, a pergunta
   é `Configurar o ambiente para o usuário 'fulano'? [S/n]`.
3. Checklist com todos os módulos, com os do perfil (`--perfil`, padrão
   `essencial`; veja [Perfis](#perfis)) já marcados:
   - `↑`/`↓` (ou `j`/`k`) — mover · `espaço` — marcar/desmarcar · `a` — todos
   - os módulos aparecem agrupados (veja [Módulos](#módulos)); o painel
     abaixo mostra a descrição do módulo e as dependências
   - marcar um módulo marca as dependências dele; desmarcar uma dependência
     desmarca quem depende dela (com aviso na tela)
   - ao confirmar o checklist (`enter`), as telas 4 a 6 seguem o que ficou
     marcado nele; voltar da confirmação (`esc`) e confirmar de novo as
     recalcula
4. Se o módulo `git_gcm` estiver marcado no checklist, pergunta o nome e o
   e-mail dos commits, já preenchidos com os da configuração global do Git
   do usuário, se houver. Com os dois vazios, a configuração não é alterada.
   A tela é pulada com `--git-name` e `--git-email`.
5. Se o módulo `papel_parede` estiver marcado no checklist, pergunta qual
   papel de parede aplicar, entre as imagens de `Wallpapers/` (com resolução
   e tamanho), ou "Não alterar", que desmarca o módulo. A tela é pulada se a
   pasta estiver vazia ou se vier `--wallpaper`.
6. Se o módulo `extensoes` estiver marcado no checklist e alguma extensão do
   GNOME de `Config/gnome/extensoes.txt` não tiver versão compatível com o
   GNOME Shell da máquina, lista essas extensões (desmarcadas) para instalar
   mesmo assim, se quiser — veja [Extensões do GNOME](#extensões-do-gnome). A
   verificação só roda nesse momento, e a tela é pulada com `--force-extensions`.
7. Confirmação com a lista do que vai rodar, já com as respostas aplicadas (e a identidade do Git, o papel de parede, as extensões forçadas
   e, com o motivo, os módulos marcados com ⚠).
8. Execução: barra de progresso, status de cada módulo (✓ ok, ! com avisos,
   ✗ falhou, ⤼ pulado) e a saída ao vivo dos comandos (`↑`/`↓`/`pgup`/`pgdn`
   para rolar, `G` para voltar a seguir). `Ctrl+C` pede confirmação e então
   interrompe o comando em andamento. Um `SIGTERM`, `SIGINT` ou `SIGHUP`
   (terminal fechado) cancela do mesmo jeito, sem confirmação: o programa
   espera o comando atual encerrar e os passos de limpeza (ex.: voltar o
   plasmashell) antes de sair, para não deixar processos órfãos.
9. Resumo final com tempo de cada módulo e o caminho dos logs (o resumo
   também fica impresso no terminal depois que a TUI fecha).

Se um módulo falha, os seguintes continuam rodando — exceto os que dependem
dele, que são pulados. Use `--fail-fast` para parar tudo no primeiro erro.

### Flags

| Flag | Descrição |
|------|-----------|
| `--user NOME` | usuário alvo (pula a pergunta) |
| `--modules a,b` | seleciona só esses módulos (IDs de `--list`); os que não existem no sistema são ignorados com um aviso |
| `--skip a,b` | desmarca esses módulos |
| `--perfil NOME` | módulos marcados: `essencial` (padrão), `dev` ou `completo` (veja [Perfis](#perfis)); `--modules` o ignora |
| `--dry-run` | simula: lista comandos/arquivos sem alterar nada (não exige root) |
| `--no-tui` | saída em texto simples |
| `--yes` | não pede confirmação (modo texto) |
| `--fail-fast` | para no primeiro módulo que falhar |
| `--list` | lista os módulos e sai |
| `--force-extensions a,b` | extensões do GNOME sem versão compatível a instalar mesmo assim (ou `none`); sem ela, pergunta |
| `--wallpaper NOME` | papel de parede a aplicar (nome do arquivo, ou `none` para não alterar); sem ela, a TUI pergunta |
| `--git-name NOME` / `--git-email EMAIL` | nome e e-mail dos commits que o `git_gcm` grava no Git do usuário (os dois juntos); sem elas, pergunta. Sem terminal, a configuração atual fica como está |
| `--ovpn-dir` / `--claude-dir` / `--wallpapers-dir` / `--config-dir` / `--log-dir` | pastas de `.ovpn`, configuração do Claude Code, papéis de parede, configuração dos desktops e logs (padrão: `OVPN/`, `Claude/`, `Wallpapers/`, `Config/` e `logs/` ao lado do binário). `--gnome-dir` é o nome antigo de `--config-dir` e continua valendo; uma pasta no formato antigo, com os arquivos soltos, também |
| `--no-update-check` | não verifica se há versão nova do post-install |
| `--allow-untested-version` | segue, sem perguntar, numa versão da distribuição mais nova que as testadas (por sua conta e risco) |
| `--version` | mostra a versão |

Sem terminal interativo (pipe, CI), o programa usa o modo texto
automaticamente e roda os módulos do perfil (menos os de `--skip`); nesse caso
`--user` é obrigatório.

Antes de começar, o programa confere o espaço livre em `/`, `/var` e
`/home` (no Silverblue, `/sysroot` no lugar do `/`) e a rede. Com menos de
5 GiB livres ou sem resposta do github.com, ele avisa; com menos de 1 GiB,
não começa, porque um disco cheio no meio do dpkg deixa pacotes pela metade
(no `--dry-run`, só avisa).

A TUI precisa de um terminal de pelo menos 80×24; num menor, ela mostra só
um aviso até a janela crescer (uma execução em andamento continua). Com a
variável `NO_COLOR` definida ([no-color.org](https://no-color.org)), nem a
TUI nem o modo texto usam cores.

Se algum módulo falhar, o resumo final mostra o comando que roda de novo só
o que falhou, foi pulado ou cancelado, com as mesmas opções.

## Atualização

Ao iniciar, o post-install consulta a última release no GitHub (com prazo de
5 s; sem rede, só avisa e segue). Se houver uma versão mais nova:

- **TUI** — a primeira tela oferece *Atualizar agora* ou *Ignorar e continuar*;
- **modo texto** — pergunta `Atualizar agora? [S/n]`;
- **`--dry-run`, `--yes` ou sem terminal** — só avisa, sem atualizar.

Atualizar baixa o `.tar.gz` da release, confere o SHA-256 (pelo `.sha256`
publicado e pelo digest que o GitHub calcula) e a assinatura ed25519 do
`.sig` (feita pelo workflow de release, conferida pela chave pública
embutida no binário, cobrindo a tag e o SHA-256) e substitui o binário. O
SHA-256 sozinho vem da mesma origem que o pacote; a assinatura é o que
impede quem conseguir trocar os arquivos da release de fazer a atualização
aceitar outro pacote. Quando
ele roda de dentro do pacote da release (com `Config/` ao lado, ou a
`GNOME/` das versões até a 4.0.0), atualiza também `Config/`,
`Wallpapers/`, `README.md`, `OVPN/README.md` e
`Claude/README.md` — os seus `.ovpn`, a sua configuração do Claude e os
`logs/` nunca são tocados. Os arquivos ficam com o dono do
binário atual. A execução em andamento continua sendo a versão antiga: ao
final, o programa mostra o comando para executar de novo (com as mesmas
opções) e sai.

Builds locais (`go build`, versão `dev`) não verificam atualização.

### Chave de assinatura

A chave é gerada uma vez, fora do repositório:

```sh
go run ./cmd/assinar -gerar ~/post-install-chave   # grava a privada (0600) e mostra a pública
gh secret set POST_INSTALL_CHAVE_ASSINATURA < ~/post-install-chave
rm ~/post-install-chave
```

A pública vai em `chavePublica` (`internal/update/assinatura.go`). A
privada fica só no secret: o passo *Assinar o pacote* do `release.yml`
falha sem ele, para nenhuma release sair sem assinatura. Para trocar a
chave, gere outra, atualize o secret e a `chavePublica` no mesmo PR: as
versões antigas, com a chave antiga, deixam de aceitar a atualização
automática e precisam baixar a release à mão uma vez.

## Log em arquivo

Cada execução grava dois arquivos em `logs/` (permissão `0600`, com dono
transferido para o usuário alvo — o programa roda como root):

- `setup_<timestamp>.log` — só as mensagens (info/aviso/erro/sucesso/passo),
  com hora e nível. Bom para uma leitura rápida.
- `setup_<timestamp>.raw.log` — transcrição completa, incluindo cada comando
  executado e a saída crua de `apt`/`flatpak`/`curl`. Bom para
  investigar uma falha.

Como o programa roda como root e a pasta costuma ser de um usuário, os
arquivos são sempre criados do zero e sem seguir links simbólicos (se já
houver algo com o mesmo nome, entra o sufixo `-2`, `-3`...), e o dono muda
pelo arquivo já aberto. Um `--log-dir` que seja um link simbólico só é
aceito se o link for do root.

## Backups

Antes de substituir ou apagar um arquivo do sistema (as listas de
repositórios do APT e do DNF, por exemplo), o programa guarda uma cópia do
conteúdo anterior em `/var/backups/post-install/<data-hora>/`, no mesmo
caminho a partir da raiz (ex.:
`/var/backups/post-install/2026-12-15_211040/etc/apt/sources.list.d/ubuntu.sources`).
O log mostra cada cópia. Os arquivos são gravados de forma atômica (um
temporário na mesma pasta, renomeado por cima), para uma queda de energia
ou um disco cheio não deixarem um arquivo pela metade. Sem mudança no
conteúdo, nada é gravado nem copiado; gravado duas vezes na mesma execução,
fica a cópia do original.

O que muda na configuração do usuário vai para
`~/.local/share/post-install/backups/<data-hora>/`:

- o `dconf dump` dos caminhos alterados (ex.: `org_gnome_shell.dconf` para
  `/org/gnome/shell/`), antes dos favoritos, das pastas do menu, das
  extensões e dos atalhos. Para voltar:
  `dconf reset -f /org/gnome/shell/ && dconf load /org/gnome/shell/ < org_gnome_shell.dconf`;
- os arquivos dos painéis do Plasma (`plasma-org.kde.plasma.desktop-appletsrc`
  e `plasmashellrc`), antes de trocá-los. Para voltar, copie-os de volta
  para `~/.config/` com o Plasma fechado.

## Estrutura do projeto

```
cmd/post-install/main.go    # flags, verificação de root, TUI x modo texto
cmd/assinar/main.go         # assina o pacote da release (workflow) e gera a chave
internal/
  core/                     # tipos compartilhados: Module, Ctx, Distro, Escolhas e os grupos
  comum/                    # peças sem distribuição: quem chama escolhe qual usar
    pacotes/                #   gerenciadores de pacotes (apt, dnf, pacman e as camadas do Silverblue)
    repo/                   #   chaves conferidas pelo fingerprint, .repo do dnf e AUR (makepkg)
    usuario/                #   home do usuário alvo, grupos e backups da configuração dele
    terminal/ dev/ rede/    #   peças dos módulos que mais de uma distribuição usa (ferramentas, Zsh e Oh My Zsh, mise, Docker, Podman (Silverblue), Claude Code, Tailscale, ufw, OpenVPN, libvirt)
    release/                #   assets das releases do GitHub, com o SHA-256 conferido
    openlogi/               #   OpenLogi pelas releases do GitHub (pacote nativo ou Flatpak), o agente, a remoção do Solaar e a configuração do autor
    gf75/                   #   GF75 (teclado Aula F75) pelo .deb ou .rpm das releases do GitHub
    teclado/                #   cedilha no layout US Internacional (~/.XCompose)
    appimage/               #   AppImages das releases do GitHub
    gvariant/               #   valores do gsettings/dconf (GNOME e Cinnamon)
    flatpak/                #   Flathub e instalação de apps
    menu/                   #   apps instalados (.desktop), favoritos e pastas do menu
    papelparede/            #   imagens oferecidas e cópia da escolhida para a home
    projetos/               #   pasta de projetos (Nautilus, Nemo e Dolphin)
  desktop/                  # o que é de um desktop só, sem saber a distribuição
    gnome/                  #   extensões, atalhos, menu de apps, papel de parede, botões das janelas e Nautilus
    kde/                    #   painéis do Plasma (modelo de Config/kde/painel.*), atalhos, papel de parede e telas de bloqueio e login, Dolphin
    cinnamon/               #   applets (lock keys e KDE Connect), favoritos do menu e da barra, atalhos, papel de parede, Nemo
  distro/                   # cada distribuição: como reconhecê-la, a lista de módulos (modulos.go) e o código deles
    silverblue/             #   camadas do rpm-ostree, distrobox de desenvolvimento e o que roda no host
    ubuntu/                 #   os módulos no Ubuntu: pacotes e repositórios (Mozilla, Microsoft, mise...), mirrors, temas Yaru (yaru-flatpak-sync.sh)
    fedora/                 #   os módulos no Fedora: pacotes e .repo, dnf, firewalld, ícones Yaru e adw-gtk3
    cachyos/                #   os módulos no CachyOS: pacman, AUR e rate-mirrors
    arch/                   #   o Arch Linux: a lista do CachyOS com GNOME, com o reflector, o Chaotic-AUR e o paru
    mint/ zorin/            #   o Linux Mint e o Zorin OS: a lista do Ubuntu com o que muda neles
  pins/                     # commits fixados dos repositórios executados (pessoais, da Cinnamon Spices e do AUR)
  sysinfo/                  # detecção da distribuição e da versão, e checagem de suporte (versoes.go)
  runner/                   # execução de comandos, downloads, escrita de arquivos, dry-run
    box.go                  #   execução dentro da distrobox (Silverblue)
  runlog/                   # logs .log/.raw.log e repasse das mensagens à interface
  engine/                   # dependências entre módulos e execução em ordem
  plataforma/               # escolhe a distribuição do sistema e junta os módulos de todas
    todas.go                #   as distribuições suportadas
    golden_test.go          #   testes golden do dry-run (cenários em testdata/golden/)
  arquitetura_test.go       # confere pelos imports que distribuições e desktops não se importam
  config/flatpaks.go        # listas de Flatpaks (apps, jogos e os de fora do Flathub)
  update/                   # verificação e aplicação de versão nova (release do GitHub)
  tui/                      # interface Bubble Tea
  plain/                    # saída em texto simples
.github/workflows/release.yml
.cz.toml                    # configuração do commitizen
```

## Adicionando ou editando um módulo

Cada distribuição tem a **própria lista** de módulos, em
`internal/distro/<nome>/modulos.go`, na ordem de execução. Não existe uma
lista única com variantes por distribuição: um módulo existe numa
distribuição se está na lista dela.

1. Escreva o construtor do módulo no lugar certo:
   - no pacote da distribuição (`internal/distro/<nome>/`), se o código é
     dela (um repositório, um nome de pacote);
   - em `internal/comum/<assunto>/`, se mais de uma distribuição roda o mesmo
     código. Lá, o que muda entre elas entra como parâmetro (ex.:
     `rede.Ufw(plasma)`, `flatpak.Jogos(flathub)`), e o pacote não importa
     nenhuma distribuição nem desktop;
   - em `internal/desktop/<nome>/`, se mexe no desktop (veja
     [Adicionando um desktop](#adicionando-um-desktop)).

   ```go
   // Go é o Go pelo pacote da distribuição.
   func Go() core.Module {
       return core.Module{
           ID:    "go",
           Grupo: core.GrupoDesenvolvimento,
           Title: "Go",
           Desc:  "Go pelo pacote golang do Ubuntu",
           Run: func(c *core.Ctx) error {
               c.Log.Infof("Instalando o Go...")
               if err := c.Pacotes.Instalar(c, nil, "golang"); err != nil {
                   return err
               }
               c.Log.Successf("Go instalado.")
               return nil
           },
       }
   }
   ```

   `Deps`, opcional, lista os IDs dos módulos que precisam rodar antes (ex.:
   `[]string{"mise"}` no `node`): a seleção os inclui junto. `Disponivel`,
   também opcional, esconde o módulo nas versões ou arquiteturas em que ele não
   funciona (ex.: o `gf75`, que exige o Ubuntu 24.04).

   Prefira duplicar algumas linhas em duas distribuições a criar uma
   abstração que as junte de novo.
2. Inclua o módulo no `Modulos()` de cada distribuição em que ele existe,
   entre os módulos do mesmo grupo. O **ID** é o que o `--modules` e o
   `--skip` aceitam: use o mesmo ID em todas as distribuições e não o troque
   depois: quem usa `--modules` e `--skip` em scripts depende dele. Se
   precisar renomear, o ID antigo tem que continuar aceito como alias (no
   tratamento das flags, em `cmd/post-install/main.go`).
3. O Linux Mint e o Zorin OS partem da lista do Ubuntu
   (`ubuntu.Modulos(false)`): o que entra nela chega a eles. Para usar outro
   módulo com o mesmo ID, troque-o com `core.Trocar(lista, novo)`; para
   tirá-lo, `core.Sem(lista, "id")`; para acrescentar um só dela,
   `core.Antes(lista, "id", novo)`. As três entram em pânico se o ID não
   estiver na lista, para nada sumir sem aviso.
4. No Silverblue (`internal/distro/silverblue/modulos.go`), escolha onde o
   módulo roda:
   - `naBox(m, desc)` roda o módulo do Fedora na distrobox `dev` e o faz
     depender do `box_dev`;
   - `nasCamadas(m, pacotes...)` lista os pacotes de que ele precisa no host,
     e `comCamadas(m)` o faz depender do `camadas` quando há algo nelas;
   - `PrepararCamadas` grava o que esses pacotes precisam antes (ex.: um
     `.repo`).

   Dentro de um módulo do host, `silverblue.NaBox(c)` dá o `Ctx` da box e
   `silverblue.TemBox(c)` diz se ela existe ou vai ser criada.
5. Rode os testes. Os de `internal/plataforma` conferem, em todas as
   combinações de distribuição e desktop:
   - IDs únicos, grupos juntos e na ordem, e dependências presentes na lista
     (`listas_test.go`);
   - que todo módulo do Ubuntu existe no Fedora, no CachyOS, no Arch, no Mint e no
     Zorin (salvo as exceções documentadas nos testes);
   - que o grupo "Desktop e aparência" do Mint e do KDE não roda o código do
     GNOME;
   - no Silverblue, quais módulos rodam na box e quais dependem das camadas
     (`silverblue_test.go`).

   Depois, regrave os [golden](#testes-golden) e revise a diferença.

Dentro de `Run`, use os helpers do `Ctx` (o tipo fica em `internal/core`) em vez de `os/exec` direto, para a
saída ir para a TUI/logs e o `--dry-run` funcionar:

- `c.Run(...)`/`c.RunEnv(...)` — comando que altera o sistema (falha = erro)
- `c.Try(...)` — comando que altera o sistema, silencioso, devolve `bool`
- `c.Probe(...)`/`c.Output(...)` — consultas somente-leitura (rodam mesmo no dry-run)
- `c.AsUser(script)` — shell como o usuário alvo (`su -s /bin/bash - usuario -c`: sempre no bash, mesmo que o shell de login dele seja outro, como o fish)
- `c.Limpeza()` — cópia do `Ctx` cujos comandos rodam mesmo depois do
  cancelamento (com prazo de um minuto): para desfazer uma alteração deixada
  pela metade, como voltar o plasmashell
- `c.Pacotes.Instalar(c, env, pacotes...)` — o gerenciador de pacotes da
  distribuição (`internal/comum/pacotes`): o `apt` no Ubuntu, o `dnf` no
  Fedora (e na box do Silverblue) e o `pacman` no CachyOS e no Arch; no host do
  Silverblue, só confere se os pacotes vieram das camadas.
  `c.Pacotes.Instalado(c, pacote)` consulta o `dpkg`, o `rpm` ou o `pacman`
- `pacotes.Garantir(c, comando, pacote)` — instala o pacote se o comando
  não existir; `flatpak.Instalar(c, apps...)` e `flatpak.Garantir(...)`
  para os Flatpaks do Flathub, e `flatpak.InstalarRefs(c, refs...)` para os
  publicados num `.flatpakref` (`config.FlatpaksRef`), instalados como o
  usuário alvo
- `repo.InstalarAUR(c, pins.AUR, pacotes...)` — pacotes do AUR, na ordem
  dada (as dependências do AUR antes): o PKGBUILD no commit de `pins.AUR`
  (`internal/pins/pins.go`), compilado pelo `makepkg` como o usuário alvo e
  instalado com o `pacman -U` (CachyOS e Arch)
- `repo.InstalarChaveAPT(c, url, destino, fingerprints...)` — chave de repositório conferida
- `repo.InstalarChaveRPM(c, url, nome, fingerprints...)` e `repo.RepoRPM(c, nome, título, baseurl, chave)` —
  chave conferida em `/etc/pki/rpm-gpg` (o dnf a importa pelo `gpgkey` do
  `.repo`) e `.repo` em `/etc/yum.repos.d` com `gpgcheck=1`; as
  fingerprints ficam em `internal/comum/repo/fingerprints.go`
- `repo.ClonarFixado(repo, commit, dir)` — linhas de shell que clonam um
  repositório já no commit fixado em `pins.go`
- `release.UltimoAsset(...)`, `release.Baixar(...)` e
  `release.ConferirSHA256(...)` — assets de releases do GitHub, conferidos
- `c.Download(url, destino)`, `c.Temp(nome)`, `c.WriteFile(...)`, `c.AppendFile(...)`
- `c.CopiarArquivo(origem, destino, perm)` — copia como root um arquivo de
  uma pasta do usuário (um pacote, uma imagem), lendo-o com as permissões
  do usuário, para um destino novo (`O_EXCL`, sem seguir links)
- `c.WriteFile(...)` grava de forma atômica, com backup do conteúdo anterior;
  `c.Remove(arquivo)` apaga com backup (veja [Backups](#backups))
- `usuario.BackupDconf(caminho)` e `usuario.BackupArquivo(arquivo)` — trechos
  para o script do `c.AsUser` que guardam a configuração do usuário antes de
  alterá-la; `usuario.Home(c)` é a home do usuário alvo e
  `usuario.AdicionarAoGrupo(c, grupo)` o põe num grupo
- `c.Log.Infof/Successf/Warnf(...)` — avisos marcam o módulo como "concluído com avisos"
- `c.Exists(...)`, `c.LookPath(...)`, `c.ReadFile(...)`, `c.Stat(...)`, `c.FileExists(...)`,
  `c.Glob(...)` — consultas à máquina (no lugar de `os.*`/`exec.LookPath`)

## Adicionando uma distribuição

Uma distribuição nova é um pacote novo; as existentes não mudam.

1. Crie `internal/distro/<nome>/`, com os construtores dos módulos que só
   ela usa, a lista em `modulos.go` e um `distro.go`:
   ```go
   // Distro é o <nome>.
   func Distro() core.Distro {
       return core.Distro{
           Nome:      "<Nome>",
           Reconhece: func(sys *sysinfo.Info) bool { return sys.ID == "<id>" },
           Desktops:  []sysinfo.Desktop{sysinfo.GNOME},
           Modulos:   func(sysinfo.Desktop) []core.Module { return Modulos() },
           Pacotes:   pacotes.Apt{},
       }
   }
   ```
   - `Reconhece` diz, pelo sistema detectado, se ele é esta distribuição.
     Só uma pode reconhecer cada sistema: o `plataforma.Para` recusa um
     sistema que nenhuma ou mais de uma reconheça.
   - `Desktops` são os desktops suportados nela, e `Modulos(desktop)` a lista
     com cada um.
   - `Pacotes` é o gerenciador de pacotes (`internal/comum/pacotes`); um
     gerenciador novo implementa `core.Pacotes` (`Instalar` e `Instalado`).
   - `PrepararGrupo`, opcional, roda antes de pôr o usuário num grupo (o
     Silverblue copia o grupo de `/usr/lib/group` para `/etc/group`).
2. Inclua o `Distro()` dela em `internal/plataforma/todas.go`.
3. Ensine o `internal/sysinfo` a aceitar o sistema (veja
   [Detecção de sistema](#detecção-de-sistema-internalsysinfo)): o ID, a
   família, as versões suportadas e o desktop.
4. Se ela é derivada de outra, como o Mint e o Zorin do Ubuntu, a lista
   pode partir da lista da base, com `core.Trocar` e `core.Sem`. Nesse caso,
   registre o import em `excecoes`, em `internal/arquitetura_test.go`: o
   teste recusa qualquer outro import entre distribuições, e também uma
   exceção que ninguém usa mais.
5. Acrescente os cenários dela em `internal/plataforma/golden_test.go`, grave
   os golden e inclua-a nos testes de `listas_test.go` que conferem a lista
   contra a do Ubuntu.

## Adicionando um desktop

1. Crie `internal/desktop/<nome>/`, com os módulos do grupo "GNOME e
   aparência" para ele. O pacote não importa nenhuma distribuição nem outro
   desktop (o `arquitetura_test.go` confere): o que muda entre as
   distribuições (nomes de pacote, o nome do desktop no
   `XDG_CURRENT_DESKTOP`) entra como parâmetro do construtor, como em
   `gnome.Menu([]string{"ubuntu", "GNOME"})` e `kde.Atalhos("kde-spectacle")`.
2. Use os **mesmos IDs** dos módulos do GNOME quando eles fazem a mesma
   coisa (`papel_parede`, `atalhos`, `menu_apps`...), para o
   `--modules` e o `--skip` valerem em todos os desktops. O que não tem equivalente fica de
   fora da lista, como as extensões do GNOME no KDE.
3. Acrescente o desktop ao `sysinfo.Desktop` e à detecção dele.
4. Em cada distribuição que o suporta, inclua-o no `Desktops` do
   `distro.go` e monte a lista dele no `modulos.go` (no Ubuntu, no Fedora e
   no CachyOS, a função `desktop(...)`).
5. Acrescente um cenário golden e um teste como o `TestModulosNoKDE`, que
   confere que os módulos do grupo não são os do GNOME.

## Testes golden

Toda consulta à máquina ou à rede passa pelo `Ctx` porque os **testes
golden** trocam a máquina por uma falsa. `internal/plataforma/golden_test.go` descreve cenários
(Ubuntu 22.04, 24.04 e 26.04 recém-instalados, um 26.04 já configurado, o
Kubuntu 26.04, o Fedora 44 Workstation e KDE, o Fedora Silverblue 45, o Linux Mint 22 e 27, o Zorin OS 18, o CachyOS com KDE e com GNOME e o Arch Linux com GNOME),
escolhe a distribuição de cada um pela `plataforma`, roda todos os módulos dela em dry-run e compara o resultado com
`internal/plataforma/testdata/golden/<cenário>.txt`. Cada arquivo gravado
aparece com o conteúdo, linha a linha (`  | `), logo abaixo da linha
`escrever`. Uma mudança em qualquer módulo, inclusive na lista de Flatpaks
ou no conteúdo de um arquivo de configuração, aparece como diferença nesses
arquivos. Se a mudança for intencional, regrave e revise o diff antes de
commitar:

```bash
go test ./internal/plataforma -run TestGolden -update
git diff internal/plataforma/testdata/golden/
```

Os commits e versões fixados pelo `pins.yml` aparecem normalizados (ex.:
`<ohMyZshCommit>`), então os PRs de atualização dos pins não mexem nos
golden. Os arquivos de `Config/` usados nos testes são fixtures próprias, em
`internal/plataforma/testdata/config/`, com as mesmas subpastas.

## Detecção de sistema (`internal/sysinfo`)

`sysinfo.Detect` lê `/etc/os-release`, recusa o que não for suportado (veja
[Sistemas suportados](#sistemas-suportados)) e preenche:

- `Familia` — `ubuntu`, `fedora` (com `VARIANT_ID=workstation` ou `kde`),
  `fedora-atomico` (`VARIANT_ID=silverblue`, conferido pelo
  `/run/ostree-booted`) ou `arch` (o Arch Linux e o CachyOS); o Linux Mint e o Zorin OS são
  da família `ubuntu`
- `Desktop` — `Cinnamon` no Mint (confere o binário `cinnamon`), `KDE` no
  Fedora KDE (`plasmashell`), `KDE` ou `GNOME` no CachyOS (`plasmashell` ou
  `gnome-shell`) e no Ubuntu (`KDE` é o Kubuntu: `plasmashell` sem o
  `gnome-shell`), `GNOME` nos outros, inclusive no Arch e no Silverblue (confere o
  `gnome-shell`)
- `Codename` — `jammy`, `noble`, `resolute`... (de `UBUNTU_CODENAME`; no
  Mint e no Zorin, o da base), usado na URL do repositório do Tailscale e no
  teste de mirrors; vazio no Fedora
- `UbuntuVersion` — a versão do Ubuntu (no Mint e no Zorin, a da base,
  tirada de `versoes.go` pelo codinome); vazio no Fedora
- `MSRepoVersion` — a versão nas URLs do repositório da Microsoft
  (msodbcsql/mssql-tools), tirada de `versoes.go`: no Ubuntu, a da própria LTS
  (ou a da última da lista, nas mais novas); no Fedora, a do RHEL. No
  Ubuntu, o repositório é configurado como o `packages-microsoft-prod.deb`
  faz (`/etc/apt/sources.list.d/microsoft-prod.list`), mas sem instalar o
  `.deb`: a chave é baixada e conferida pelo fingerprint (a de 2025 a partir
  do 26.04)
- `MSRepoCodename` — o codinome de `MSRepoVersion`, a suíte do repositório
  da Microsoft; vazio no Fedora
- `NaoTestada` — versão mais nova que todas as de `versoes.go` (pede
  confirmação)
- `Arch` — `dpkg --print-architecture`

### Versões suportadas

`internal/sysinfo/versoes.go` lista, da mais antiga para a mais nova:

- **Ubuntu:** as LTS com suporte padrão (sem contar o ESM pago), pelas datas
  do [`distro-info-data`](https://salsa.debian.org/debian/distro-info-data)
  (a mesma fonte do `ubuntu-distro-info --supported`);
- **Fedora:** as versões em manutenção, pela API do
  [Bodhi](https://bodhi.fedoraproject.org/releases/) (fim de vida ainda não
  alcançado);
- para cada uma, a versão do repositório da Microsoft a usar, conferindo se
  ele já existe em `packages.microsoft.com`.

O workflow `versoes.yml` roda o `scripts/atualizar-versoes.sh` toda semana
(ou à mão) e abre um PR na `development` quando a lista muda — uma versão
nova entra, uma fora de suporte sai. A mudança só chega às máquinas na
próxima release do post-install.

O GNOME é conferido pelo binário `gnome-shell`, e não por
`XDG_CURRENT_DESKTOP`: o sudo costuma limpar essa variável.

## Papel de parede

Os papéis de parede ficam em `Wallpapers/` (`.jpg`, `.jpeg`, `.png` ou
`.webp`) — para oferecer outra imagem, basta colocá-la na pasta, sem
recompilar. O módulo `papel_parede`, como o usuário alvo:

1. copia a imagem escolhida para `~/.local/share/backgrounds/` (o mesmo lugar
   onde o GNOME guarda as imagens escolhidas em Configurações → Plano de
   fundo);
2. aplica com `gsettings` (`picture-uri`, `picture-uri-dark` e
   `picture-options 'zoom'`).

No KDE, o passo 2 é o `plasma-apply-wallpaperimage`, e a mesma imagem vai
também para:

- a **tela de bloqueio**: `[Greeter][Wallpaper][org.kde.image][General]` do
  `~/.config/kscreenlockerrc`, como o usuário;
- a **tela de login**, como root, conforme o que estiver instalado:
  - **Plasma Login Manager** (Fedora 44 KDE em diante): como o KCM dele, copia
    a imagem para `/var/lib/plasmalogin/wallpapers/` (a home do usuário
    `plasmalogin`, dono da cópia) e grava a URI em
    `[Greeter][Wallpaper][org.kde.image][General]` do `/etc/plasmalogin.conf`;
  - **SDDM**: copia a imagem para `/usr/local/share/backgrounds/` (a home do
    usuário não é legível pelo greeter) e grava `background` e `type=image`
    no `theme.conf.user` do tema atual (`[Theme] Current` da configuração
    do SDDM, ou o Breeze), que o Breeze e os temas derivados leem.

  Nos dois casos, o root lê a imagem com as permissões do usuário (um `cat`
  rodando como ele): trocar a imagem, ou uma pasta do caminho, por um link
  para um arquivo que só o root lê não faz o arquivo ir parar na pasta do
  fundo. A cópia troca a anterior de uma vez, sem seguir um link plantado
  no lugar dela.

Os scripts que rodam como o usuário (`su -s /bin/bash - usuario`) usam a sessão D-Bus dele
quando há uma sessão gráfica aberta; sem isso o `gsettings` descarta as
alterações sem erro.

## Extensões do GNOME

A pasta `Config/` define as extensões e os atalhos (editável sem
recompilar):

- `gnome/extensoes.txt` — uma extensão (UUID) por linha; `#` comenta, o prefixo
  `-` mantém a extensão desativada (ex.: `-ding@rastersoft.com`) e uma URL
  git depois do UUID instala a extensão do repositório em vez do
  extensions.gnome.org (ex.: a Now Pill). Depois da URL, opcionalmente, vem o
  commit (ou tag) a instalar — recomendado, para uma mudança na branch
  principal não chegar sozinha às instalações (sem ele, o módulo avisa).
  A mesma lista serve às duas distribuições, com duas marcações:
  - `a | b` — equivalentes: a primeira que vier com o sistema é ativada; se
    nenhuma vier, a **última** da linha é baixada do extensions.gnome.org
    (ex.: `ubuntu-dock@ubuntu.com | zorin-taskbar@zorinos.com | dash-to-dock@micxgx.gmail.com`
    — no Ubuntu, a dock dele; no Zorin, a barra de tarefas dele; no Fedora,
    o Dash to Dock, que usa as mesmas preferências de `extensoes.dconf`);
  - `uuid sistema` — só é ativada se vier com o sistema, nunca é baixada
    (ex.: as do snapd, que só existem no Ubuntu);
- `gnome/extensoes.dconf` — as preferências delas, no formato do `dconf dump`;
- `gnome/atalhos.dconf` — os atalhos de teclado, aplicados pelo módulo
  `atalhos` (veja [Atalhos do GNOME](#atalhos-do-gnome));
- `cinnamon/atalhos.dconf` — os atalhos no Linux Mint (Cinnamon), no formato
  do Cinnamon (o `binding` é uma lista).

O módulo `extensoes`, como o usuário alvo:

1. para cada extensão que não vem com o sistema (`/usr/share/gnome-shell/extensions`),
   consulta o [extensions.gnome.org](https://extensions.gnome.org) pela versão
   compatível com o GNOME Shell da máquina, baixa e instala com
   `gnome-extensions install --force`; as que têm URL git são clonadas e
   instaladas com o `make install` do próprio repositório;
2. ativa via `gsettings` (`enabled-extensions`/`disabled-extensions`,
   mesclando com o que já estava ativo) — no Wayland, extensões novas só
   carregam no próximo login, por isso não usa `gnome-extensions enable`;
3. aplica as preferências com `dconf load /org/gnome/shell/extensions/`.

**Extensões sem versão compatível.** Antes de abrir a interface, o
post-install confere a compatibilidade de cada extensão pelo
`shell_version_map` do extensions.gnome.org (com `shell_version`, a API não
dá erro: devolve a versão mais recente, que o GNOME não carregaria). Se
alguma não tiver versão para o GNOME Shell da máquina, uma tela avisa que ela
**não será instalada automaticamente** e permite marcar as que devem ser
instaladas mesmo assim — com o aviso de que podem não funcionar
corretamente. As marcadas recebem a versão mais recente publicada e o
post-install liga `disable-extension-version-validation` (sem isso o GNOME
recusa carregá-las; vale para todas as extensões do usuário, inclusive as
instaladas depois — para reverter:
`gsettings reset org.gnome.shell disable-extension-version-validation`). No modo texto
a pergunta é feita por extensão (`[s/N]`); sem terminal, use
`--force-extensions uuid1,uuid2` (ou `none`).

Para atualizar as preferências a partir de uma máquina já configurada:
`dconf dump /org/gnome/shell/extensions/ > Config/gnome/extensoes.dconf` — e tire
o que for estado da máquina (dispositivos pareados, monitor, tamanho de
janela).

## Atalhos do GNOME

O módulo `atalhos` aplica `Config/gnome/atalhos.dconf` com
`dconf load /org/gnome/`:

- `Print` e `Shift+Super+S` abrem a captura interativa do Gradia (Flatpak,
  instalado pelo módulo se ainda não estiver);
- a captura nativa do GNOME sai do `Print` e a gravação de tela vai para
  `Shift+Super+R`;
- o volume sobe e desce de 2 em 2% (`volume-step`).

Para atualizar a partir de uma máquina já configurada, use
`dconf dump /org/gnome/settings-daemon/plugins/media-keys/` e
`dconf dump /org/gnome/shell/keybindings/`, e ajuste os nomes das seções
para ficarem relativos a `/org/gnome/`.

## Favoritos e pastas do menu de apps

O módulo `menu_apps` roda perto do fim, depois de tudo instalado, e organiza
o que existir de fato na máquina — por isso funciona mesmo com módulos
desmarcados ou apps instalados à mão:

- **Favoritos** — fixa na barra de favoritos os apps de
  `Config/comum/favoritos.txt`, na ordem do arquivo. Cada linha aceita alternativas
  separadas por `|` (ex.: `org.gnome.Ptyxis.desktop | org.gnome.Terminal.desktop`),
  e entra a primeira instalada; o que não existir é pulado.
- **Pastas** — apaga as pastas atuais do menu de apps (inclusive as do Ubuntu,
  como System/Utilities) e recria as de `Config/comum/pastas.txt`: Games,
  Development, Office, Communication, Internet, Multimedia, System e
  Utilities. Os nomes seguem o idioma do sistema: cada pasta aponta um
  `.directory` padrão (`Game.directory`, `Office.directory`...), cuja tradução
  o GNOME usa; sem o arquivo na máquina (o `gnome-menus` pode faltar), fica o
  nome fixo, em inglês. Cada pasta reúne os apps pelas
  [categorias do freedesktop.org](https://specifications.freedesktop.org/menu-spec/latest/category-registry.html)
  que o `.desktop` declara (`Game`, `Development`, `Office`...), então
  apps instalados depois também caem na pasta certa. `apps =` força apps que
  declaram categorias ruins (ex.: o Remmina só declara `Network`).

A ordem das pastas no arquivo é a prioridade: um app que se encaixe em mais
de uma (a Steam declara `Network` e `Game`) fica só na primeira e é excluído
das outras (`excluded-apps`). Pastas sem nenhum app instalado não aparecem —
passam a aparecer quando algo daquela categoria for instalado. Apps sem
nenhuma categoria conhecida ficam soltos no menu (o log lista quais). A
disposição do menu é zerada, para o GNOME reordenar tudo.

Um app instalado depois que se encaixe em duas pastas aparece nas duas, já
que as exclusões são calculadas na hora da execução; basta rodar de novo
`sudo ./post-install --modules menu_apps` para reorganizar.

## Temas Yaru nos apps Flatpak

O Flatpak não expõe o `/usr` do host ao sandbox, então os apps Flatpak não
enxergam os temas de `/usr/share/themes`: só os publicados no Flathub
(`org.gtk.Gtk3theme.*`), onde faltam as variantes de cor do Yaru
(`Yaru-blue-dark`, `Yaru-sage`...). Com uma delas escolhida, os apps Flatpak
caíam no Adwaita. O módulo `temas_yaru`:

1. instala `yaru-theme-gtk` e `yaru-theme-icon`;
2. instala o script `/usr/local/sbin/yaru-flatpak-sync`, que copia todos os
   `/usr/share/themes/Yaru*` para `/var/lib/yaru-flatpak/themes`, resolvendo
   os links (que apontam para fora da pasta e não existiriam no sandbox), e
   troca a cópia de uma vez;
3. instala o hook `/etc/apt/apt.conf.d/99yaru-flatpak`, que roda o script
   depois de cada execução do `dpkg`. O script só copia de novo quando a
   versão do `yaru-theme-gtk` muda, então nas outras vezes sai na hora: uma
   atualização do Yaru pelo `apt` chega sozinha aos apps Flatpak;
4. libera a cópia e o `~/.local/share/themes` para todos os apps
   (`flatpak override --system --filesystem=xdg-data/themes:ro
   --filesystem=/var/lib/yaru-flatpak/themes:ro`);
5. cria, para o usuário alvo, um link em `~/.local/share/themes` para cada
   tema da cópia (sem mexer em uma pasta de mesmo nome que já esteja lá). É
   por ele que o GTK de dentro do sandbox encontra o tema.
6. aplica os ícones `Yaru-dark` para o usuário alvo.

Vale para apps GTK 3. Apps em GTK 4 com libadwaita não usam temas GTK, só o
modo claro/escuro. Uma variante de cor nova do Yaru precisa de mais um link:
basta rodar de novo `sudo ./post-install --modules temas_yaru`. Para forçar
a cópia à mão: `sudo yaru-flatpak-sync --force`.

## AppImages

O módulo `appimages` instala os apps de `config.AppImages`
([`internal/config/appimages.go`](internal/config/appimages.go)), hoje só o
[ArtCraft Launcher](https://github.com/storytold/craft-launcher). Para cada
um, ele:

1. Pega o asset `<ID>-<versão><Sufixo>` da última release no GitHub (ex.:
   `artcraft-launcher-0.20.7-linux-x86_64.AppImage`) e confere o SHA-256 que
   o GitHub publica.
2. Instala como o usuário na pasta de AppImages do Gear Lever, com o nome
   que ele daria (ex.: `~/AppImages/artcraft_launcher.appimage`), já
   executável. A pasta é a configurada nele ou, sem configuração, a padrão,
   `~/AppImages`.
3. Extrai o `.desktop` e o ícone de dentro do AppImage
   (`--appimage-extract`, que não precisa do FUSE), guarda o ícone em
   `.icons/`, na mesma pasta, e cria o atalho em
   `~/.local/share/applications`, no formato do Gear Lever.
4. Remove o que as versões anteriores do módulo instalavam em
   `~/Applications/<ID>.AppImage`, com o atalho e o ícone.

Assim, o [Gear Lever](https://github.com/mijorus/gearlever), que vem com o
módulo `flatpaks`, lista esses apps e pode atualizá-los ou removê-los como os
que ele mesmo integra. O módulo não depende dele para instalar.

Para rodar, os AppImages precisam do FUSE 2, que vem com o módulo
`ferramentas` (no Silverblue, com as camadas do host). Os AppImages não se
atualizam sozinhos: para pegar uma versão nova, use o Gear Lever ou rode o
módulo de novo (`--modules appimages`).

## Importação de perfis OpenVPN

Antes de rodar, copie os arquivos `.ovpn` para a pasta `OVPN/` (veja
`OVPN/README.md`). O módulo `ovpn`:

1. Garante que o plugin OpenVPN do NetworkManager esteja instalado.
2. Importa cada `OVPN/*.ovpn` como conexão do NetworkManager (reimportando do
   zero em reexecuções, para não duplicar). A VPN de mesmo nome que já
   existia só é apagada, pelo UUID, depois de a nova estar importada: se a
   importação falhar, a antiga fica. Uma conexão existente com o mesmo nome
   só é substituída se for do tipo VPN; se houver uma cabeada/Wi-Fi homônima,
   o arquivo é pulado com um aviso. Também avisa quando um `.ovpn` (que
   costuma ter chave privada embutida) é legível por qualquer usuário.
3. Se o arquivo declarar `dhcp-option DNS` e/ou `dhcp-option DOMAIN`
   (`DOMAIN-SEARCH`), aplica esses valores na conexão via `nmcli`.

Se `OVPN/` estiver vazia, o módulo é pulado com um aviso.

## Configuração do Claude Code

Antes de rodar, copie o seu `CLAUDE.md` para a pasta `Claude/` (veja
`Claude/README.md`), junto com o que mais quiser levar para o `~/.claude`
(`settings.json`, `agents/`, `commands/`, `skills/`...). Depois de instalar o
Claude Code, o módulo `claude_code`:

1. Copia todo o conteúdo de `Claude/`, mantendo as subpastas, para o
   `~/.claude` do usuário configurado, como ele (os arquivos ficam com o
   dono certo). Só o `Claude/README.md` não é copiado, e links simbólicos
   são ignorados.
2. Se um arquivo já existir em `~/.claude` e for diferente, guarda o atual
   como `<arquivo>.bak-AAAAMMDD-HHMMSS` antes de gravar o novo. Um arquivo
   igual é só regravado, sem backup.

No Fedora Silverblue, o Claude Code roda na distrobox `dev`, então os
arquivos vão para o `~/.claude` da home da box, lidos do host por
`/run/host`. Se `Claude/` estiver vazia, a cópia é pulada com um aviso.

## Desenvolvimento

Requer Go (versão em `go.mod`).

```bash
go test ./...
go build -o post-install ./cmd/post-install
./post-install --dry-run                       # testa a TUI sem root e sem alterar nada
sudo ./post-install                            # usa OVPN/, Claude/, Wallpapers/, Config/ e logs/ do repositório
```

O `go test` cobre o dry-run (os [golden](#testes-golden)). Para rodar os
módulos de verdade, duas vezes, num contêiner (docker ou podman), e
conferir que a segunda execução não muda nada:

```bash
CGO_ENABLED=0 go build -o post-install ./cmd/post-install
scripts/reexecucao.sh docker.io/library/ubuntu:26.04 go,mise,node ./post-install
```

O workflow `reexecucao.yml` faz isso em cada PR, no Ubuntu 24.04 e 26.04,
no Fedora 44 e no Arch Linux. Ele não cobre sessão gráfica, rpm-ostree nem o
CachyOS.

Com o módulo `docker` na lista, o contêiner sobe com o systemd e
`--privileged`, para o serviço iniciar de verdade, e o script confere, como o
usuário e sem `sudo`, o `docker run hello-world`, o `docker compose version` e
o `docker buildx version`. Um contêiner `--privileged` tem acesso ao kernel da
máquina: prefira rodar esse caso numa VM descartável ou no CI.

## Versionamento e releases

Os commits seguem [Conventional Commits](https://www.conventionalcommits.org/)
(`feat:`, `fix:`, `refactor:`, `feat!:` ...). A cada push na `main`, a action
`.github/workflows/release.yml`:

1. roda `go vet`, `go test`, `staticcheck`, `govulncheck` e `shellcheck`;
2. usa o [commitizen](https://commitizen-tools.github.io/commitizen/) para
   calcular a próxima versão (`fix` → patch, `feat` → minor, `!`/`BREAKING
   CHANGE` → major), atualizar o `CHANGELOG.md`, criar o commit `bump: ...` e a
   tag `vX.Y.Z` — sem commit `feat`/`fix`/breaking desde a última tag, para aqui;
3. compila o binário estático (`CGO_ENABLED=0`) para `amd64`, com a
   versão embutida, empacota o `.tar.gz` com o binário + `OVPN/` + `Claude/` + `Wallpapers/` + `Config/` + `logs/`,
   gera o atestado de proveniência dos dois e sobe tudo como artefato;
4. publica a release da tag com os binários soltos, os pacotes `.tar.gz` e os
   `.sha256`, e apaga os artefatos da action.

### Atualização das versões fixadas

Tudo o que é fixado tem quem avise quando sai versão nova — com um PR na
`development`, que chega como notificação do GitHub:

- **Actions e módulos Go** — o Dependabot (`.github/dependabot.yml`), toda
  semana. As actions ficam fixadas pelo SHA do commit, com a tag num
  comentário.
- **Commits dos repositórios pessoais, PKGBUILDs do AUR e Now Pill** — o workflow `.github/workflows/pins.yml`, todo dia (ou à mão
  em Actions → Pins → Run workflow). Ele roda `scripts/atualizar-pins.sh`,
  que confere o último commit/tag de cada um, atualiza o pin e abre o PR `fix: atualiza versões fixadas` com links de
  comparação para revisar o que mudou. Precisa de *Settings → Actions → General
  → Allow GitHub Actions to create and approve pull requests*.

O script também roda localmente: `bash scripts/atualizar-pins.sh`.

## Segurança

- **Grupos com poder de root.** O usuário alvo entra nos grupos
  `docker` (módulo `docker`) e `libvirt`/`kvm` (módulo `virt_manager`). Quem
  está no `docker` ou no `libvirt` consegue virar root (ex.: montando `/` num
  container ou numa VM) — é o comportamento normal numa workstation de
  desenvolvimento, mas vale saber. No Silverblue, o Podman roda rootless e
  não precisa de grupo: os contêineres têm só os privilégios do usuário.
- **Portas de containers e o firewall.** As portas publicadas pelo Docker
  ignoram as regras do ufw e do firewalld (veja [Docker](#docker)).
- **Chaves de repositório conferidas.** As chaves de Docker, Microsoft,
  GitHub CLI, Mozilla, Google, Tailscale e Chaotic-AUR são baixadas e comparadas com o
  fingerprint esperado antes de entrarem no sistema.
- **Versões fixadas.** Os repositórios executados (o Oh My Zsh e os plugins
  dele, os pessoais vscode_nautilus e nautilus-copypath, o dos applets da
  Cinnamon Spices e os PKGBUILDs do AUR)
  ficam fixados num commit (constantes em `internal/pins/pins.go`). Assets de release do GitHub
  (GCM, deploy-dev, OpenLogi, GF75, Nerd Fonts) são conferidos pelo SHA-256 que o GitHub
  publica.
- **Scripts de instalação remotos.** O Claude Code vem dos repositórios
  apt e dnf assinados da Anthropic; só no CachyOS e no Arch, que não têm repositório
  oficial, ele ainda é instalado pelo `install.sh`, como o usuário alvo (não
  como root). O mise vem do
  repositório assinado (extrepo ou PPA), e Node, pnpm e Rust vêm dele,
  que confere os downloads de cada ferramenta. O Tailscale vem do repositório
  oficial assinado.
- **Chaotic-AUR (só no Arch).** Os pacotes são assinados, mas compilados por
  terceiros a partir da versão atual do AUR, sem o commit fixado que os
  compilados aqui têm.
- **O que não é verificado.** O `.deb` do Chrome e o do Bitwarden (e, no
  Fedora, o `.rpm` do Bitwarden) são baixados por HTTPS dos sites oficiais,
  sem conferência de assinatura pelo post-install (o Chrome passa a se
  atualizar pelo repositório assinado do Google depois de instalado; no
  Fedora ele já é instalado pelo repositório, com a assinatura conferida).
- **Sonora.** O Flatpak confere a assinatura do repositório do projeto, mas
  com a chave que vem no próprio `.flatpakref`, baixado por HTTPS: ela não é
  comparada com um fingerprint fixado aqui. O app é instalado como o usuário,
  sem root.
- **A pasta do pacote.** O `sudo` roda como root o binário da pasta onde
  ele está, então quem pode escrever nessa pasta (o dono dela) pode trocar
  o binário. Instale o pacote numa pasta só sua, ou do root. A atualização
  automática não segue links nas pastas do pacote (`Config/`, `Wallpapers/`):
  com um link no caminho, ela recusa.

## Requisitos

- Ubuntu 22.04, 24.04 ou 26.04 com GNOME ou Kubuntu, Fedora Workstation ou KDE Plasma
  44 ou 45 (ou mais novos, com confirmação), Linux Mint (Cinnamon) e Zorin OS
  (Core) com uma dessas bases Ubuntu, CachyOS com KDE Plasma ou GNOME, ou Arch Linux com GNOME — veja
  [Sistemas suportados](#sistemas-suportados).
- Acesso root (`sudo`) — exceto em `--dry-run`.
- Terminal interativo para a TUI (sem ele, o modo texto é usado).
