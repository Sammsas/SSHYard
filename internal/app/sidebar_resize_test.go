package app

import (
	"testing"
	"time"

	"github.com/Licoy/sshyard/internal/assets"
	"github.com/Licoy/sshyard/locales"
	"github.com/egoist/mygo/ui"
)

func TestSidebarResizeAndHide(t *testing.T) {
	a, tt := newTestApp(t)
	m := locales.In("en")
	y := float32(400)

	// Dragging the line beside the sidebar sizes it, within its bounds,
	// and the width is saved once it rests.
	x := a.sbWidth + 0.5
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 100, Y: y})
	tt.Release(ui.Point{X: x + 100, Y: y})
	frame(tt)
	if a.sbWidth != 340 {
		t.Fatalf("width = %v, want 340", a.sbWidth)
	}
	x = a.sbWidth + 0.5
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 400, Y: y})
	tt.Release(ui.Point{X: x + 400, Y: y})
	frame(tt)
	frame(tt)
	if a.sbWidth != sidebarMax {
		t.Fatalf("width = %v, want %v", a.sbWidth, sidebarMax)
	}
	tt.Advance(splitRest)
	frame(tt)
	if a.settings.SidebarWidth != sidebarMax {
		t.Fatalf("saved width = %v, want %v", a.settings.SidebarWidth, sidebarMax)
	}

	// The sidebar's foot hides it; the status bar's first button shows it.
	mustClick(t, tt, m.HideSidebar())
	frame(tt)
	if !a.settings.SidebarHidden {
		t.Fatal("sidebar not hidden")
	}

	// The settings' pages keep their sidebar.
	a.openSettings(a.prefNow())
	frame(tt)
	if a.sidebarHidden() {
		t.Fatal("settings hid their sidebar")
	}
	a.closeSettings()
	frame(tt)

	mustClick(t, tt, m.ShowSidebar())
	frame(tt)
	if a.settings.SidebarHidden {
		t.Fatal("sidebar not shown again")
	}
	if a.sbWidth != sidebarMax {
		t.Fatalf("width after showing = %v, want %v", a.sbWidth, sidebarMax)
	}

	// Pressing in the workspace outside the floating sidebar hides it.
	tt.ClickAt(ui.Point{X: sidebarMax + 100, Y: y})
	frame(tt)
	if !a.settings.SidebarHidden {
		t.Fatal("outside workspace click did not hide floating sidebar")
	}

	// Clicking the top-left SSHYard logo shows the floating sidebar.
	mustClick(t, tt, m.AppName())
	frame(tt)
	if a.settings.SidebarHidden {
		t.Fatal("clicking SSHYard logo did not show floating sidebar")
	}

	// Single-clicking a host selects it; double-clicking connects and hides the floating sidebar.
	h, err := a.store.Add(assets.Host{Name: "srv-float", Address: "127.0.0.1", Port: 1, User: "root"})
	if err != nil {
		t.Fatal(err)
	}
	frame(tt)
	mustClick(t, tt, "srv-float")
	frame(tt)
	if a.selected != h.ID || a.settings.SidebarHidden {
		t.Fatalf("single click: selected=%q hidden=%v", a.selected, a.settings.SidebarHidden)
	}
	tt.Advance(time.Second)
	mustDoubleClick(t, tt, "srv-float")
	frame(tt)
	if !a.settings.SidebarHidden || len(a.ws.Tabs) != 1 {
		t.Fatalf("double click: hidden=%v tabs=%d", a.settings.SidebarHidden, len(a.ws.Tabs))
	}
}
