package modules

import (
	"github.com/vinicgobbi/post-install/internal/comum/dev"
	"github.com/vinicgobbi/post-install/internal/distro/cachyos"
	"github.com/vinicgobbi/post-install/internal/distro/fedora"
	"github.com/vinicgobbi/post-install/internal/distro/silverblue"
	"github.com/vinicgobbi/post-install/internal/distro/ubuntu"
	"github.com/vinicgobbi/post-install/internal/pins"
)

var rust = comVariantes(ubuntu.Rust(), Module{
	Arch:       comoVariante(cachyos.Rust()),
	Fedora:     comoVariante(fedora.Rust()),
	Silverblue: &Variante{Box: true},
})

var gitGCM = comVariantes(ubuntu.GitGCM(), Module{
	Arch:       comoVariante(cachyos.GitGCM()),
	Fedora:     comoVariante(fedora.GitGCM()),
	Silverblue: &Variante{Box: true},
})

// O Podman roda sem daemon e sem root: não há grupo com poder de root como o
// "docker", mas o usuário precisa de uma faixa de UIDs/GIDs subordinados
// (/etc/subuid e /etc/subgid) para o modo rootless.
var podman = comVariantes(ubuntu.Podman(), Module{
	Arch:       comoVariante(cachyos.Podman()),
	Fedora:     comoVariante(fedora.Podman()),
	Silverblue: comoVariante(silverblue.Podman()),
})

var vscode = comVariantes(ubuntu.VSCode(), Module{
	Arch:   comoVariante(cachyos.VSCode(pins.AUR)),
	Fedora: comoVariante(fedora.VSCode()),
	// Na box, exportado para o menu de apps e como o comando "code" do host.
	Silverblue: &Variante{
		Desc: "VSCode pelo repositório oficial da Microsoft, na box " + silverblue.NomeBox + ", exportado para o menu de apps e como o comando code do host",
		Box:  true,
		Run: func(c *Ctx) error {
			return step(func() error { return fedora.InstalarVSCode(c) }, func() error { return silverblue.ExportarVSCode(c) })
		},
	},
})

var golang = comVariantes(ubuntu.Go(), Module{
	Arch:       comoVariante(cachyos.Go()),
	Fedora:     comoVariante(fedora.Go()),
	Silverblue: &Variante{Desc: "Go pelo pacote golang do Fedora, na box " + silverblue.NomeBox, Box: true},
})

var node = comVariantes(dev.Node(), Module{
	Arch:       &Variante{},
	Fedora:     &Variante{},
	Silverblue: &Variante{Box: true},
})

var phpSQLServer = comVariantes(ubuntu.PHPSQLServer(), Module{
	Arch:       comoVariante(cachyos.PHPSQLServer(pins.AUR)),
	Fedora:     comoVariante(fedora.PHPSQLServer()),
	Silverblue: &Variante{Box: true},
})

var ruby = comVariantes(ubuntu.Ruby(), Module{
	Arch:       comoVariante(cachyos.Ruby()),
	Fedora:     comoVariante(fedora.Ruby()),
	Silverblue: &Variante{Box: true},
})

// O mise vem do repositório oficial dele: pelo extrepo no Ubuntu 22.04 e
// 24.04, e pela PPA jdxcode/mise do 26.04 em diante, como manda a
// documentação (https://mise.jdx.dev/installing-mise.html). No Mint e no
// Zorin com base anterior à 26.04, o extrepo não reconhece a distribuição
// (ele procura os dados pelo ID do os-release), então o repositório APT
// entra direto, como a mesma documentação mostra para o apt.
var mise = comVariantes(ubuntu.Mise(), Module{
	Arch:   comoVariante(cachyos.Mise()),
	Fedora: comoVariante(fedora.Mise()),
	// Na box, a ativação vai para o .zshrc/.bashrc da home dela.
	Silverblue: &Variante{
		Desc: "Gerenciador de versões de ferramentas (Node, pnpm, Ruby, Rust...) pelo repositório oficial, na box " + silverblue.NomeBox + ", ativado no .zshrc e no .bashrc dela",
		Box:  true,
	},
})

var claudeCode = comVariantes(ubuntu.ClaudeCode(), Module{
	Arch:       comoVariante(cachyos.ClaudeCode()),
	Fedora:     comoVariante(fedora.ClaudeCode()),
	Silverblue: &Variante{Box: true},
})

var deployDev = comVariantes(dev.DeployDev(), Module{
	Arch:       &Variante{},
	Fedora:     &Variante{},
	Silverblue: &Variante{Box: true},
})
