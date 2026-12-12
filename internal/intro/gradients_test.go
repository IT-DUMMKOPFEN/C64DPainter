package intro

import (
	"fmt"
	"testing"
)

func hexs(b []byte) string {
	s := ""
	for _, c := range b {
		s += fmt.Sprintf("%x", c)
	}
	return s
}

// The expected patterns were read pixel by pixel from the figures of the article.
func TestBarStyles(t *testing.T) {
	grey := []byte{11, 12, 15}
	grey2 := []byte{11, 12, 15, 1}
	mred := []byte{9, 2, 8, 10, 15, 7, 1}
	cases := []struct {
		style int
		g     []byte
		want  string
	}{
		{0, grey2, "bcf11fcb"},
		{1, grey, "b0c0f0c0b"},
		{1, mred, "902080a0f0701070f0a080209"},
		{2, grey, "b0bb0cc0ff0cc0bb0b"},
		{2, grey2, "b0bb0cc0ff0110ff0cc0bb0b"},
		{3, grey, "b0bbcbccfcffffcfccbcbb0b"},
		{4, grey, "b00bb0bbbcbbccbcccfccffcffffffcffccfcccbccbbcbbb0bb00b"},
		{5, []byte{11}, "b000bb00bbb0bbbbbbbb0bbb00bb000b"},
		{6, grey, "b0bb0bccb0bcffcb0bccb0bb0b"},
		{6, grey2, "b0bb0bccb0bcffcb0bcf11fcb0bcffcb0bccb0bb0b"},
		{7, grey, "b0bc0bcffcb0cb0b"},
		{7, mred, "909209280928a0928af0928af70928af7117fa82907fa8290fa8290a829082902909"},
	}
	for _, c := range cases {
		if got := hexs(BarStyles[c.style].Build(c.g)); got != c.want {
			t.Errorf("%s %s: got %s want %s", BarStyles[c.style].Name, hexs(c.g), got, c.want)
		}
	}
}
