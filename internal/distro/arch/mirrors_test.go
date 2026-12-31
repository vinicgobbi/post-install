package arch

import (
	"slices"
	"testing"
)

func TestServidoresDe(t *testing.T) {
	got := servidoresDe("# When: 2026-12-31 10:00:00 UTC\nServer = https://a.test/$repo/os/$arch\n#Server = https://b.test/$repo/os/$arch\n\nServer=https://c.test/$repo/os/$arch\n")
	want := []string{"https://a.test/$repo/os/$arch", "https://c.test/$repo/os/$arch"}
	if !slices.Equal(got, want) {
		t.Errorf("servidoresDe = %q, quer %q", got, want)
	}
}
