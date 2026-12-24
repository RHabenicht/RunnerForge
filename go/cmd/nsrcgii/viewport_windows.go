//go:build windows

package main

import "unsafe"

// Standard non-client scrollbars leave child controls and WM_COMMAND routing
// unchanged. Keep separate scroll positions for each top-level editor.
const (
	wsHorizontalScroll = 0x00100000
	windowScrollStyles = wsHorizontalScroll | WS_VSCROLL
	siAll              = 0x17 // SIF_RANGE | SIF_PAGE | SIF_POS | SIF_TRACKPOS
)

type scrollInfo struct {
	Size, Mask    uint32
	Min, Max      int32
	Page          uint32
	Pos, TrackPos int32
}

type windowViewport struct {
	viewportGeometry
	busy           bool
	fixed          map[uintptr]uiRect
	layout         func()
	wheelX, wheelY int
}

var windowViewports = map[uintptr]*windowViewport{}

func viewportState(hwnd uintptr) *windowViewport {
	v := windowViewports[hwnd]
	if v == nil {
		v = &windowViewport{}
		windowViewports[hwnd] = v
	}
	return v
}

func clientSize(hwnd uintptr) (int, int) {
	var r rectangle
	user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

func scrollBarMetrics() (int, int) {
	w, _, _ := user32.NewProc("GetSystemMetrics").Call(2) // SM_CXVSCROLL
	h, _, _ := user32.NewProc("GetSystemMetrics").Call(3) // SM_CYHSCROLL
	return max(1, int(w)), max(1, int(h))
}

// Measure the real client area, not the screen resolution. The style bits
// report which non-client scrollbar areas have already been subtracted.
func beginViewport(hwnd uintptr, minW, minH int, layout func()) (*windowViewport, bool) {
	if hwnd == 0 {
		return nil, false
	}
	v := viewportState(hwnd)
	if v.busy {
		return v, false
	}
	w, h := clientSize(hwnd)
	if w < 1 || h < 1 {
		return v, false
	}
	v.busy = true
	v.layout = layout
	bw, bh := scrollBarMetrics()
	style, _, _ := user32.NewProc("GetWindowLongW").Call(hwnd, ^uintptr(15)) // GWL_STYLE
	hasH, hasV := style&wsHorizontalScroll != 0, style&WS_VSCROLL != 0
	fullW, fullH := w, h
	if hasV {
		fullW += bw
	}
	if hasH {
		fullH += bh
	}
	fit := fitViewport(fullW, fullH, minW, minH, bw, bh, v.x, v.y)
	show := user32.NewProc("ShowScrollBar")
	if fit.horizontal != hasH {
		show.Call(hwnd, 0, boolToUintptr(fit.horizontal))
	}
	if fit.vertical != hasV {
		show.Call(hwnd, 1, boolToUintptr(fit.vertical))
	}
	// ShowScrollBar may synchronously send WM_SIZE. The busy guard prevents
	// recursive layouts. Re-read the client rectangle after both changes.
	w, h = clientSize(hwnd)
	v.viewportGeometry = viewportWithClient(w, h, minW, minH, v.x, v.y)
	// If a themed nonclient border differs by a pixel, still expose both
	// axes with overflow rather than leaving a strip unreachable.
	if v.horizontal && !fit.horizontal {
		show.Call(hwnd, 0, 1)
	}
	if v.vertical && !fit.vertical {
		show.Call(hwnd, 1, 1)
	}
	w, h = clientSize(hwnd)
	v.viewportGeometry = viewportWithClient(w, h, minW, minH, v.x, v.y)
	setViewportScrollInfo(hwnd, v)
	return v, true
}

func setViewportScrollInfo(hwnd uintptr, v *windowViewport) {
	setInfo := user32.NewProc("SetScrollInfo")
	for axis, data := range [][3]int{{v.width, v.viewWidth, v.x}, {v.height, v.viewHeight, v.y}} {
		if data[0] <= data[1] {
			continue
		}
		info := scrollInfo{Size: uint32(unsafe.Sizeof(scrollInfo{})), Mask: 7, Max: int32(data[0] - 1), Page: uint32(data[1]), Pos: int32(data[2])}
		setInfo.Call(hwnd, uintptr(axis), uintptr(unsafe.Pointer(&info)), 1)
	}
}

func endViewport(hwnd uintptr, v *windowViewport) {
	v.busy = false
	user32.NewProc("InvalidateRect").Call(hwnd, 0, 1)
}

func offsetControl(parent uintptr, r uiRect) uiRect {
	if v := windowViewports[parent]; v != nil {
		r.x -= v.x
		r.y -= v.y
	}
	return r
}

func viewportMessage(hwnd uintptr, ev uint32, wp, lp uintptr) bool {
	v := windowViewports[hwnd]
	if v == nil || v.layout == nil || v.busy {
		return false
	}
	// Display/settings changes can precede or accompany a resize. Recompute
	// against the current client without changing Windows' DPI behavior.
	if ev == 0x007e || ev == 0x001a { // WM_DISPLAYCHANGE, WM_SETTINGCHANGE
		if minimized, _, _ := user32.NewProc("IsIconic").Call(hwnd); minimized == 0 {
			v.layout()
		}
		return false // let the standard window procedure receive the message
	}
	horizontal := false
	var delta int
	if ev == 0x0114 || ev == 0x0115 { // WM_HSCROLL, WM_VSCROLL
		if lp != 0 {
			return false
		} // control-owned scrollbars
		horizontal = ev == 0x0114
	} else if ev == 0x020a || ev == 0x020e { // WM_MOUSEWHEEL, WM_MOUSEHWHEEL
		horizontal = ev == 0x020e || wp&4 != 0 // Shift-wheel
		remainder := &v.wheelY
		if horizontal {
			remainder = &v.wheelX
		}
		*remainder += int(int16(wp >> 16))
		delta = (*remainder / 120) * 64
		*remainder %= 120
		if ev != 0x020e {
			delta = -delta
		}
	} else {
		return false
	}
	extent, view, pos := v.height, v.viewHeight, &v.y
	axis := uintptr(1)
	if horizontal {
		extent, view, pos, axis = v.width, v.viewWidth, &v.x, 0
	}
	if extent <= view {
		return false
	}
	old := *pos
	if ev == 0x0114 || ev == 0x0115 {
		switch wp & 0xffff {
		case 0:
			*pos -= 32
		case 1:
			*pos += 32
		case 2:
			*pos -= max(32, view-32)
		case 3:
			*pos += max(32, view-32)
		case 4, 5: // use 32-bit position, not the truncated WPARAM value
			info := scrollInfo{Size: uint32(unsafe.Sizeof(scrollInfo{})), Mask: siAll}
			if ok, _, _ := user32.NewProc("GetScrollInfo").Call(hwnd, axis, uintptr(unsafe.Pointer(&info))); ok != 0 {
				*pos = int(info.TrackPos)
			}
		case 6:
			*pos = 0
		case 7:
			*pos = extent - view
		case 8: // SB_ENDSCROLL
		}
	} else {
		*pos += delta
	}
	*pos = clampOffset(*pos, extent, view)
	if old != *pos {
		v.layout()
	}
	return true
}

// Track the original logical rectangles for the small fixed-field editors;
// no reparenting or movement of their data/controls is necessary.
func rememberFixedControl(parent, child uintptr, r uiRect) {
	if child == 0 {
		return
	}
	v := viewportState(parent)
	if v.fixed == nil {
		v.fixed = map[uintptr]uiRect{}
	}
	v.fixed[child] = r
}
func layoutFixedEditor(hwnd uintptr, minW, minH int) {
	v, ok := beginViewport(hwnd, minW, minH, func() { layoutFixedEditor(hwnd, minW, minH) })
	if !ok {
		return
	}
	defer endViewport(hwnd, v)
	for child, r := range v.fixed {
		place(child, r)
	}
}

// Bring a newly focused control into the viewport after Tab/Shift+Tab.
// GetWindowRect returns the collapsed combo field rather than its drop-list.
func revealFocusedControl(hwnd, focus uintptr) {
	v := windowViewports[hwnd]
	if v == nil || v.layout == nil || v.busy || focus == 0 || focus == hwnd || (!v.horizontal && !v.vertical) {
		return
	}
	parent := user32.NewProc("GetParent")
	child := focus
	for child != 0 {
		p, _, _ := parent.Call(child)
		if p == hwnd {
			break
		}
		if p == 0 {
			return
		}
		child = p
	}
	var r rectangle
	ok, _, _ := user32.NewProc("GetWindowRect").Call(child, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return
	}
	a, b := point{r.Left, r.Top}, point{r.Right, r.Bottom}
	toClient := user32.NewProc("ScreenToClient")
	toClient.Call(hwnd, uintptr(unsafe.Pointer(&a)))
	toClient.Call(hwnd, uintptr(unsafe.Pointer(&b)))
	x := revealOffset(v.x, int(a.X)+v.x, int(b.X)+v.x, v.width, v.viewWidth)
	y := revealOffset(v.y, int(a.Y)+v.y, int(b.Y)+v.y, v.height, v.viewHeight)
	if x != v.x || y != v.y {
		v.x, v.y = x, y
		v.layout()
	}
}

func applyResizeLimits(hwnd, lp uintptr) {
	if lp == 0 {
		return
	}
	// The default procedure supplies monitor-specific maximized dimensions.
	// Only reduce the minimum tracking size, never enlarge a maximized window.
	procDef.Call(hwnd, 0x0024, 0, lp)
	var limits minMaxInfo
	copyMemory := kernel32.NewProc("RtlMoveMemory")
	copyMemory.Call(uintptr(unsafe.Pointer(&limits)), lp, unsafe.Sizeof(limits))
	bounds := monitorWorkArea(hwnd)
	limits.MinTrackSize = point{int32(min(420, int(bounds.Right-bounds.Left))), int32(min(300, int(bounds.Bottom-bounds.Top)))}
	copyMemory.Call(lp, uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits))
}
