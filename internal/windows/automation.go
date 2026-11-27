//go:build windows && (amd64 || arm64)

package windows

import "github.com/egoist/mygo/internal/platform"

// AutomationTree returns the controls of a window showing MyGo content, as
// assistive technology sees them, and the one with the keyboard focus. It
// runs on the main thread.
func AutomationTree(hwnd uintptr) ([]platform.AccessNode, uint64) {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return nil, 0
	}
	s.accessRoot()
	nodes := make([]platform.AccessNode, 0, len(s.access.order))
	for _, e := range s.access.order {
		nodes = append(nodes, e.n)
	}
	return nodes, s.access.focus
}

// KeepSizeWhenMinimized keeps the content of a window its size while the
// window is minimized, which takes its client area away, so that
// automation lays it out and draws it out of sight. A window minimized
// already gets back the size it had. It runs on the main thread.
func KeepSizeWhenMinimized(hwnd uintptr) {
	s := surfaceByHandle(hwnd)
	if s == nil || s.keepSize {
		return
	}
	s.keepSize = true
	if s.w.IsMinimized() && s.width > 0 && s.height > 0 {
		procSetWindowPos.Call(s.hwnd, 0, 0, 0, uintptr(s.width), uintptr(s.height), swpNoZOrder|swpNoActivate)
	}
}
