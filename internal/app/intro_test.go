package app

import (
	"testing"

	"c64dpainter/internal/c64"
)

// TestIntroFromTools: the intro generator opens from the paint program, takes the current
// picture as the logo, builds an intro and closes back to the paint program.
func TestIntroFromTools(t *testing.T) {
	a := newTestApp(t)
	a.modal = nil
	// paint something into the picture so there is a logo
	for y := 10; y < 40; y++ {
		for x := 20; x < 100; x++ {
			a.pic.Plot(x, y, 1+uint8(x/16)%7, c64.ConflictReplace, a.pal)
		}
	}
	a.openIntroTool()
	if a.ig == nil || !a.ig.open {
		t.Fatal("intro generator did not open")
	}
	a.introUsePicture()
	if a.ig.logo == nil {
		t.Fatalf("no logo from the picture: %s", a.ig.logoErr)
	}
	a.ig.rebuild(a)
	if a.ig.res == nil {
		t.Fatalf("no intro built: %v", a.ig.buildErr)
	}
	a.closeIntro()
	if a.ig.open || a.introOnly {
		t.Fatal("intro generator did not close")
	}
}
