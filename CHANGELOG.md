## v7.1.0 (2026-12-31)

### Feat

- **flatpak**: troca o Vesktop pelo Discord com Rich Presence

## v7.0.0 (2026-12-31)

### BREAKING CHANGE

- o módulo podman só existe no Silverblue. Nas outras
distribuições, use docker: --modules podman só mostra um aviso, e --skip
podman pula o docker.

### Feat

- **appimages**: instala o Gear Lever e segue o padrão dele
- **git**: pergunta o nome e o e-mail dos commits
- **docker**: troca o módulo podman pelo docker fora do Silverblue
- **flatpak**: troca o Spotify pelo Sonora em todas as distribuições
- **arch**: adiciona suporte ao Arch Linux com GNOME

### Fix

- **git**: instala a biblioteca ICU antes do Git Credential Manager
- não roda o perfil quando nenhum módulo de --modules está disponível

## v6.3.0 (2026-12-30)

### Feat

- **teclado**: adiciona módulo da cedilha no layout US Internacional

### Fix

- atualiza versões fixadas
- atualiza versões fixadas

## v6.2.0 (2026-12-28)

### Feat

- **mint**: adiciona o Ptyxis como terminal padrão

## v6.1.0 (2026-12-28)

### Feat

- **gf75**: adiciona o módulo do teclado Aula F75

### Fix

- **temas**: usa cp -R na cópia dos temas Yaru
- atualiza versões fixadas

## v6.0.2 (2026-12-27)

### Fix

- atualiza versões fixadas

## v6.0.1 (2026-12-20)

### Fix

- **apt**: fixa a arquitetura dos repositórios da Mozilla e do Claude Code

## v6.0.0 (2026-12-20)

### BREAKING CHANGE

- o módulo ruby não existe mais; --modules ruby e
--skip ruby passam a dar "módulo desconhecido".

### Feat

- **mirrors**: troca qualquer mirror e descarta os desatualizados
- remove o módulo ruby (Ruby, Bundler e Jekyll)

## v5.1.1 (2026-12-20)

### Fix

- **runner**: roda os scripts do usuário num subshell
- atualiza versões fixadas

## v5.1.0 (2026-12-20)

### Feat

- **sessao**: recalcula as perguntas da seleção a cada checklist confirmado
- **sessao**: verifica as extensões só quando a pergunta é necessária
- **sessao**: descreve as perguntas pendentes como dados
- **sessao**: adiciona a seleção de módulos à sessão
- **openlogi**: adiciona o módulo openlogi_config
- **config**: adiciona a configuração do OpenLogi do autor
- **shell**: instala a FiraCode Nerd Font
- **config**: adiciona o tema e os aliases do zsh em Config/comum/zsh

### Fix

- **plataforma**: só verifica as extensões do GNOME no GNOME
- **tui**: verifica as extensões sem travar a tela
- **sessao**: distingue usuário inexistente de falha ao rodar o id
- **tui**: pergunta o papel de parede e as extensões depois do checklist

### Refactor

- trata o erro do Responder no modo texto e na TUI
- **sessao**: uniformiza os nomes do preparo e da resposta
- **core**: dá nome aos IDs do papel de parede e das extensões
- **sessao**: monta numa fonte só o texto da versão nova
- **sessao**: agrupa os dados de cada tipo de pergunta
- **sessao**: leva os avisos por um canal próprio, sem pseudo-perguntas
- **sessao**: cria a sessão já completa, sem o Preparar
- **sessao**: deixa de exportar o que só a sessão usa
- **sessao**: monta na sessão o comando para repetir a execução
- **plataforma**: entrega a verificação das extensões no tipo da sessão
- **gnome**: faz a verificação das extensões consultar pelo runner
- faz do modo texto um adapter das perguntas da sessão
- move a seleção de módulos do main e da TUI para a sessão
- **shell**: instala o Oh My Zsh sem clonar os dotfiles
- **sessao**: monta e executa a execução num único módulo

## v5.0.0 (2026-12-18)

### BREAKING CHANGE

- o módulo solaar deixa de existir; use o módulo openlogi.

### Feat

- **openlogi**: substitui o Solaar pelo OpenLogi

### Fix

- **pins**: atualiza versões fixadas

## v4.1.0 (2026-12-17)

### Feat

- **update**: traz a Config/ e apaga os arquivos da GNOME/ antiga
- **config**: move os arquivos de GNOME/ para Config/, separados por desktop
- **pacotes**: reconhece as travas do apt, do dnf, do pacman e do rpm-ostree
- **runner**: espera o gerenciador de pacotes ocupado por outro programa
- **runner**: guarda o fim da saída no erro de um comando

### Fix

- atualiza versões fixadas
- **apt**: repete o update quando um espelho está sincronizando

## v4.0.0 (2026-12-17)

### BREAKING CHANGE

- sem --modules, só os módulos do perfil essencial vêm
marcados, inclusive sem terminal interativo. Antes, eram todos; para
manter isso, use --perfil completo.

### Feat

- **selecao**: marca só o perfil essencial por padrão e destaca os cuidados
- **core**: define os perfis e os módulos que pedem cuidado
- **modulos**: renomeia os IDs do desktop e mantém os antigos como aliases
- **previa**: confere o espaço em disco e a rede antes de começar
- **resumo**: mostra onde está o motivo da falha e como repetir
- **update**: embute a chave pública que confere as releases

### Fix

- **pins**: lê só a ref HEAD exata no ls-remote
- **update**: não segue links nas pastas do pacote ao atualizar
- **mise**: não roda o add-apt-repository de novo numa reexecução
- **mise**: não roda o extrepo enable de novo numa reexecução
- **main**: respeita o NO_COLOR no modo texto
- **tui**: mostra um aviso em vez das telas num terminal pequeno
- **apt**: mostra o comando sem as opções fixas no erro
- **sistema**: a limpeza não diz mais que a instalação terminou com sucesso
- **main**: sai pelo retorno quando a entrada acaba na pergunta do usuário
- **silverblue**: troca o link do code em /usr/local/bin por um script do root
- **gnome**: recusa redirecionamento para HTTP na consulta das extensões
- **runner**: impede que um nome vindo de API saia do diretório de trabalho
- **podman**: não gruda a faixa de subuid na última linha do arquivo
- **mirrors**: não diz que otimizou quando nada mudou
- **php**: instala o g++ e o make para compilar as extensões do PECL
- **repo**: instala o gpg antes de conferir a chave de um repositório APT
- **apt**: espera o lock do dpkg e mantém os conffiles alterados
- **claude**: instala o Claude Code pelos repositórios assinados
- **update**: confere a assinatura ed25519 do pacote antes de atualizar
- **wallpaper**: copia o fundo da tela de login sem seguir links do usuário
- **runner**: lê a origem do CopiarArquivo com as permissões do usuário
- **mirrors**: mantém o security.ubuntu.com e prefere mirrors com HTTPS
- **php**: configura o repositório da Microsoft com a chave conferida
- **ovpn**: só apaga a VPN anterior depois de importar a nova
- **gnome,kde**: guarda a configuração do usuário antes de alterá-la
- **mozilla**: grava o repositório novo antes de remover o do outro formato
- **runner**: grava arquivos de forma atômica e com backup do anterior
- **kde**: volta o plasmashell mesmo depois do cancelamento
- **tui**: cancela e espera a execução ao receber SIGTERM ou SIGHUP
- **aur**: instala do AUR pelo makepkg, sem sudoers, com PKGBUILD fixado
- **aur**: remove no início o sudoers que sobrou de execução interrompida
- **runlog**: cria os logs sem seguir links e muda o dono pelo descritor

### Refactor

- **plataforma**: usa a lista de cada distribuição e remove as variantes
- **plataforma**: declara cada distribuição e escolhe a do sistema
- **distro**: declara a lista explícita de módulos de cada distribuição
- **core**: adiciona Trocar e Sem para listas derivadas de módulos
- **pins**: move os commits fixados para internal/pins
- **distro**: move os módulos de desenvolvimento para as distribuições
- **distro**: move os módulos de rede para as distribuições
- **distro**: move os aplicativos para as distribuições
- **comum**: extrai a configuração do Solaar para comum/solaar
- **comum**: extrai o download de releases do GitHub para comum/release
- **distro**: move os temas Yaru para as distribuições
- **distro**: move o Firefox e o Thunderbird para as distribuições
- **distro**: move as ferramentas de terminal e o shell para as distribuições
- **repo**: move os fingerprints das chaves para comum/repo
- **distro**: move a atualização, a limpeza e os mirrors para as distribuições
- **silverblue**: move a box e as camadas para distro/silverblue
- **cinnamon**: move os módulos do Cinnamon para desktop/cinnamon
- **kde**: move os módulos do KDE para desktop/kde
- **gnome**: move os módulos do GNOME para desktop/gnome
- **comum**: extrai usuário, gvariant, flatpak e menu de apps
- **repo**: move as chaves conferidas, o .repo e o AUR para comum/repo
- **pacotes**: move os gerenciadores de pacotes para comum/pacotes
- **core**: extrai os tipos dos módulos para o pacote core
- **sysinfo**: adiciona o codinome da versão do repositório da Microsoft
- **runner**: adiciona CopiarArquivo, que copia como root sem seguir links

## v3.12.0 (2026-12-14)

### Feat

- **modules**: adiciona os applets de lock keys e KDE Connect no Cinnamon
- **modules**: troca o Gradia pelo Flameshot nos atalhos do Cinnamon

## v3.11.0 (2026-12-14)

### Feat

- **modules**: adiciona o Velocitty às alternativas de terminal
- **modules**: aceita as fontes deb822 do Mint nos mirrors

## v3.10.1 (2026-12-14)

### Fix

- **modules**: adiciona o sufixo :flatpak nos favoritos do menu do Cinnamon

## v3.10.0 (2026-12-14)

### Feat

- **modules**: usa os apps de programação nos favoritos do menu do Cinnamon
- **modules**: fixa os favoritos na barra de tarefas do Cinnamon

### Fix

- **modules**: mostra no Cinnamon os apps marcados só para o GNOME

## v3.9.0 (2026-12-13)

### Feat

- **modules**: troca o tea pelo gitea cli (gt)

## v3.8.0 (2026-12-13)

### Feat

- **atalhos**: adiciona super+l para bloquear a tela no cinnamon

### Fix

- **sysinfo**: atualiza as versões suportadas
- atualiza o Go para 1.27.5 (GO-2026-7052, GO-2026-7051, GO-2026-7049, GO-2026-7038)
- **atalhos**: libera o super+l do looking glass no cinnamon

## v3.7.0 (2026-12-03)

### Feat

- **modules**: instala o artcraft launcher como appimage

## v3.6.0 (2026-12-03)

### Feat

- **modules**: copia a configuração do claude code de Claude/
- **modules**: adiciona o suporte ao fedora silverblue
- **runner**: executa comandos dentro da distrobox
- **sysinfo**: detecta o fedora silverblue

## v3.5.0 (2026-11-18)

### Feat

- **modules**: aplica o papel de parede na tela de bloqueio e de login do kde
- **modules**: atalho de emojis e bordas da tela desativadas no kde

## v3.4.1 (2026-11-16)

### Fix

- **modules**: evita ficar sem painéis quando a parada do plasma falha

## v3.4.0 (2026-11-16)

### Feat

- **sysinfo**: adiciona o suporte ao kubuntu
- **modules**: volume de 2 em 2% no kde

### Fix

- **scripts**: corrige o aviso do shellcheck no exportar-painel-kde

## v3.3.0 (2026-11-15)

### Feat

- **modules**: recria o painel do plasma no kde

## v3.2.0 (2026-11-15)

### Feat

- **modules**: adiciona o fedora kde plasma
- **sysinfo**: aceita o fedora kde plasma
- **modules**: adiciona a família arch e as variantes do kde plasma
- **sysinfo**: detecta o cachyos com kde plasma e gnome
- **aparencia**: não altera o tema no linux mint e no zorin os
- **aparencia**: ativa os botões de minimizar e maximizar no fedora
- **gnome**: ativa as extensões que vêm com o zorin os
- **modules**: adiciona variantes do linux mint (cinnamon e nemo)
- **sysinfo**: detecta o linux mint cinnamon e o zorin os core

### Fix

- **runner**: roda os scripts do usuário sempre no bash
- **modules**: usa a versão base do ubuntu nos derivados

## v3.1.2 (2026-11-14)

### Fix

- atualiza o Go para 1.27.4 (GO-2026-6859)

## v3.1.1 (2026-11-08)

### Fix

- **gnome**: atualiza a Now Pill para a 2.0.0 e corrige o UUID dela

## v3.1.0 (2026-11-07)

### Feat

- **fedora**: libera o suporte ao Fedora Workstation
- **fedora**: adiciona as variantes dos módulos de GNOME e aparência
- **fedora**: adiciona as variantes dos módulos de Rede e virtualização
- **fedora**: adiciona as variantes dos módulos de Desenvolvimento
- **fedora**: adiciona as variantes dos módulos de Aplicativos
- **fedora**: adiciona as variantes dos módulos de Sistema e Terminal
- **sysinfo**: reconhece o Fedora Workstation e confirma versões não testadas

### Refactor

- **modules**: mantém a consulta do apt-cache depois da mensagem
- **modules**: deixa a importação da chave RPM para o dnf
- **modules**: prepara os módulos para variantes por distribuição
- **runner**: permite trocar a máquina consultada pelo dry-run

## v3.0.0 (2026-11-06)

### BREAKING CHANGE

- o módulo docker deixa de existir (use podman) e o
Docker não é mais instalado; Node, Rust e Ruby passam a vir do mise.

### Feat

- troca o Docker pelo Podman e usa o mise para Node, pnpm, Rust e Ruby

## v2.0.1 (2026-11-04)

### Fix

- atualiza versões fixadas

## v2.0.0 (2026-10-25)

### BREAKING CHANGE

- os IDs de módulo de --modules/--skip mudaram:
repositorios, pacotes_base, ambiente_usuario, chrome_gcm, php_extensoes,
rust_tools, temas_icones e vscode_nautilus deram lugar a ferramentas,
shell, firefox_thunderbird, chrome, git_gcm, docker, vscode, go, node,
php_sqlserver, rust, firewall, temas_yaru e nautilus.
- Fedora, RHEL/AlmaLinux, Arch, Debian, derivados do Ubuntu
e Ubuntu anterior ao 22.04 não são mais suportados.
- Cinnamon e KDE Plasma não são mais suportados, e a flag
--cinnamon-dir foi removida.

### Feat

- sincroniza as variantes do tema Yaru com os apps Flatpak
- instala o Go (pacote golang)
- suporte apenas ao Ubuntu
- remove o suporte ao Cinnamon e ao KDE Plasma

### Refactor

- reorganiza os módulos em grupos autocontidos

## v1.12.0 (2026-10-25)

### Feat

- gravação de tela com o vokoscreenNG no Shift+Super+R (Cinnamon)
- Flameshot no lugar do Gradia para capturas no Cinnamon

## v1.11.1 (2026-10-25)

### Fix

- captura de área do Gradia e gravação de tela no Cinnamon

## v1.11.0 (2026-10-25)

### Feat

- suporte ao Cinnamon (atalhos, preferências e painel)

## v1.10.0 (2026-10-23)

### Feat

- instala o Gitea CLI (tea) junto das ferramentas de terminal

## v1.9.1 (2026-10-21)

### Fix

- atualiza versões fixadas

## v1.9.0 (2026-10-21)

### Feat

- instala Ruby, Bundler e Jekyll sem precisar de sudo

### Fix

- atualiza o Go para 1.27.3 (GO-2026-6809)

## v1.8.0 (2026-10-21)

### Feat

- nomes das pastas do menu de apps seguem o idioma do sistema
- fixa os favoritos e organiza o menu de apps do GNOME em pastas
- instala o cargo-update junto com eza e topgrade
- verifica se há versão nova e oferece atualizar ao iniciar

## v1.7.0 (2026-10-20)

### Feat

- verifica se há versão nova e oferece atualizar ao iniciar
- avisa por PR quando há versão nova dos pins

## v1.6.0 (2026-10-20)

### Feat

- endurece a segurança da instalação

## v1.5.0 (2026-10-17)

### Feat

- adiciona ferramentas de terminal, deploy-dev, atalhos do GNOME e Now Bar

## v1.4.0 (2026-10-11)

### Feat

- instala, ativa e configura extensões do GNOME

## v1.3.0 (2026-10-11)

### Feat

- usa o repositório da Microsoft do Ubuntu 26.04 (resolute)

## v1.2.1 (2026-10-11)

### Fix

- mostra o tamanho de imagens pequenas em KB

## v1.2.0 (2026-10-11)

### Feat

- TUI oferece o usuário detectado ou outro usuário
- detecta o usuário que executou o sudo
- escolha e aplicação do papel de parede na TUI

### Fix

- scripts como usuário usam a sessão D-Bus dele

## v1.1.1 (2026-10-11)

### Fix

- autostart do Solaar inicia oculto (-w hide)
- verifica a chave da Mozilla sem depender do ~/.gnupg do root

## v1.1.0 (2026-10-11)

### Feat

- instala Firefox e Thunderbird via repositório da Mozilla no Ubuntu

## v1.0.0 (2026-10-11)

### BREAKING CHANGE

- lib/, modules/*.sh e config.sh foram removidos; o
setup.sh agora baixa e executa o binário da última release. Falhas em
um módulo não abortam mais a execução inteira (só os dependentes são
pulados), exceto com --fail-fast.

### Feat

- reescreve o post-install em Go com TUI
- install nautilus-copypath extension alongside vscode_nautilus
- add com.rtosta.zapzap to Flatpak lists for KDE and GTK environments
- add Arch Linux support with Chaotic-AUR and yay integration
- adiciona verificação para contas de domínio antes de trocar o shell padrão
- adiciona suporte para verificar seleção de módulos antes da instalação via Snap
- adiciona suporte a dependências entre módulos no registro
- otimiza downloads paralelos para instalação do Chrome, GCM e configurações do usuário
- atualiza módulo de importação OpenVPN para usar diretório OVPN e adiciona README
- adiciona scripts para instalação de aplicativos via Snap e extensão do VSCode no gerenciador de arquivos
- otimiza seleção de espelhos para APT no Ubuntu com verificação de velocidade
- otimiza seleção de espelhos para APT no Ubuntu com verificação de velocidade
- atualiza comando de instalação do virt-manager para usar qemu-system-x86 no Ubuntu
- adiciona funcionalidade de logging em arquivos para scripts de instalação e migração
- adiciona módulo para instalação do virt-manager (QEMU/KVM) e suas dependências
- adiciona script de limpeza final para remoção de pacotes órfãos e limpeza de cache
- remove Remmina da lista de aplicativos instalados via Snap e atualiza a documentação
- atualiza documentação e lógica de migração para Snap, exclui Heroic Games Launcher
- adiciona suporte à migração de apps para Snap no Ubuntu e implementa instalação via Snap
- adiciona script de limpeza final para remoção de pacotes órfãos e limpeza de cache
- adiciona suporte a repositório de fallback para Ubuntu 24.04 e inclui plugin Snap no gnome-software
- atualiza comandos de instalação para usar 'apt' em vez de 'apt-get' em scripts de configuração
- atualiza lógica de instalação do Solaar, ajusta comentários e simplifica configuração de regras UDEV
- aprimora suporte a ambientes de desktop, adiciona lógica para instalação de Flatpaks e configurações específicas para KDE e GNOME
- aprimora detecção de sistema operacional para incluir suporte a derivados do Ubuntu e atualiza instalação de pacotes base
- atualiza scripts de instalação e configuração, adiciona suporte para Solaar via Flatpak e ajusta autostart
- adiciona módulo para importação de perfis OpenVPN e módulo de limpeza final
- adiciona novos módulos para instalação de Tailscale, extensões PHP, Chrome, Bitwarden, temas e ícones, ambiente do usuário, ferramentas Rust, Claude Code e extensão do VSCode no Nautilus
- atualiza README e adiciona novos módulos para instalação de Flatpaks de jogos, Rust e Claude Code
- adiciona scripts para instalação e configuração de extensões PHP, Chrome, Bitwarden, temas e ícones, ambiente do usuário e limpeza final
- atualiza README e adiciona novos módulos para instalação de ferramentas Rust, Claude Code e extensão do VSCode no Nautilus
- add post-installation setup script for Linux workstations

### Fix

- use --locked on cargo install for reproducible builds
- remove com.mikrotik.WinBox from GTK Flatpak list
- normalize line endings in .gitignore and README.md

### Refactor

- remove Snap migration script and clean up related code
- transfere a responsabilidade de configurar os dotfiles para um script indepedente
