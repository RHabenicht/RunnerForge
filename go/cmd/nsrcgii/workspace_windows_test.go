//go:build windows

package main

import (
	"nsrcgii/srcapp"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeWorkspaceNavigationAndQuote(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeWorkspaceTest")
	wc := wndclassex{WndProc: syscall.NewCallback(wndProc), Instance: inst, Background: 7, ClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if ok, _, err := procReg.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		t.Fatal(err)
	}
	hwnd, _, err := procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr(title))), WS_OVERLAPPEDWINDOW, 0, 0, 1100, 760, 0, 0, inst, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroy.Call(hwnd)
	isShown := func(id int) bool {
		v, _, _ := user32.NewProc("GetWindowLongW").Call(app.controls[id], ^uintptr(15))
		return v&WS_VISIBLE != 0
	}
	if !isShown(ID_NAME) || isShown(ID_RESULTS) || !isShown(ID_BP_MAGIC) {
		t.Fatal("initial setup visibility")
	}
	if get(app.controls[ID_ESSENCE_VALUE]) != "6.00" || get(app.controls[ID_FUNDS_VALUE]) == "" {
		t.Fatal("overview totals missing")
	}
	if drawThemeEnabled {
		style, _, _ := user32.NewProc("GetWindowLongW").Call(app.controls[ID_SAVE], ^uintptr(15))
		if style&0xf != 0xb {
			t.Fatal("Save is not owner-drawn")
		}
		style, _, _ = user32.NewProc("GetWindowLongW").Call(app.controls[ID_RESULTS], ^uintptr(15))
		if style&0x50 != 0x50 || send(app.controls[ID_RESULTS], 0x01a1, 0, 0) != 44 {
			t.Fatal("catalog row style")
		}
	}
	selectCombo(ID_METHOD, "Build Points")
	refreshMainPage()
	if !isShown(ID_BP_BUDGET) || isShown(ID_PRIORITY) || !isShown(ID_BP_MAGIC) {
		t.Fatal("BP visibility")
	}
	set(app.controls[ID_NAME], "Navigation check")
	send(hwnd, WM_COMMAND, ID_CATALOG_PAGE, 0)
	if !isShown(ID_RESULTS) || isShown(ID_NAME) || !isShown(ID_SUMMARY) || app.char.Name != "Navigation check" {
		t.Fatal("catalog navigation")
	}
	send(hwnd, WM_COMMAND, ID_SETUP_PAGE, 0)
	if get(app.controls[ID_NAME]) != "Navigation check" || !isShown(ID_NAME) {
		t.Fatal("return to setup")
	}
	openContents()
	if contentsWindow == 0 {
		t.Fatal("record editor")
	}
	defer func() {
		if quoteWindow != 0 {
			procDestroy.Call(quoteWindow)
		}
		if contentsWindow != 0 {
			contentsDirty = false
			procDestroy.Call(contentsWindow)
		}
	}()
	contentsGroup = "Cyberdeck loadout"
	contentsRefresh()
	initial := srcapp.DeckConstruction{ASIST: "hot", Wireless: "radio", WirelessRating: 3, WirelessDeviceCost: 500, ICCM: true, Hardwired: "bod,masking"}
	set(contentsFields[17], initial.String())
	openQuoteEditor(contentsWindow)
	if quoteWindow == 0 {
		t.Fatal("quote editor")
	}
	if !quoteChecked(2) || quoteChoice(8, quoteWireless) != "radio" || get(quoteFields[9]) != "3" {
		t.Fatal("quote was not loaded")
	}
	set(quoteFields[5], "88")
	send(quoteWindow, WM_COMMAND, 100, 0)
	parsed, e := srcapp.ParseDeckConstruction(get(contentsFields[17]))
	if e != nil || parsed == nil || parsed.CableCost != 88 || parsed.WirelessRating != 3 || !parsed.ICCM {
		t.Fatalf("quote roundtrip: %+v %v", parsed, e)
	}
	if app.char.DeckLoadout != nil {
		t.Fatal("quote options prematurely changed character")
	}
	before := get(contentsFields[17])
	openQuoteEditor(contentsWindow)
	set(quoteFields[5], "99")
	send(quoteWindow, WM_COMMAND, 102, 0)
	if get(contentsFields[17]) != before {
		t.Fatal("cancel modified draft")
	}
}

func TestEmbeddedVisualStylesManifest(t *testing.T) {
	inst, _, _ := procModule.Call(0)
	res, _, err := kernel32.NewProc("FindResourceW").Call(inst, 1, 24)
	if res == 0 {
		t.Fatal("embedded manifest missing", err)
	}
	size, _, _ := kernel32.NewProc("SizeofResource").Call(inst, res)
	if size < 100 {
		t.Fatal("invalid manifest size", size)
	}
}
