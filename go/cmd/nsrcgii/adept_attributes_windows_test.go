//go:build windows

package main

import (
	"nsrcgii/srcapp"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeAdeptAttributeEdit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("APPDATA", t.TempDir())
	inst, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeAdeptAttributeTest")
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
	app.char = srcapp.NewCharacter()
	app.char.MagicType = "Adept"
	app.char.Attributes["Quickness"] = 4
	app.char.Priority = map[string]string{"Magic": "B", "Attributes": "A", "Skills": "C", "Resources": "D", "Race": "E"}
	for _, it := range app.catalog.Entries {
		if it.ID == 4836 {
			app.char.AddItem(it)
			break
		}
	}
	if len(app.char.AdeptPowers) != 1 {
		t.Fatal("catalog power missing")
	}
	app.populate()
	openContents()
	if contentsWindow == 0 {
		t.Fatal("editor not open")
	}
	defer func() {
		if contentsWindow != 0 {
			contentsDirty = false
			procDestroy.Call(contentsWindow)
		}
	}()
	contentsGroup = "Adept powers"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	set(contentsFields[11], "2")
	refreshAdeptAttributeCost()
	if get(contentsFields[13]) != "+2QCK" || get(contentsFields[16]) != "1" {
		t.Fatal("incorrect live editor preview", get(contentsFields[13]), get(contentsFields[16]))
	}
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.Attributes["Quickness"] != 4 || app.char.CurrentAttribute("Quickness") != 6 || app.char.AdeptPowers[0].Modifiers != "+2QCK" || !strings.Contains(get(app.controls[ID_SUMMARY]), "Quickness: 6 (base 4)") {
		t.Fatal("power edit lost base or calculated attribute", app.char.Summary())
	}
	if !strings.Contains(get(app.controls[ID_ATTR_TITLE]), "cost | current") {
		t.Fatal("effective attribute indicator missing")
	}
}
