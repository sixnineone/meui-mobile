package mobile

// QML registrations live with the package that implements the widgets, so a
// scene only has to import meui-mobile (the phoneapp does) and the core QML
// loader need not know about the mobile shell.

import (
	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/qml"
)

func init() {
	qml.RegisterWidget("MobileShell", func() meui.Widget {
		return NewShell()
	}, []string{"title", "subtitle", "style"})
	qml.RegisterWidget("MobilePage", func() meui.Widget {
		return NewPage("", "", "")
	}, []string{"title", "subtitle", "label", "icon"})
}
