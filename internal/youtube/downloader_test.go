package youtube

import "testing"

func TestOutputTemplate(t *testing.T) {
	cases := []struct {
		index, width int
		want         string
	}{
		{1, 3, "out/001 - %(title)s.%(ext)s"},
		{12, 3, "out/012 - %(title)s.%(ext)s"},
		{7, 4, "out/0007 - %(title)s.%(ext)s"},
	}

	for _, c := range cases {
		if got := outputTemplate("out", c.index, c.width); got != c.want {
			t.Errorf("index %d width %d: got %q, want %q", c.index, c.width, got, c.want)
		}
	}
}
