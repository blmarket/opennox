package opennox

import "testing"

func TestGeneratedMapTheme(t *testing.T) {
	for _, name := range []string{"#cave", "#cave.map", "#cave.MAP"} {
		if got := generatedMapTheme(name); got != "cave" {
			t.Errorf("generatedMapTheme(%q) = %q, want cave", name, got)
		}
	}
}
