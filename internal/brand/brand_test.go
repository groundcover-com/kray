package brand

import "testing"

func TestResolveVersion(t *testing.T) {
	for _, c := range []struct{ linked, module, want string }{
		{devVersion, "v0.1.0", "v0.1.0"},
		{devVersion, "v0.0.2-0.20261206120000-abcdef123456+dirty", "v0.0.2-0.20261206120000-abcdef123456+dirty"},
		{devVersion, "(devel)", devVersion},
		{devVersion, "", devVersion},
		{"v1.2.3", "v0.1.0", "v1.2.3"},
		{"v1.2.3", "(devel)", "v1.2.3"},
	} {
		if got := resolveVersion(c.linked, c.module); got != c.want {
			t.Errorf("resolveVersion(%q, %q) = %q, want %q", c.linked, c.module, got, c.want)
		}
	}
}
