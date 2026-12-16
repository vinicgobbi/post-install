package gvariant

import "testing"

func TestStrvEscapa(t *testing.T) {
	if got := Strv([]string{`a'b`, `c\d`}); got != `['a\'b', 'c\\d']` {
		t.Errorf("strv = %s", got)
	}
}
