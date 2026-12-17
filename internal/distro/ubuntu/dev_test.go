package ubuntu

import "testing"

func TestMisePelaPPA(t *testing.T) {
	for v, want := range map[string]bool{"22.04": false, "24.04": false, "24.10": false, "26.04": true, "26.10": true, "": true} {
		if got := misePelaPPA(v); got != want {
			t.Errorf("misePelaPPA(%q) = %v, esperado %v", v, got, want)
		}
	}
}
