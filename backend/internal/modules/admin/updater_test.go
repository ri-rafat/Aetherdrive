package admin

import "testing"

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.1.0", "1.2.0", -1},
		{"1.2.0", "1.1.0", 1},
		{"v1.1.0", "1.1.0", 0},
		{"v1.10.0", "v1.2.0", 1},
		{"1.1", "1.1.0", 0},
		{"2.0.0", "1.9.9", 1},
		{"v1.1.0-beta", "1.1.0", 0},
	}
	for _, c := range cases {
		if got := compareSemver(c.a, c.b); got != c.want {
			t.Errorf("compareSemver(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}
