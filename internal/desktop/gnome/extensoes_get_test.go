package gnome

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A consulta das extensões não segue um redirecionamento de https para http
// e não lê mais do que o limite.
func TestGetExtensoes(t *testing.T) {
	inseguro := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"uuid":"falso"}`))
	}))
	defer inseguro.Close()
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redireciona":
			http.Redirect(w, r, inseguro.URL+"/info", http.StatusFound)
		case "/grande":
			w.Write([]byte(strings.Repeat("a", maxRespostaExtensao+1000)))
		default:
			w.Write([]byte(`{"uuid":"ok"}`))
		}
	}))
	defer tls.Close()
	get := getExtensoes(tls.Client().Transport)

	if b, err := get(tls.URL + "/info"); err != nil || string(b) != `{"uuid":"ok"}` {
		t.Errorf("GET normal = %q, %v", b, err)
	}
	if b, err := get(tls.URL + "/redireciona"); err == nil {
		t.Errorf("o redirecionamento para http foi seguido: %q", b)
	}
	if b, _ := get(tls.URL + "/grande"); len(b) != maxRespostaExtensao {
		t.Errorf("leu %d bytes, o limite é %d", len(b), maxRespostaExtensao)
	}
}
