package main

import "testing"

func TestGraphiteBuddyGlass(t *testing.T) {
	if buddyPortrait == nil {
		t.Fatal("missing portrait")
	}
	if buddyPortrait.Bounds().Dy() < 200 {
		t.Fatal("portrait too small")
	}
	for _, scale := range []float64{1, 1.5, 2} {
		w, h := int(420*scale), int(150*scale)
		light := buddyGlass(w, h, scale, false)
		dark := buddyGlass(w, h, scale, true)
		if light.RGBAAt(w-1, 0).A != 0 || dark.RGBAAt(0, h-1).A != 0 {
			t.Fatal("corner must be transparent")
		}
		l, d := light.RGBAAt(w/2, h/2), dark.RGBAAt(w/2, h/2)
		if l.A < 200 || l.A >= 255 || d.A < 200 || d.A >= 255 || l.R < d.R+100 {
			t.Fatalf("glass theme/alpha incorrect: %v %v", l, d)
		}
		p := dark.RGBAAt(int(35*scale), int(75*scale))
		if p.A < 200 {
			t.Fatalf("mascot must remain visible: %v", p)
		}
	}
}

func TestBuddyCloseHit(t *testing.T) {
	for _, s := range []float64{1, 1.5, 2} {
		w := int(420 * s)
		if !buddyCloseHit(w, s, int(391*s), int(29*s)) || buddyCloseHit(w, s, int(200*s), int(55*s)) {
			t.Fatal("incorrect DPI close hit")
		}
	}
}
