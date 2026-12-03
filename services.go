package mobile

import "github.com/sixnineone/meui/platform"

// Services is the optional platform context a shell can be bound to. It gives
// the shell (and the app that holds it) the process-level facts a window alone
// cannot provide: application lifecycle, and through App the capability
// services (permissions, files, camera, notifications, ...).
//
// Services is deliberately a small value rather than another global: a test can
// supply a fake lifecycle, and an app can keep the same value for the lifetime
// of its process.
type Services struct {
	App           platform.App
	Lifecycle     platform.Lifecycle
	Orientation   platform.OrientationService
	DeepLinks     platform.DeepLinks
	Media         platform.Media
	Audio         platform.Audio
	Accessibility platform.Accessibility
}

// NewServices derives the available services from a backend. The lifecycle is
// optional; callers must still work when it is nil.
func NewServices(app platform.App) *Services {
	s := &Services{App: app}
	if app != nil {
		if lc, ok := app.Lifecycle(); ok {
			s.Lifecycle = lc
		}
		if o, ok := app.Orientation(); ok {
			s.Orientation = o
		}
		if d, ok := app.DeepLinks(); ok {
			s.DeepLinks = d
		}
		if m, ok := app.Media(); ok {
			s.Media = m
		}
		if a, ok := app.Audio(); ok {
			s.Audio = a
		}
		if a, ok := app.Accessibility(); ok {
			s.Accessibility = a
		}
	}
	return s
}

// State reports the current lifecycle state, or LifecycleActive when the
// backend has no lifecycle service.
func (s *Services) State() platform.LifecycleState {
	if s == nil || s.Lifecycle == nil {
		return platform.LifecycleActive
	}
	return s.Lifecycle.State()
}

// OnLifecycle subscribes to lifecycle changes. It returns a no-op stop function
// when no lifecycle service is available.
func (s *Services) OnLifecycle(fn func(platform.LifecycleState)) (stop func()) {
	if s == nil || s.Lifecycle == nil || fn == nil {
		return func() {}
	}
	return s.Lifecycle.OnChange(fn)
}

// Orientation reports the current display orientation, or Unknown when the
// backend has no orientation service.
func (s *Services) CurrentOrientation() platform.Orientation {
	if s == nil || s.Orientation == nil {
		return platform.OrientationUnknown
	}
	return s.Orientation.Current()
}

// OnOrientation subscribes to orientation changes. It returns a no-op stop
// function when no service is available.
func (s *Services) OnOrientation(fn func(platform.Orientation)) (stop func()) {
	if s == nil || s.Orientation == nil || fn == nil {
		return func() {}
	}
	return s.Orientation.OnChange(fn)
}

// InitialDeepLink returns the URI that launched the app, or empty.
func (s *Services) InitialDeepLink() string {
	if s == nil || s.DeepLinks == nil {
		return ""
	}
	return s.DeepLinks.Initial()
}

// PickImage opens the native image picker, or reports that none is available.
func (s *Services) PickImage() (platform.FileRef, error) {
	if s == nil || s.Media == nil {
		return platform.FileRef{}, platform.ErrUnsupportedRef
	}
	return s.Media.PickImage()
}

// CaptureImage opens the native camera, or reports that none is available.
func (s *Services) CaptureImage() (platform.FileRef, error) {
	if s == nil || s.Media == nil {
		return platform.FileRef{}, platform.ErrUnsupportedRef
	}
	return s.Media.CaptureImage()
}

// PlayPCM plays signed 16-bit PCM, or reports that audio is unavailable.
func (s *Services) PlayPCM(rate, channels int, data []byte) (func(), error) {
	if s == nil || s.Audio == nil {
		return nil, platform.ErrUnsupportedRef
	}
	return s.Audio.PlayPCM(rate, channels, data)
}

// RecordPCM starts microphone capture; the callback runs on the audio thread.
func (s *Services) RecordPCM(rate, channels int, fn func([]byte)) (func(), error) {
	if s == nil || s.Audio == nil {
		return nil, platform.ErrUnsupportedRef
	}
	return s.Audio.RecordPCM(rate, channels, fn)
}

// Announce sends a live-region message to the platform screen reader.
func (s *Services) Announce(message string) error {
	if s == nil || s.Accessibility == nil {
		return platform.ErrUnsupportedRef
	}
	return s.Accessibility.Announce(message)
}

// OnDeepLink subscribes to URLs delivered while the app is running.
func (s *Services) OnDeepLink(fn func(string)) (stop func()) {
	if s == nil || s.DeepLinks == nil || fn == nil {
		return func() {}
	}
	return s.DeepLinks.OnLink(fn)
}
