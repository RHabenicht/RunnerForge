//go:build windows

package main

import (
	"nsrcgii/srcapp"
	"strconv"
	"syscall"
	"unsafe"
)

var raceWindow uintptr
var raceFields map[int]uintptr
var raceClassRegistered bool

func openRaceEditor() {
	if raceWindow != 0 {
		user32.NewProc("SetForegroundWindow").Call(raceWindow)
		return
	}
	app.sync()
	class := ptr("RunnerForgeRaceEditor")
	inst, _, _ := procModule.Call(0)
	if !raceClassRegistered {
		wc := wndclassex{WndProc: syscall.NewCallback(raceEditorProc), Instance: inst, Background: uiBackground, ClassName: class}
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		ok, _, _ := procReg.Call(uintptr(unsafe.Pointer(&wc)))
		if ok == 0 {
			msgbox("Could not open race editor", MB_ICONWARNING)
			return
		}
		raceClassRegistered = true
	}
	bounds := editorWindowBounds(window, 580, 540)
	raceWindow, _, _ = procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("Custom race — RunnerForge"))), (WS_OVERLAPPEDWINDOW&^0x00020000)|WS_VISIBLE|windowScrollStyles|0x02000000, uintptr(bounds.x), uintptr(bounds.y), uintptr(bounds.w), uintptr(bounds.h), window, 0, inst, 0)
	if raceWindow != 0 {
		user32.NewProc("EnableWindow").Call(window, 0)
	}
}

func raceControl(parent uintptr, class, label string, style uint32, x, y, w, h, id int) uintptr {
	ex, style := modernControlStyle(class, style)
	v, _, _ := procCreate.Call(ex, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(label))), uintptr(style|WS_CHILD|WS_VISIBLE), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), 0, 0)
	setUIFont(v, 0)
	styleInput(v, class)
	rememberFixedControl(parent, v, uiRect{x, y, w, h})
	if id > 0 {
		raceFields[id] = v
	}
	return v
}

func editorRace() (*srcapp.RaceDefinition, error) {
	modifiers := map[string]string{}
	for i, k := range attrs {
		modifiers[k] = get(raceFields[10+i])
	}
	priority := ""
	selected := send(raceFields[4], CB_GETCURSEL, 0, 0)
	if selected < uintptr(len(racePriorityOptions)) {
		priority = racePriorityOptions[selected]
	}
	return parseRaceEditor(get(raceFields[1]), get(raceFields[2]), priority, get(raceFields[3]), modifiers)
}

func raceEditorProc(hwnd uintptr, ev uint32, wp, lp uintptr) uintptr {
	if viewportMessage(hwnd, ev, wp, lp) {
		return 0
	}
	switch ev {
	case WM_CREATE:
		raceFields = map[int]uintptr{}
		r := app.char.RaceTemplate()
		if app.char.CustomRace == nil || app.char.CustomRace.Name != app.char.Race {
			r.Name += " (custom)"
		}
		label := func(s string, x, y, w int) { raceControl(hwnd, "STATIC", s, 0, x, y, w, 20, 0) }
		field := func(s string, x, y, w, id int) {
			raceControl(hwnd, "EDIT", s, WS_BORDER|WS_TABSTOP|ES_AUTOHSCROLL, x, y, w, 25, id)
		}
		label("Race name", 20, 15, 200)
		field(r.Name, 20, 38, 340, 1)
		label("Build Point cost", 380, 15, 140)
		field(strconv.Itoa(r.BuildPointCost), 380, 38, 130, 2)
		label("Race Priority", 20, 80, 120)
		priority := raceControl(hwnd, "COMBOBOX", "", CBS_DROPDOWNLIST|WS_VSCROLL|WS_TABSTOP, 150, 75, 180, 180, 4)
		for i, value := range racePriorityOptions {
			send(priority, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(value))))
			if value == r.Priority || (i == 0 && r.Priority == "") {
				send(priority, CB_SETCURSEL, uintptr(i), 0)
			}
		}
		label("BP cost applies in BP builds", 345, 80, 190)
		label("Racial modifiers (added to base attributes)", 20, 120, 490)
		for i, k := range attrs {
			x := 20 + (i%3)*165
			y := 150 + (i/3)*65
			label(k, x, y, 150)
			field(strconv.Itoa(r.Modifiers[k]), x, y+23, 145, 10+i)
		}
		label("Traits and notes (descriptive; no automatic rule effects)", 20, 285, 500)
		raceControl(hwnd, "EDIT", r.Traits, WS_BORDER|WS_TABSTOP|WS_VSCROLL|ES_MULTILINE|ES_AUTOVSCROLL, 20, 310, 490, 95, 3)
		raceControl(hwnd, "BUTTON", "Use race", WS_TABSTOP, 20, 430, 140, 32, 100)
		raceControl(hwnd, "BUTTON", "Export race…", WS_TABSTOP, 180, 430, 150, 32, 101)
		raceControl(hwnd, "BUTTON", "Cancel", WS_TABSTOP, 350, 430, 140, 32, 102)
		layoutFixedEditor(hwnd, raceMinWidth, raceMinHeight)
		return 0
	case 0x0024:
		applyResizeLimits(hwnd, lp)
		return 0
	case 0x0005:
		if wp != 1 && len(raceFields) > 0 && windowViewports[hwnd] != nil {
			layoutFixedEditor(hwnd, raceMinWidth, raceMinHeight)
		}
		return 0
	case 0x002b:
		if drawModernButton(hwnd, lp) {
			return 1
		}
	case 0x0133, 0x0134:
		return styleEditColor(wp)
	case 0x0138:
		return styleStatic(wp, lp, false)
	case WM_COMMAND:
		id := int(wp & 0xffff)
		if id == 102 {
			procDestroy.Call(hwnd)
			return 0
		}
		if id == 100 || id == 101 {
			r, err := editorRace()
			if err != nil {
				procMessage.Call(hwnd, uintptr(unsafe.Pointer(ptr(err.Error()))), uintptr(unsafe.Pointer(ptr("Custom race"))), MB_ICONWARNING)
				return 0
			}
			if id == 101 {
				path := pickFile(true, "Custom race (*.json)\x00*.json\x00\x00", "json")
				if path != "" {
					if err := srcapp.SaveRaceDefinition(path, *r); err != nil {
						msgbox(err.Error(), MB_ICONWARNING)
					}
				}
			} else {
				if err := app.char.SelectPackRace(*r); err != nil {
					msgbox(err.Error(), MB_ICONWARNING)
					return 0
				}
				app.populateRaces()
				if r.Priority == "" {
					selectCombo(ID_METHOD, "Build Points")
				}
				app.dirty = true
				app.update()
				procDestroy.Call(hwnd)
			}
		}
		return 0
	case WM_CLOSE:
		procDestroy.Call(hwnd)
		return 0
	case WM_DESTROY:
		delete(windowViewports, hwnd)
		raceWindow = 0
		user32.NewProc("EnableWindow").Call(window, 1)
		user32.NewProc("SetForegroundWindow").Call(window)
		return 0
	}
	r, _, _ := procDef.Call(hwnd, uintptr(ev), wp, lp)
	return r
}
