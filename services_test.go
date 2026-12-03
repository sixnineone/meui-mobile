package mobile

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

type fakeLifecycle struct {
	state platform.LifecycleState
	subs  []func(platform.LifecycleState)
	stop  int
}

func (f *fakeLifecycle) State() platform.LifecycleState { return f.state }

func (f *fakeLifecycle) OnChange(fn func(platform.LifecycleState)) func() {
	f.subs = append(f.subs, fn)
	fn(f.state)
	id := len(f.subs) - 1
	return func() { f.stop++; f.subs[id] = nil }
}

func (f *fakeLifecycle) set(state platform.LifecycleState) {
	f.state = state
	for _, fn := range f.subs {
		if fn != nil {
			fn(state)
		}
	}
}

func TestShellServicesLifecycle(t *testing.T) {
	lc := &fakeLifecycle{state: platform.LifecycleActive}
	services := &Services{Lifecycle: lc}
	shell := New(Options{Title: "App"})
	var got []platform.LifecycleState
	shell.OnLifecycle = func(s platform.LifecycleState) { got = append(got, s) }
	shell.SetServices(services)

	if len(got) != 1 || got[0] != platform.LifecycleActive {
		t.Fatalf("immediate lifecycle = %v", got)
	}
	lc.set(platform.LifecycleBackground)
	lc.set(platform.LifecycleActive)
	want := []platform.LifecycleState{
		platform.LifecycleActive,
		platform.LifecycleBackground,
		platform.LifecycleActive,
	}
	if len(got) != len(want) {
		t.Fatalf("lifecycle = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("lifecycle = %v, want %v", got, want)
		}
	}
	if shell.Services() != services {
		t.Fatal("Services() did not return the installed value")
	}

	shell.SetServices(nil)
	if lc.stop != 1 {
		t.Fatalf("stop calls = %d, want 1", lc.stop)
	}
	lc.set(platform.LifecycleBackground)
	if len(got) != 3 {
		t.Fatalf("detached shell still received %v", got)
	}
}

func TestServicesWithoutLifecycle(t *testing.T) {
	s := &Services{}
	if s.State() != platform.LifecycleActive {
		t.Fatal("zero services should report active")
	}
	stop := s.OnLifecycle(func(platform.LifecycleState) { t.Fatal("unexpected callback") })
	stop()
}
