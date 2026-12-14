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
	if !isShown(ID_STRESS_RULES) || app.char.StressRules || send(app.controls[ID_STRESS_RULES], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("optional Stress rules must initially be unchecked")
	}
	send(app.controls[ID_STRESS_RULES], 0x00f5, 0, 0) // BM_CLICK
	if !app.char.StressRules || !app.dirty {
		t.Fatal("Stress checkbox did not update character")
	}
	app.populate()
	if send(app.controls[ID_STRESS_RULES], BM_GETCHECK, 0, 0) != BST_CHECKED {
		t.Fatal("saved setting not populated")
	}
	send(app.controls[ID_STRESS_RULES], 0x00f5, 0, 0)
	if app.char.StressRules {
		t.Fatal("Stress checkbox did not switch off")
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
	if !isShown(ID_RESULTS) || isShown(ID_NAME) || isShown(ID_STRESS_RULES) || !isShown(ID_SUMMARY) || app.char.Name != "Navigation check" {
		t.Fatal("catalog navigation")
	}
	// Exercise actual catalog controls with synthetic flagged items; no published
	// gear entries are assumed or created by this UI regression test.
	originalMatches := app.matches
	app.matches = []srcapp.Item{
		{ID: 99991, Name: "GM priced test", Kind: "gear", Fields: map[string]interface{}{"GMApprovalRequired": true, "$Cost": "750"}},
		{ID: 99992, Name: "GM unpriced test", Kind: "gear", Fields: map[string]interface{}{"GMApprovalRequired": true, "GMPriceRequired": true}},
	}
	h := app.controls[ID_RESULTS]
	send(h, LB_RESETCONTENT, 0, 0)
	for _, item := range app.matches {
		send(h, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(item.Name))))
	}
	send(h, 0x0186, 0, 0) // LB_SETCURSEL
	send(hwnd, WM_COMMAND, uintptr(ID_RESULTS|1<<16), 0)
	if !isShown(ID_GM_APPROVAL) || isShown(ID_GM_PRICE) || send(app.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("priced approval controls")
	}
	send(app.controls[ID_GM_APPROVAL], 0x00f5, 0, 0)
	send(h, 0x0186, 1, 0)
	send(hwnd, WM_COMMAND, uintptr(ID_RESULTS|1<<16), 0)
	if !isShown(ID_GM_PRICE) || send(app.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("approval carried to new selection")
	}
	send(app.controls[ID_GM_APPROVAL], 0x00f5, 0, 0)
	set(app.controls[ID_GM_PRICE], "350")
	before := len(app.char.Gear)
	app.perform(ID_ADD)
	if len(app.char.Gear) != before+1 || !app.char.Gear[before].GMApproved || *app.char.Gear[before].UnitCost != 350 || get(app.controls[ID_GM_PRICE]) != "" || send(app.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("approval acquisition or reset failed")
	}
	app.char.Gear = app.char.Gear[:before]
	app.matches = originalMatches
	app.search()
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
	beforeDraft := get(contentsFields[17])
	openQuoteEditor(contentsWindow)
	set(quoteFields[5], "99")
	send(quoteWindow, WM_COMMAND, 102, 0)
	if get(contentsFields[17]) != beforeDraft {
		t.Fatal("cancel modified draft")
	}
	for _, tc := range []struct {
		button int
		kind   string
		group  string
	}{
		{ID_CUSTOM_VEHICLE, "vehicle", "Vehicles"},
		{ID_CUSTOM_WEAPON, "weapon", "Gear"},
	} {
		send(hwnd, WM_COMMAND, uintptr(tc.button), 0)
		style, _, _ := user32.NewProc("GetWindowLongW").Call(contentsFields[109], ^uintptr(15))
		if contentsGroup != tc.group || contentsImportType != tc.kind || style&WS_VISIBLE == 0 || send(contentsFields[109], BM_GETCHECK, 0, 0) != 0 {
			t.Fatalf("%s import control did not open unchecked", tc.kind)
		}
		set(contentsFields[10], "Player-entered "+tc.kind)
		set(contentsFields[15], "SR3 statistics and shop modifications entered by player")
		set(contentsFields[16], "2500")
		if err := contentsApply(); err == nil {
			t.Fatalf("%s accepted without authorization", tc.kind)
		}
		send(contentsFields[109], 0x00f5, 0, 0)
		if err := contentsApply(); err != nil {
			t.Fatalf("%s manual import failed: %v", tc.kind, err)
		}
		list := app.char.Possessions(tc.group)
		p := (*list)[len(*list)-1]
		if p.CustomShopType != tc.kind || !p.CustomShopAuthorized || p.GMApproved || p.UnitCost == nil || *p.UnitCost != 2500 {
			t.Fatalf("%s import not saved: %+v", tc.kind, p)
		}
		*list = (*list)[:len(*list)-1]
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

func TestEmbeddedAppIcon(t *testing.T) {
	inst, _, _ := procModule.Call(0)
	group, _, err := kernel32.NewProc("FindResourceW").Call(inst, 1, 14) // RT_GROUP_ICON/1.
	if group == 0 {
		t.Fatal("embedded icon group missing", err)
	}
	size, _, _ := kernel32.NewProc("SizeofResource").Call(inst, group)
	if size != 6+7*14 {
		t.Fatal("unexpected icon group size", size)
	}
	for _, pixels := range []uintptr{16, 32} {
		icon, _, err := user32.NewProc("LoadImageW").Call(inst, 1, IMAGE_ICON, pixels, pixels, 0)
		if icon == 0 {
			t.Fatalf("could not load %d-pixel app icon: %v", pixels, err)
		}
		user32.NewProc("DestroyIcon").Call(icon)
	}
}
