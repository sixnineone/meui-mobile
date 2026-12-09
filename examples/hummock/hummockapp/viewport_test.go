package hummockapp

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestHummockFitsSmallerSurface(t *testing.T) {
	app, err := New(390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Root.Paint(graphics.NewCanvas(graphics.NewTestDevice(360, 800)), graphics.NewRect(0, 0, 360, 800))
	scale, x, y := app.Root.ViewportFit()
	if scale <= 0 || scale >= 1 {
		t.Fatalf("fit scale = %v, want a shrink for a 360x800 surface", scale)
	}
	if x < 0 || y < 0 {
		t.Fatalf("fit offset = %v,%v", x, y)
	}
	if 390*scale > 360.01 || 844*scale > 797.01 {
		t.Fatalf("fitted scene %vx%v exceeds surface", 390*scale, 844*scale)
	}
}
