package rot47

import "testing"

func TestROT47(t *testing.T) {
	cases := []string{"Hello, World!", "user:pass123", "The quick brown fox 123 ~`"}
	for _, c := range cases {
		enc := ROT47(c)
		if enc == c {
			t.Errorf("ROT47(%q) did not change", c)
		}
		if ROT47(enc) != c {
			t.Errorf("ROT47 not self-inverse for %q", c)
		}
	}
	// 非可打印不动
	if got := ROT47("\x01\x02"); got != "\x01\x02" {
		t.Errorf("non-printable changed: %q", got)
	}
}
