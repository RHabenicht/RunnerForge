//go:build windows

package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeAdaptiveViewport(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("APPDATA", t.TempDir())
	inst, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeViewportTest")
	wc := wndclassex{WndProc: syscall.NewCallback(wndProc), Instance: inst, Background: 7, ClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if ok, _, err := procReg.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		t.Fatal(err)
	}
	hwnd, _, err := procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr(title))), WS_OVERLAPPEDWINDOW|windowScrollStyles, 0, 0, 1070, 595, 0, 0, inst, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroy.Call(hwnd)
	resize := func(win uintptr, w, h int) {
		t.Helper()
		if ok, _, err := user32.NewProc("SetWindowPos").Call(win, 0, 0, 0, uintptr(w), uintptr(h), 0x16); ok == 0 {
			t.Fatal(err)
		}
	}
	assertScrollable := func(win uintptr) *windowViewport {
		t.Helper()
		v := windowViewports[win]
		if v == nil || !v.horizontal || !v.vertical {
			t.Fatalf("missing overflow scrolling: %+v", v)
		}
		for axis, data := range [][2]int{{v.width, v.viewWidth}, {v.height, v.viewHeight}} {
			info := scrollInfo{Size: uint32(unsafe.Sizeof(scrollInfo{})), Mask: siAll}
			if ok, _, _ := user32.NewProc("GetScrollInfo").Call(win, uintptr(axis), uintptr(unsafe.Pointer(&info))); ok == 0 || int(info.Max) != data[0]-1 || int(info.Page) != data[1] {
				t.Fatalf("bad scroll range for axis %d: %+v; content/view %v", axis, info, data)
			}
		}
		return v
	}
	assertReachable := func(win, control uintptr) {
		t.Helper()
		revealFocusedControl(win, control)
		var r rectangle
		if ok, _, _ := user32.NewProc("GetWindowRect").Call(control, uintptr(unsafe.Pointer(&r))); ok == 0 {
			t.Fatal("no control rectangle")
		}
		a, b := point{r.Left, r.Top}, point{r.Right, r.Bottom}
		s := user32.NewProc("ScreenToClient")
		s.Call(win, uintptr(unsafe.Pointer(&a)))
		s.Call(win, uintptr(unsafe.Pointer(&b)))
		w, h := clientSize(win)
		if int(a.X) < 0 || int(a.Y) < 0 || int(b.X) > w || int(b.Y) > h {
			t.Fatalf("control still clipped: %+v %+v in %dx%d", a, b, w, h)
		}
	}
	resize(hwnd, 690, 430)
	v := assertScrollable(hwnd)
	send(app.controls[ID_ALBINO], BM_SETCHECK, BST_CHECKED, 0)
	refreshMainPage()
	send(hwnd, 0x0115, 7, 0) // SB_BOTTOM
	send(hwnd, 0x0114, 7, 0) // SB_RIGHT
	if v.x != v.width-v.viewWidth || v.y != v.height-v.viewHeight {
		t.Fatal("end of page unreachable", v)
	}
	assertReachable(hwnd, app.controls[ID_ALBINO_FLAW])
	assertReachable(hwnd, app.controls[ID_PDF])
	// Switching page returns to the top, and selecting a lower control reveals it.
	send(hwnd, WM_COMMAND, ID_CATALOG_PAGE, 0)
	if v.x != 0 || v.y != 0 {
		t.Fatal("page did not reset its scroll position")
	}
	assertReachable(hwnd, app.controls[ID_ADD])
	// Enlarging the client must remove obsolete scroll ranges.
	resize(hwnd, 1400, 850)
	if v.horizontal || v.vertical || v.x != 0 || v.y != 0 {
		t.Fatal("large client retained clipped canvas", v)
	}
	// Native maximize and restore exercise the WM_SIZE/monitor path.
	procShow.Call(hwnd, 3) // SW_MAXIMIZE
	w, h := clientSize(hwnd)
	if v.viewWidth != w || v.viewHeight != h {
		t.Fatalf("maximized layout uses wrong client size: %+v, %dx%d", v, w, h)
	}
	procShow.Call(hwnd, 9) // SW_RESTORE
	send(hwnd, WM_COMMAND, ID_SETUP_PAGE, 0)

	openContents()
	if contentsWindow == 0 {
		t.Fatal("character editor did not open")
	}
	defer func() {
		if contentsWindow != 0 {
			contentsDirty = false
			procDestroy.Call(contentsWindow)
		}
	}()
	resize(contentsWindow, 600, 400)
	assertScrollable(contentsWindow)
	assertReachable(contentsWindow, contentsFields[101])
	assertReachable(contentsWindow, contentsFields[103])
	// The construction options dialog must also expose its bottom buttons.
	set(contentsFields[17], "")
	openQuoteEditor(contentsWindow)
	if quoteWindow == 0 {
		t.Fatal("quote editor did not open")
	}
	defer func() {
		if quoteWindow != 0 {
			procDestroy.Call(quoteWindow)
		}
	}()
	resize(quoteWindow, 470, 350)
	assertScrollable(quoteWindow)
	assertReachable(quoteWindow, quoteFields[102])
	procDestroy.Call(quoteWindow)
	contentsDirty = false
	procDestroy.Call(contentsWindow)
	openRaceEditor()
	if raceWindow == 0 {
		t.Fatal("race editor did not open")
	}
	defer func() {
		if raceWindow != 0 {
			procDestroy.Call(raceWindow)
		}
	}()
	resize(raceWindow, 440, 340)
	assertScrollable(raceWindow)
	assertReachable(raceWindow, raceFields[100])
	assertReachable(raceWindow, raceFields[102])
}
