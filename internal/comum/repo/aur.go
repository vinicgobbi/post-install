package repo

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/vinicgobbi/post-install/internal/core"
)

// Pin é o repositório de um PKGBUILD do AUR e o commit fixado dele.
type Pin struct{ Repo, Commit string }

// InstalarAUR instala pacotes do AUR, na ordem dada (as dependências do AUR
// antes de quem depende delas), sem dar ao usuário nenhum poder de root:
//
//  1. o PKGBUILD é clonado como o usuário, no commit fixado em pins (o PR
//     do pins.yml que atualiza o commit é a revisão do PKGBUILD);
//  2. as dependências de compilação e de execução do .SRCINFO que faltarem
//     são instaladas como root, dos repositórios oficiais;
//  3. o makepkg compila como o usuário (ele não roda como root), sem -s;
//  4. os pacotes gerados são copiados para o diretório de trabalho do root e
//     instalados de lá com o pacman -U.
func InstalarAUR(c *core.Ctx, pins map[string]Pin, pkgs ...string) error {
	if err := c.Pacotes.Instalar(c, nil, "base-devel", "git"); err != nil {
		return err
	}
	for _, p := range pkgs {
		if err := instalarPacoteAUR(c, pins, p); err != nil {
			return fmt.Errorf("%s (AUR): %w", p, err)
		}
	}
	return nil
}

func instalarPacoteAUR(c *core.Ctx, pins map[string]Pin, pkg string) error {
	pin, ok := pins[pkg]
	if !ok {
		return fmt.Errorf("sem commit fixado em pins.go")
	}
	dir := c.Temp("aur-" + pkg)
	src := dir + "/src"
	c.Log.Infof("Instalando %s do AUR (PKGBUILD no commit %s, compilado como %s)...", pkg, pin.Commit[:7], c.User)
	err := step(
		// Só o usuário entra na pasta da compilação.
		func() error { return c.Run("install", "-d", "-m", "0700", "-o", c.User, dir) },
		func() error { return c.AsUser("set -e\n" + ClonarFixado(pin.Repo, pin.Commit, shQuote(src))) },
		func() error {
			if versaoAURInstalada(c, pkg, src+"/.SRCINFO") {
				c.Log.Infof("%s já está instalado na versão do commit fixado.", pkg)
				return errJaInstalado
			}
			return nil
		},
		func() error { return dependenciasAUR(c, pkg, src+"/.SRCINFO") },
		func() error {
			return c.AsUser("set -e\ncd " + shQuote(src) + "\nmakepkg --noconfirm --nocheck\nmakepkg --packagelist > " + shQuote(dir+"/pacotes") + "\n")
		},
		func() error { return instalarPacotesAUR(c, pkg, dir+"/pacotes") },
	)
	if errors.Is(err, errJaInstalado) {
		return nil
	}
	return err
}

// errJaInstalado interrompe os passos do AUR quando não há o que compilar.
var errJaInstalado = errors.New("já instalado")

// versaoAURInstalada diz se o pacote já está instalado exatamente na versão
// do .SRCINFO (epoch:pkgver-pkgrel), para a reexecução não recompilar.
func versaoAURInstalada(c *core.Ctx, pkg, srcinfo string) bool {
	if c.DryRun {
		return false
	}
	b, err := c.ReadFile(srcinfo)
	if err != nil {
		return false
	}
	out, err := c.Output("pacman", "-Q", pkg)
	if err != nil {
		return false
	}
	campos := strings.Fields(out)
	return len(campos) == 2 && campos[1] == VersaoSRCINFO(string(b))
}

// VersaoSRCINFO monta a versão do pacote como o pacman a mostra.
func VersaoSRCINFO(conteudo string) string {
	kv := map[string]string{}
	for _, linha := range strings.Split(conteudo, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(linha), " = "); ok {
			if _, visto := kv[k]; !visto {
				kv[k] = v
			}
		}
	}
	v := kv["pkgver"] + "-" + kv["pkgrel"]
	if e := kv["epoch"]; e != "" && e != "0" {
		v = e + ":" + v
	}
	return v
}

// dependenciasAUR instala, dos repositórios oficiais, as dependências do
// .SRCINFO que ainda não estão satisfeitas (pacman -T). As do AUR já devem
// ter sido instaladas antes, pela ordem passada a InstalarAUR.
func dependenciasAUR(c *core.Ctx, pkg, srcinfo string) error {
	if c.DryRun {
		c.Log.Infof("[dry-run] instalar as dependências de %s que faltarem (pacman -S --needed --asdeps)", srcinfo)
		return nil
	}
	b, err := c.ReadFile(srcinfo)
	if err != nil {
		return err
	}
	deps, err := DepsSRCINFO(string(b))
	if err != nil || len(deps) == 0 {
		return err
	}
	// O -T lista as que faltam (e sai com 127 se faltar alguma).
	out, _ := c.Output("pacman", append([]string{"-T"}, deps...)...)
	faltam := strings.Fields(out)
	if len(faltam) == 0 {
		return nil
	}
	c.Log.Infof("Instalando as dependências de %s: %s", pkg, strings.Join(faltam, " "))
	return c.Run("pacman", append([]string{"-S", "--needed", "--noconfirm", "--asdeps"}, faltam...)...)
}

// reNomePacote é o que um nome de dependência pode ter: o .SRCINFO vem de
// uma pasta do usuário, e um nome começando com "-" viraria opção do pacman.
var reNomePacote = regexp.MustCompile(`^[A-Za-z0-9@_+][A-Za-z0-9@._+-]*$`)

// DepsSRCINFO devolve as dependências de execução e de compilação (sem as
// de teste: o makepkg roda com --nocheck) do .SRCINFO, para x86_64, sem as
// restrições de versão.
func DepsSRCINFO(conteudo string) ([]string, error) {
	var out []string
	for _, linha := range strings.Split(conteudo, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(linha), " = ")
		if !ok {
			continue
		}
		switch k {
		case "depends", "makedepends", "depends_x86_64", "makedepends_x86_64":
		default:
			continue
		}
		nome := v
		if i := strings.IndexAny(v, "<>="); i >= 0 {
			nome = v[:i]
		}
		if !reNomePacote.MatchString(nome) {
			return nil, fmt.Errorf("dependência inválida no .SRCINFO: %q", v)
		}
		if !slices.Contains(out, nome) {
			out = append(out, nome)
		}
	}
	return out, nil
}

// instalarPacotesAUR instala os pacotes que o makepkg gerou (a lista do
// --packagelist, sem o de símbolos de depuração). Eles estão numa pasta do
// usuário: são copiados antes, sem seguir links, para o diretório de trabalho
// do root, e o pacman instala as cópias.
func instalarPacotesAUR(c *core.Ctx, pkg, lista string) error {
	if c.DryRun {
		c.Log.Infof("[dry-run] pacman -U --noconfirm <pacotes de %s, copiados para %s>", lista, c.WorkDir)
		return nil
	}
	b, err := c.ReadFile(lista)
	if err != nil {
		return err
	}
	var copias []string
	for _, p := range strings.Fields(string(b)) {
		base := filepath.Base(p)
		if !strings.HasPrefix(base, pkg+"-") || strings.HasPrefix(base, pkg+"-debug-") {
			continue
		}
		copia := c.Temp("pacote-" + base)
		if err := c.CopiarArquivo(p, copia, 0o644); err != nil {
			return err
		}
		copias = append(copias, copia)
	}
	if len(copias) == 0 {
		return fmt.Errorf("o makepkg não gerou o pacote %s", pkg)
	}
	return c.Run("pacman", append([]string{"-U", "--noconfirm"}, copias...)...)
}
