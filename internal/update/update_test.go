package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vinicgobbi/post-install/internal/core"
)

func TestNewer(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"v1.6.0", "v1.5.0", true},
		{"v1.5.1", "v1.5.0", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.10.0", "v1.9.0", true},
		{"v1.5.0", "v1.5.0", false},
		{"v1.4.9", "v1.5.0", false},
		{"v1.6.0", "dev", false},
		{"lixo", "v1.5.0", false},
	}
	for _, tt := range tests {
		if got := Newer(tt.a, tt.b); got != tt.want {
			t.Errorf("Newer(%q, %q) = %v, esperado %v", tt.a, tt.b, got, tt.want)
		}
	}
}

type entrada struct {
	nome, conteudo string
	tipo           byte
}

func montarPacote(t *testing.T, entradas []entrada) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entradas {
		h := &tar.Header{Name: e.nome, Mode: 0o644, Size: int64(len(e.conteudo)), Typeflag: e.tipo}
		if e.tipo == tar.TypeSymlink {
			h.Linkname, h.Size = "/etc/passwd", 0
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if e.tipo == tar.TypeReg {
			if _, err := tw.Write([]byte(e.conteudo)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

var pacoteTeste = []entrada{
	{"post-install/post-install", "binário novo", tar.TypeReg},
	{"post-install/README.md", "readme novo", tar.TypeReg},
	{"post-install/OVPN/README.md", "ovpn readme novo", tar.TypeReg},
	{"post-install/Claude/README.md", "claude readme novo", tar.TypeReg},
	{"post-install/Config/gnome/extensoes.txt", "extensões novas", tar.TypeReg},
	{"post-install/Wallpapers/novo.jpg", "jpg", tar.TypeReg},
	// Nada disto pode ser escrito:
	{"post-install/OVPN/empresa.ovpn", "ovpn falso", tar.TypeReg},
	{"post-install/Claude/CLAUDE.md", "claude falso", tar.TypeReg},
	{"post-install/logs/x.log", "log falso", tar.TypeReg},
	{"post-install/../fora.txt", "fuga", tar.TypeReg},
	{"/etc/cron.d/x", "absoluto", tar.TypeReg},
	{"post-install/GNOME/link", "", tar.TypeSymlink},
}

func TestExtrair(t *testing.T) {
	dir := t.TempDir()
	tgz := filepath.Join(dir, "p.tar.gz")
	if err := os.WriteFile(tgz, montarPacote(t, pacoteTeste), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := extrair(tgz, filepath.Join(dir, "x"), true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"post-install", "README.md", "OVPN/README.md", "Claude/README.md", "Config/gnome/extensoes.txt", "Wallpapers/novo.jpg"}
	if len(got) != len(want) {
		t.Errorf("extrair = %v, esperado só %v", got, want)
	}
	for _, w := range want {
		if _, ok := got[w]; !ok {
			t.Errorf("faltou %s", w)
		}
	}

	// Binário solto, fora do pacote: só o binário.
	got, err = extrair(tgz, filepath.Join(dir, "y"), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["post-install"]; len(got) != 1 || !ok {
		t.Errorf("extrair sem pacote completo = %v", got)
	}
}

// chaveTeste troca a chave pública por uma gerada no teste e devolve a
// privada.
func chaveTeste(t *testing.T) string {
	t.Helper()
	privada, publica, err := GerarChave()
	if err != nil {
		t.Fatal(err)
	}
	antiga := chavePublica
	chavePublica = publica
	t.Cleanup(func() { chavePublica = antiga })
	return privada
}

func TestApply(t *testing.T) {
	tgz := montarPacote(t, pacoteTeste)
	soma := sha256.Sum256(tgz)
	hash := hex.EncodeToString(soma[:])
	privada := chaveTeste(t)
	assinatura, err := Assinar(privada, "v9.9.9", hash)
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pacote":
			w.Write(tgz)
		case "/sha256":
			w.Write([]byte(hash + "  " + pacote + "\n"))
		case "/sig":
			w.Write([]byte(assinatura + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	antigo := client
	client = srv.Client()
	defer func() { client = antigo }()

	base := t.TempDir()
	for nome, conteudo := range map[string]string{
		"post-install":               "binário velho",
		"Config/gnome/extensoes.txt": "extensões velhas",
		"OVPN/empresa.ovpn":          "meu perfil",
		"Claude/CLAUDE.md":           "minhas instruções",
		"logs/setup.log":             "meu log",
	} {
		p := filepath.Join(base, nome)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(conteudo), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	rel := &Release{Tag: "v9.9.9", url: srv.URL + "/pacote", sumURL: srv.URL + "/sha256", sigURL: srv.URL + "/sig", digest: hash}
	if err := Apply(context.Background(), rel, filepath.Join(base, "post-install")); err != nil {
		t.Fatal(err)
	}
	for nome, want := range map[string]string{
		"post-install":               "binário novo",
		"Config/gnome/extensoes.txt": "extensões novas",
		"Wallpapers/novo.jpg":        "jpg",
		"OVPN/empresa.ovpn":          "meu perfil",
		"Claude/CLAUDE.md":           "minhas instruções",
		"logs/setup.log":             "meu log",
	} {
		got, err := os.ReadFile(filepath.Join(base, nome))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q (%v), esperado %q", nome, got, err, want)
		}
	}
	if info, _ := os.Stat(filepath.Join(base, "post-install")); info.Mode().Perm() != 0o755 {
		t.Errorf("binário com permissão %o", info.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(base), "fora.txt")); err == nil {
		t.Error("entrada com ../ escreveu fora da pasta")
	}
	if sobras, _ := filepath.Glob(filepath.Join(base, ".post-install-update-*")); len(sobras) > 0 {
		t.Errorf("diretório temporário não removido: %v", sobras)
	}

	// Nada é alterado quando: o SHA-256 não confere; a assinatura é de
	// outra chave (pacote e .sha256 trocados juntos na release); é de outra
	// tag (pacote antigo servido como novo); a versão não tem a chave.
	recusar := func(caso string, mudar func(r *Release) func()) {
		t.Helper()
		r := *rel
		desfazer := mudar(&r)
		defer desfazer()
		os.WriteFile(filepath.Join(base, "post-install"), []byte("binário velho"), 0o755)
		if err := Apply(context.Background(), &r, filepath.Join(base, "post-install")); err == nil {
			t.Errorf("%s: Apply aceitou o pacote", caso)
		}
		if got, _ := os.ReadFile(filepath.Join(base, "post-install")); string(got) != "binário velho" {
			t.Errorf("%s: binário alterado: %q", caso, got)
		}
	}
	nada := func() {}
	recusar("SHA-256 diferente", func(r *Release) func() { r.digest = "00" + hash[2:]; return nada })
	recusar("outra chave", func(*Release) func() {
		outra, _, _ := GerarChave()
		antiga := assinatura
		assinatura, _ = Assinar(outra, "v9.9.9", hash)
		return func() { assinatura = antiga }
	})
	recusar("outra tag", func(r *Release) func() { r.Tag = "v10.0.0"; return nada })
	recusar("sem chave pública", func(*Release) func() {
		antiga := chavePublica
		chavePublica = ""
		return func() { chavePublica = antiga }
	})
}

// A chave embutida é uma chave pública ed25519 válida: vazia ou quebrada,
// a atualização automática recusaria qualquer pacote.
func TestChavePublica(t *testing.T) {
	pub, err := base64.StdEncoding.DecodeString(chavePublica)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("chavePublica inválida (%d bytes, %v)", len(pub), err)
	}
}

// servirRelease serve, num servidor HTTPS de teste, o pacote tgz da release
// v9.9.9 com o .sha256 e a assinatura da chave de teste.
func servirRelease(t *testing.T, tgz []byte) *Release {
	t.Helper()
	soma := sha256.Sum256(tgz)
	hash := hex.EncodeToString(soma[:])
	assinatura, err := Assinar(chaveTeste(t), "v9.9.9", hash)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pacote":
			w.Write(tgz)
		case "/sha256":
			w.Write([]byte(hash + "  " + pacote + "\n"))
		case "/sig":
			w.Write([]byte(assinatura + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	antigo := client
	client = srv.Client()
	t.Cleanup(func() { client = antigo })
	return &Release{Tag: "v9.9.9", url: srv.URL + "/pacote", sumURL: srv.URL + "/sha256", sigURL: srv.URL + "/sig", digest: hash}
}

// Com Config/ trocada por um link para outra pasta (o dono do pacote pode
// fazer isso), a atualização recusa em vez de o root gravar lá; o binário
// fica o velho.
func TestApplyRecusaLink(t *testing.T) {
	rel := servirRelease(t, montarPacote(t, pacoteTeste))
	base, alvo := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(base, "post-install"), []byte("binário velho"), 0o755)
	os.MkdirAll(filepath.Join(alvo, "gnome"), 0o755)
	os.WriteFile(filepath.Join(alvo, "gnome", "extensoes.txt"), []byte("do alvo"), 0o644)
	if err := os.Symlink(alvo, filepath.Join(base, "Config")); err != nil {
		t.Fatal(err)
	}

	err := Apply(context.Background(), rel, filepath.Join(base, "post-install"))
	if err == nil || !strings.Contains(err.Error(), "não é uma pasta") {
		t.Fatalf("Apply = %v, esperado a recusa do link", err)
	}
	if b, _ := os.ReadFile(filepath.Join(alvo, "gnome", "extensoes.txt")); string(b) != "do alvo" {
		t.Errorf("o arquivo do alvo do link foi trocado: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(base, "post-install")); string(b) != "binário velho" {
		t.Errorf("o binário foi trocado: %q", b)
	}
}

// Quem atualiza um pacote das versões até a 4.0.0 (com GNOME/ e sem
// Config/) recebe a Config/, e os arquivos que o pacote punha na GNOME/ são
// apagados; um arquivo do usuário fica, com a pasta, e uma GNOME/ que é um
// link não leva a apagar nada no destino dele.
func TestApplyPastaAntiga(t *testing.T) {
	antigos := func(dir string) {
		os.MkdirAll(dir, 0o755)
		for _, nome := range core.NomesAntigos {
			os.WriteFile(filepath.Join(dir, nome), []byte("velho"), 0o644)
		}
	}
	for _, cc := range []struct {
		nome      string
		montar    func(base, alvo string)
		ficaGNOME bool
	}{
		{"só os arquivos do pacote", func(base, _ string) { antigos(filepath.Join(base, "GNOME")) }, false},
		{"com um arquivo do usuário", func(base, _ string) {
			antigos(filepath.Join(base, "GNOME"))
			os.WriteFile(filepath.Join(base, "GNOME", "meu.txt"), []byte("meu"), 0o644)
		}, true},
		{"GNOME/ é um link", func(base, alvo string) {
			antigos(alvo)
			os.Symlink(alvo, filepath.Join(base, "GNOME"))
		}, true},
	} {
		t.Run(cc.nome, func(t *testing.T) {
			rel := servirRelease(t, montarPacote(t, pacoteTeste))
			base, alvo := t.TempDir(), t.TempDir()
			os.WriteFile(filepath.Join(base, "post-install"), []byte("binário velho"), 0o755)
			cc.montar(base, alvo)

			if err := Apply(context.Background(), rel, filepath.Join(base, "post-install")); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(filepath.Join(base, "Config", "gnome", "extensoes.txt")); string(b) != "extensões novas" {
				t.Errorf("a Config/ não chegou: %q", b)
			}
			for _, nome := range core.NomesAntigos {
				if _, err := os.Lstat(filepath.Join(base, "GNOME", nome)); err == nil && cc.nome != "GNOME/ é um link" {
					t.Errorf("GNOME/%s não foi apagado", nome)
				}
				if _, err := os.Stat(filepath.Join(alvo, nome)); cc.nome == "GNOME/ é um link" && err != nil {
					t.Errorf("o destino do link perdeu %s", nome)
				}
			}
			_, err := os.Lstat(filepath.Join(base, "GNOME"))
			if fica := err == nil; fica != cc.ficaGNOME {
				t.Errorf("GNOME/ ficou = %v, esperado %v", fica, cc.ficaGNOME)
			}
			if cc.nome == "com um arquivo do usuário" {
				if b, _ := os.ReadFile(filepath.Join(base, "GNOME", "meu.txt")); string(b) != "meu" {
					t.Errorf("o arquivo do usuário sumiu: %q", b)
				}
			}
		})
	}
}
