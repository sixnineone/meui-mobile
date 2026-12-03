package mobile

import (
	"testing"

	"github.com/sixnineone/meui/qml"
)

func TestQMLTypesAreRegistered(t *testing.T) {
	shell, err := qml.CreateWidget("MobileShell")
	if err != nil {
		t.Fatalf("MobileShell: %v", err)
	}
	if _, ok := shell.(*Shell); !ok {
		t.Fatalf("MobileShell factory = %T, want *mobile.Shell", shell)
	}
	page, err := qml.CreateWidget("MobilePage")
	if err != nil {
		t.Fatalf("MobilePage: %v", err)
	}
	if _, ok := page.(*Page); !ok {
		t.Fatalf("MobilePage factory = %T, want *mobile.Page", page)
	}
}
