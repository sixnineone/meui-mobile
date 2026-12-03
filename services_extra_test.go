package mobile

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

type fakeOrientation struct {
	state platform.Orientation
	subs  []func(platform.Orientation)
}

func (f *fakeOrientation) Current() platform.Orientation { return f.state }
func (f *fakeOrientation) OnChange(fn func(platform.Orientation)) func() {
	f.subs = append(f.subs, fn)
	fn(f.state)
	return func() {}
}

type fakeLinks struct {
	initial string
	subs    []func(string)
}

func (f *fakeLinks) Initial() string { return f.initial }
func (f *fakeLinks) OnLink(fn func(string)) func() {
	f.subs = append(f.subs, fn)
	return func() {}
}

func TestServicesOrientationAndDeepLinks(t *testing.T) {
	o := &fakeOrientation{state: platform.OrientationPortrait}
	d := &fakeLinks{initial: "myapp://start"}
	services := &Services{Orientation: o, DeepLinks: d}
	shell := New(Options{Title: "App"})
	var orientations []platform.Orientation
	var links []string
	shell.OnOrientationChanged = func(v platform.Orientation) { orientations = append(orientations, v) }
	shell.OnDeepLink = func(url string) { links = append(links, url) }
	shell.SetServices(services)

	if len(orientations) != 1 || orientations[0] != platform.OrientationPortrait {
		t.Fatalf("orientation = %v", orientations)
	}
	o.state = platform.OrientationLandscape
	for _, fn := range o.subs {
		fn(o.state)
	}
	if len(orientations) != 2 || orientations[1] != platform.OrientationLandscape {
		t.Fatalf("orientation = %v", orientations)
	}
	if services.InitialDeepLink() != "myapp://start" {
		t.Fatalf("initial link = %q", services.InitialDeepLink())
	}
	for _, fn := range d.subs {
		fn("myapp://next")
	}
	if len(links) != 1 || links[0] != "myapp://next" {
		t.Fatalf("links = %v", links)
	}
}
