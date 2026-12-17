// Package update confere se há uma release mais nova do post-install no
// GitHub e, se o usuário quiser, substitui o binário (e, quando ele roda de
// dentro do pacote da release, também Config/, Wallpapers/ e os
// READMEs) pela versão nova. O processo atual continua com a versão antiga: é preciso
// executar de novo depois de atualizar.
package update

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/vinicgobbi/post-install/internal/core"
)

const (
	repo   = "vinicgobbi/post-install"
	pacote = "post-install-linux-amd64.tar.gz"
	// maxArquivo limita cada arquivo extraído (o maior hoje é um papel de
	// parede 4K de poucos MB), para um pacote adulterado não lotar o disco.
	maxArquivo = 256 << 20
)

// Release é uma versão nova disponível.
type Release struct {
	Tag    string
	url    string // .tar.gz da release
	sumURL string // .sha256 do .tar.gz
	sigURL string // .sig do .tar.gz (assinatura ed25519, veja assinatura.go)
	digest string // SHA-256 calculado pelo GitHub no upload (pode faltar)
}

// semDowngrade recusa redirecionamentos de https:// para http://.
func semDowngrade(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("redirecionamentos demais")
	}
	if req.URL.Scheme != "https" {
		return fmt.Errorf("redirecionamento inseguro para %s", req.URL)
	}
	return nil
}

var client = &http.Client{CheckRedirect: semDowngrade}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "post-install")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: HTTP %d", url, resp.StatusCode)
	}
	return resp, nil
}

// Check devolve a última release se ela for mais nova que atual, ou nil se
// não houver nada novo. Builds locais (versão "dev" ou fora do formato
// vX.Y.Z) não são conferidos.
func Check(ctx context.Context, atual string) (*Release, error) {
	if _, ok := parseVersao(atual); !ok {
		return nil, nil
	}
	resp, err := get(ctx, "https://api.github.com/repos/"+repo+"/releases/latest")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rel); err != nil {
		return nil, err
	}
	if !Newer(rel.Tag, atual) {
		return nil, nil
	}
	r := &Release{Tag: rel.Tag}
	for _, a := range rel.Assets {
		switch a.Name {
		case pacote:
			r.url = a.URL
			r.digest, _ = strings.CutPrefix(a.Digest, "sha256:")
		case pacote + ".sha256":
			r.sumURL = a.URL
		case pacote + ".sig":
			r.sigURL = a.URL
		}
	}
	if r.url == "" || r.sumURL == "" || r.sigURL == "" {
		return nil, fmt.Errorf("a release %s não tem %s, o .sha256 e a assinatura (.sig) dele", rel.Tag, pacote)
	}
	return r, nil
}

// parseVersao lê "vX.Y.Z" (o "v" é opcional).
func parseVersao(v string) ([3]int, bool) {
	var out [3]int
	partes := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(partes) != 3 {
		return out, false
	}
	for i, p := range partes {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Newer diz se a versão a é maior que b (ambas no formato vX.Y.Z).
func Newer(a, b string) bool {
	va, ok1 := parseVersao(a)
	vb, ok2 := parseVersao(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range va {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

// Apply baixa a release, confere o SHA-256 e substitui o executável exe. Se
// exe estiver dentro da estrutura do pacote da release (com Config/ ao lado,
// ou a GNOME/ das versões até a 4.0.0), atualiza também Config/, Wallpapers/,
// README.md, OVPN/README.md e
// Claude/README.md — os .ovpn, a configuração do Claude e os logs nunca são
// tocados. Os arquivos novos ficam com o dono do
// executável atual (o programa roda como root, mas o pacote é do usuário).
func Apply(ctx context.Context, r *Release, exe string) error {
	base := filepath.Dir(exe)
	info, err := os.Stat(exe)
	if err != nil {
		return err
	}
	uid, gid := -1, -1
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		uid, gid = int(st.Uid), int(st.Gid)
	}
	completo := isDir(filepath.Join(base, "Config")) || isDir(filepath.Join(base, pastaAntiga))

	// Tudo é preparado num diretório temporário na mesma pasta (mesmo
	// sistema de arquivos, para o rename final ser atômico) e só então
	// movido para o lugar, com o binário por último.
	stage, err := os.MkdirTemp(base, ".post-install-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	tgz := filepath.Join(stage, pacote)
	if err := baixar(ctx, r.url, tgz); err != nil {
		return err
	}
	sha, err := conferir(ctx, r, tgz)
	if err != nil {
		return err
	}
	sig, err := lerPequeno(ctx, r.sigURL)
	if err != nil {
		return fmt.Errorf("baixando a assinatura: %w", err)
	}
	if err := conferirAssinatura(chavePublica, r.Tag, sha, sig); err != nil {
		return err
	}
	arquivos, err := extrair(tgz, filepath.Join(stage, "pacote"), completo)
	if err != nil {
		return err
	}
	if _, ok := arquivos["post-install"]; !ok {
		return errors.New("o pacote da release não contém o binário")
	}

	config := false
	for rel, origem := range arquivos {
		if rel == "post-install" {
			continue
		}
		if err := moverPara(base, rel, origem, 0o644, uid, gid); err != nil {
			return err
		}
		config = config || strings.HasPrefix(rel, "Config/")
	}
	if config {
		removerPastaAntiga(base)
	}
	return moverPara(base, filepath.Base(exe), arquivos["post-install"], 0o755, uid, gid)
}

// pastaAntiga é a pasta das versões até a 4.0.0, que guardava os arquivos
// de configuração que hoje ficam em Config/.
const pastaAntiga = "GNOME"

// removerPastaAntiga apaga a GNOME/ depois que a Config/ chegou: só os
// arquivos que o pacote punha lá (pelo nome, em core.NomesAntigos), sem
// seguir links, e a pasta, se ficar vazia. Um arquivo que o usuário tenha
// posto lá fica, com a pasta. Com a GNOME/ trocada por um link, nada é
// apagado. Uma falha aqui não desfaz a atualização: a Config/ já chegou, e
// a GNOME/ não é mais lida.
func removerPastaAntiga(base string) {
	fd, err := syscall.Open(base, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return
	}
	defer syscall.Close(fd)
	antiga, err := syscall.Openat(fd, pastaAntiga, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return
	}
	for _, nome := range core.NomesAntigos {
		// O unlinkat apaga o próprio arquivo (ou link), sem seguir.
		_ = syscall.Unlinkat(antiga, nome)
	}
	syscall.Close(antiga)
	// O rmdir não segue um link no último nome do caminho, e só apaga a
	// pasta vazia.
	_ = syscall.Rmdir(filepath.Join(base, pastaAntiga))
}

// moverPara põe origem em base/rel. As pastas do caminho são abertas uma a
// uma, a partir de base, sem seguir links (e criadas, com o dono uid/gid, se
// faltarem): quem pode escrever na pasta do pacote (o dono dele) não
// consegue, trocando Config/ por um link, fazer o root gravar em outro lugar.
func moverPara(base, rel, origem string, perm os.FileMode, uid, gid int) error {
	pastas := strings.Split(filepath.ToSlash(filepath.Dir(rel)), "/")
	if pastas[0] == "." {
		pastas = nil
	}
	fd, err := syscall.Open(base, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return &os.PathError{Op: "open", Path: base, Err: err}
	}
	defer func() { syscall.Close(fd) }()
	atual := base
	for _, p := range pastas {
		atual = filepath.Join(atual, p)
		if err := syscall.Mkdirat(fd, p, 0o755); err == nil {
			if uid >= 0 {
				if err := syscall.Fchownat(fd, p, uid, gid, atSymlinkNoFollow); err != nil {
					return &os.PathError{Op: "chown", Path: atual, Err: err}
				}
			}
		} else if err != syscall.EEXIST {
			return &os.PathError{Op: "mkdir", Path: atual, Err: err}
		}
		proximo, err := syscall.Openat(fd, p, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err != nil {
			if err == syscall.ELOOP || err == syscall.ENOTDIR {
				return fmt.Errorf("%s não é uma pasta (um link?): atualização recusada", atual)
			}
			return &os.PathError{Op: "open", Path: atual, Err: err}
		}
		syscall.Close(fd)
		fd = proximo
	}
	if err := os.Chmod(origem, perm); err != nil {
		return err
	}
	if uid >= 0 {
		if err := os.Chown(origem, uid, gid); err != nil {
			return err
		}
	}
	// O renameat troca o próprio destino, mesmo que ele seja um link.
	if err := syscall.Renameat(atFDCWD, origem, fd, filepath.Base(rel)); err != nil {
		return &os.LinkError{Op: "rename", Old: origem, New: filepath.Join(atual, filepath.Base(rel)), Err: err}
	}
	return nil
}

// Constantes do Linux que o pacote syscall não exporta com nome.
const (
	atFDCWD           = -0x64 // AT_FDCWD
	atSymlinkNoFollow = 0x100 // AT_SYMLINK_NOFOLLOW
)

func baixar(ctx context.Context, url, dest string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	resp, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 1<<30)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// lerPequeno baixa um arquivo pequeno da release (.sha256, .sig).
func lerPequeno(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := get(ctx, url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return string(body), err
}

// conferir compara o SHA-256 do pacote com o .sha256 publicado na release e
// com o digest que o GitHub calculou no upload, e devolve o SHA-256.
func conferir(ctx context.Context, r *Release, tgz string) (string, error) {
	body, err := lerPequeno(ctx, r.sumURL)
	if err != nil {
		return "", err
	}
	campos := strings.Fields(body)
	if len(campos) == 0 {
		return "", errors.New("arquivo .sha256 da release vazio")
	}
	got, err := Sha256Arquivo(tgz)
	if err != nil {
		return "", err
	}
	for _, want := range []string{campos[0], r.digest} {
		if want != "" && !strings.EqualFold(got, want) {
			return "", fmt.Errorf("SHA-256 do pacote (%s) não confere com o da release (%s)", got, want)
		}
	}
	return got, nil
}

// Sha256Arquivo devolve o SHA-256 (hex) de um arquivo.
func Sha256Arquivo(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// permitido diz se um caminho do pacote (relativo a "post-install/") deve
// ser atualizado.
func permitido(rel string, completo bool) bool {
	if rel == "post-install" {
		return true
	}
	if !completo {
		return false
	}
	return rel == "README.md" || rel == "OVPN/README.md" || rel == "Claude/README.md" ||
		strings.HasPrefix(rel, "Config/") || strings.HasPrefix(rel, "Wallpapers/")
}

// extrair descompacta os arquivos permitidos do pacote em dir e devolve
// caminho relativo -> arquivo extraído. Só arquivos regulares; links,
// caminhos absolutos ou com ".." são ignorados.
func extrair(tgz, dir string, completo bool) (map[string]string, error) {
	f, err := os.Open(tgz)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	out := map[string]string{}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		rel, ok := strings.CutPrefix(path.Clean(h.Name), "post-install/")
		if !ok || rel == "" || strings.HasPrefix(rel, "../") || path.IsAbs(rel) || !permitido(rel, completo) {
			continue
		}
		if h.Size > maxArquivo {
			return nil, fmt.Errorf("%s no pacote é grande demais (%d bytes)", rel, h.Size)
		}
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		w, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(w, io.LimitReader(tr, maxArquivo)); err != nil {
			w.Close()
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		out[rel] = dest
	}
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
