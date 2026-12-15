package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// chavePublica é a chave ed25519 (base64) que assina as releases: o
// workflow de release assina cada pacote com a chave privada guardada no
// secret POST_INSTALL_CHAVE_ASSINATURA do repositório, e a atualização só
// aceita o pacote com a assinatura conferida por esta chave. Assim, quem
// conseguir trocar o pacote e o .sha256 na release (os dois vêm da mesma
// origem) ainda não consegue fazer a atualização aceitá-lo. Gerada com
// "go run ./cmd/assinar -gerar <arquivo>" (veja o README). Trocá-la exige
// trocar o secret no mesmo PR.
var chavePublica = "Ey2YhEMnF2md4khNa8KU2CzIfASi2fnj8jYCuERWBnE="

// mensagemAssinada é o que a assinatura cobre: a tag e o SHA-256 do pacote.
// Com a tag junto, um pacote antigo (assinado de verdade) não passa por uma
// versão nova.
func mensagemAssinada(tag, sha string) []byte {
	return []byte("post-install " + tag + " " + strings.ToLower(sha) + "\n")
}

// Assinar devolve a assinatura (base64) do pacote de SHA-256 sha na release
// tag, com a chave privada em base64 (a semente de 32 bytes, como
// GerarChave a escreve).
func Assinar(privada, tag, sha string) (string, error) {
	semente, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privada))
	if err != nil || len(semente) != ed25519.SeedSize {
		return "", errors.New("chave privada inválida (esperada a semente ed25519 de 32 bytes em base64)")
	}
	sig := ed25519.Sign(ed25519.NewKeyFromSeed(semente), mensagemAssinada(tag, sha))
	return base64.StdEncoding.EncodeToString(sig), nil
}

// GerarChave cria um par de chaves: a privada (a semente, em base64) vai
// para o secret do repositório; a pública, para chavePublica.
func GerarChave() (privada, publica string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(priv.Seed()), base64.StdEncoding.EncodeToString(pub), nil
}

// conferirAssinatura confere a assinatura (base64) do pacote de SHA-256 sha
// na release tag com a chave pública (base64).
func conferirAssinatura(publica, tag, sha, assinatura string) error {
	pub, err := base64.StdEncoding.DecodeString(publica)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("chave pública de assinatura não configurada nesta versão: atualize baixando a release à mão")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(assinatura))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return errors.New("assinatura da release em formato inválido")
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), mensagemAssinada(tag, sha), sig) {
		return fmt.Errorf("a assinatura do pacote da release %s não confere: atualização recusada", tag)
	}
	return nil
}
