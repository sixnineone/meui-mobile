package hummockapp

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
)

func TestFlow(t *testing.T) {
	p := New(Library)
	p.SetFrameRect(graphics.NewRect(0, 0, w, h))
	if !p.OnMouseDown(100, 700, 0) || p.Screen != Playing {
		t.Fatalf("mini player did not open playing: %v", p.Screen)
	}
	if !p.OnMouseDown(24, 50, 0) || p.Screen != Library {
		t.Fatalf("back did not return to library: %v", p.Screen)
	}
	p.OnMouseDown(100, 700, 0)
	if !p.OnMouseDown(300, 755, 0) || p.Screen != Queue {
		t.Fatalf("up next did not open queue: %v", p.Screen)
	}
	if !p.OnMouseDown(24, 50, 0) || p.Screen != Library {
		t.Fatalf("queue back did not return to library: %v", p.Screen)
	}
}

func TestExpandedTappedOpensPlaying(t *testing.T) {
	p := New(Expanded)
	p.SetFrameRect(graphics.NewRect(0, 0, w, h))
	if !p.OnMouseDown(100, 500, 0) || p.Screen != Playing {
		t.Fatalf("expanded sheet did not open playing: %v", p.Screen)
	}
}
