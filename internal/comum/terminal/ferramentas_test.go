package terminal

import "testing"

// A tag da release do gitea/cli entra na URL e no nome do arquivo: só passa
// o formato de versão.
func TestTagGitea(t *testing.T) {
	for tag, want := range map[string]bool{
		"v0.12.0": true, "2.1.0": true, "v1.2": true,
		"": false, "v1": false, "v1.2.3/../../x": false, "v1.2.3\n": false, "latest": false,
	} {
		if got := reTagGitea.MatchString(tag); got != want {
			t.Errorf("tag %q aceita = %v, esperado %v", tag, got, want)
		}
	}
}
