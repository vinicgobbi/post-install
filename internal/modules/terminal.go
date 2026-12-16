package modules

import (
	"github.com/vinicgobbi/post-install/internal/comum/terminal"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/pins"
)

var ferramentas = comVariantes(ubuntu.Ferramentas(), Module{
	Arch:   comoVariante(cachyos.Ferramentas()),
	Fedora: comoVariante(fedora.Ferramentas()),
	Silverblue: &Variante{
		Desc: "git, curl, jq, bat, gh (repositório oficial), gt (Gitea CLI), nmap, pipx, ffmpeg (ffmpeg-free), btop e FUSE 2 para AppImages, na box " + silverblue.NomeBox,
		Box:  true,
	},
})

var shell = comVariantes(terminal.Shell(pins.Dotfiles, "zsh", "git", "curl"), Module{
	// O padrão do CachyOS é o fish; o módulo troca para o zsh como nas outras.
	Arch: comoVariante(terminal.Shell(pins.Dotfiles, "zsh", "git", "curl")),
	// O chsh fica no util-linux, que já vem no Workstation.
	Fedora:     comoVariante(terminal.Shell(pins.Dotfiles, "zsh", "git", "curl", "util-linux")),
	Silverblue: comoVarianteSilverblue(silverblue.Shell(pins.Dotfiles)),
})
