//go:build windows

package main

import (
	"nsrcgii/srcapp"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeCustomRaceEditor(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeEditorTest")
	wc := wndclassex{WndProc: syscall.NewCallback(wndProc), Instance: inst, Background: 7, ClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if ok, _, err := procReg.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		t.Fatal(err)
	}
	hwnd, _, err := procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr(title))), WS_OVERLAPPEDWINDOW, 0, 0, 1025, 800, 0, 0, inst, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroy.Call(hwnd)
	pack, packErr := srcapp.LoadRacePack("../../../race-packs/NightLife-Rebuilt-Races.dat")
	if packErr != nil {
		t.Fatal(packErr)
	}
	loadedRaces = pack.Races
	app.populateRaces()
	selectCombo(ID_RACE, "Halfling (NightLife)")
	app.sync()
	if app.char.CustomRace == nil || app.char.CustomRace.BuildPointCost != 5 || app.char.CustomRace.Priority != "D" {
		t.Fatal("pack selection failed")
	}
	selectCombo(ID_RACE, "Sasquatch (NightLife)")
	app.sync()
	if app.char.CustomRace.BuildPointCost != 15 || app.char.CustomRace.Priority != "B" {
		t.Fatal("Sasquatch selection failed")
	}
	selectCombo(ID_RACE, "Elf")
	app.sync()
	if app.char.RaceTemplate().BuildPointCost != 10 {
		t.Fatal("default race changed")
	}
	loadedRaces = nil
	app.char = srcapp.NewCharacter()
	app.populate()
	app.char.Race = "Night One"
	app.populateRaces()
	openRaceEditor()
	if raceWindow == 0 {
		t.Fatal("editor did not open")
	}
	defer func() {
		if raceWindow != 0 {
			procDestroy.Call(raceWindow)
		}
	}()
	if get(raceFields[1]) != "Night One (custom)" || get(raceFields[2]) != "15" || get(raceFields[11]) != "2" {
		t.Fatal("built-in template not loaded")
	}
	set(raceFields[1], "Night One (rebuilt)")
	set(raceFields[2], "10")
	set(raceFields[3], "House rules")
	send(raceWindow, WM_COMMAND, 100, 0)
	if raceWindow != 0 || !app.dirty || app.char.Race != "Night One (rebuilt)" || app.char.BuildPoints == nil {
		t.Fatal("editor did not apply race")
	}
	if app.char.CustomRace.BuildPointCost != 10 || app.char.EffectiveAttribute("Quickness") != 3 {
		t.Fatal("custom mechanics not applied")
	}
	set(app.controls[ID_BP_BUDGET], "20")
	app.update()
	if !strings.Contains(get(app.controls[ID_SUMMARY]), "budget exceeded") {
		t.Fatal("lowered budget did not flag overspend")
	}
	set(app.controls[ID_BP_BUDGET], "120")
	app.update()
	if strings.Contains(get(app.controls[ID_SUMMARY]), "budget exceeded") {
		t.Fatal("raised budget retained overspend")
	}
	path := filepath.Join(t.TempDir(), "character.json")
	if err := srcapp.SaveJSON(path, app.char); err != nil {
		t.Fatal(err)
	}
	loaded, err := srcapp.LoadJSON(path)
	if err != nil || loaded.CustomRace == nil || loaded.CustomRace.BuildPointCost != 10 {
		t.Fatalf("save/load failed: %v", err)
	}
	openRaceEditor()
	set(raceFields[2], "1")
	send(raceWindow, WM_COMMAND, 102, 0)
	if app.char.CustomRace.BuildPointCost != 10 {
		t.Fatal("cancel modified character")
	}
	selectCombo(ID_METHOD, "Priority")
	app.update()
	openRaceEditor()
	if send(raceFields[4], CB_GETCURSEL, 0, 0) != 0 {
		t.Fatal("BP-only race did not initialize Priority selector")
	}
	send(raceFields[4], CB_SETCURSEL, 3, 0) // Priority C
	send(raceWindow, WM_COMMAND, 100, 0)
	if raceWindow != 0 || app.char.BuildPoints != nil || comboVal(ID_METHOD) != "Priority" || app.char.CustomRace.Priority != "C" {
		t.Fatal("editor did not preserve Priority creation")
	}
	if !strings.Contains(get(app.controls[ID_SUMMARY]), "requires Race priority C") {
		t.Fatal("Priority mismatch was not reported")
	}
	if err := srcapp.SaveJSON(path, app.char); err != nil {
		t.Fatal(err)
	}
	loaded, err = srcapp.LoadJSON(path)
	if err != nil || loaded.BuildPoints != nil || loaded.CustomRace.Priority != "C" {
		t.Fatalf("Priority character save/load failed: %v", err)
	}
	openRaceEditor()
	if send(raceFields[4], CB_GETCURSEL, 0, 0) != 3 {
		t.Fatal("saved Priority not initialized")
	}
	send(raceFields[4], CB_SETCURSEL, 2, 0)
	send(raceWindow, WM_COMMAND, 102, 0)
	if app.char.CustomRace.Priority != "C" {
		t.Fatal("cancel changed Priority")
	}
	openRaceEditor()
	send(raceFields[4], CB_SETCURSEL, 0, 0)
	send(raceWindow, WM_COMMAND, 100, 0)
	if app.char.BuildPoints == nil || app.char.CustomRace.Priority != "" {
		t.Fatal("BP-only race did not select Build Points")
	}
	openRaceEditor()
	send(raceFields[4], CB_SETCURSEL, 3, 0)
	send(raceWindow, WM_COMMAND, 100, 0)
	if app.char.BuildPoints == nil || app.char.CustomRace.Priority != "C" {
		t.Fatal("Priority-capable race did not preserve Build Point creation")
	}
	openContents()
	if contentsWindow == 0 {
		t.Fatal("contents editor did not open")
	}
	defer func() {
		if contentsWindow != 0 {
			contentsDirty = false
			procDestroy.Call(contentsWindow)
		}
	}()
	set(contentsFields[10], "Physics")
	set(contentsFields[11], "3")
	set(contentsFields[12], "Knowledge")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if len(app.char.Skills) != 1 || app.char.Skills[0].Class() != "Knowledge" {
		t.Fatal("knowledge skill not added")
	}
	contentsIndex = 0
	contentsLoad()
	set(contentsFields[11], "4")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if len(app.char.Skills) != 1 || app.char.Skills[0].Rating != 4 {
		t.Fatal("skill edit duplicated entry")
	}
	contentsIndex = 0
	send(contentsWindow, WM_COMMAND, 102, 0)
	if len(app.char.Skills) != 0 {
		t.Fatal("selected skill not removed")
	}
	contentsGroup = "Character"
	contentsRefresh()
	set(contentsFields[10], "Test real name")
	set(contentsFields[11], "30")
	set(contentsFields[15], "Test character notes")
	set(contentsFields[16], "2")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.RealName != "Test real name" || app.char.Notes != "Test character notes" || app.char.BuildPoints.ExtraKnowledge != 2 {
		t.Fatal("character details were not saved")
	}
	app.char.Career = true
	app.char.Attributes["Quickness"] = 4
	app.char.Skills = []srcapp.Rated{{Name: "Pistols", Rating: 3, Specialization: "Beretta"}}
	app.populate()
	app.dirty = true
	contentsGroup = "Skills"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	send(contentsWindow, WM_COMMAND, 104, 0)
	if app.char.Karma != 24 || app.char.Skills[0].Rating != 4 || app.char.Skills[0].SpecializationRating() != 5 {
		t.Fatal("native advancement action failed")
	}
	contentsGroup = "Attributes"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	send(contentsWindow, WM_COMMAND, 104, 0)
	if app.char.Attributes["Body"] != 2 || app.char.Karma != 20 {
		t.Fatal("attribute advancement overwritten by form sync")
	}
	contentsGroup = "Skills"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	set(contentsFields[13], "Ares")
	send(contentsWindow, WM_COMMAND, 105, 0)
	if app.char.Karma != 18 || app.char.Skills[0].AdditionalSpecializations["Ares"] != 5 {
		t.Fatal("new specialization purchase failed")
	}
	set(contentsFields[10], "Athletics")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.Karma != 17 || len(app.char.Skills) != 2 {
		t.Fatal("new skill purchase failed")
	}
	for _, group := range []string{"Contacts", "Lifestyles"} {
		contentsGroup = group
		contentsRefresh()
		contentsIndex = -1
		contentsLoad()
		set(contentsFields[10], "Test "+group)
		set(contentsFields[16], "1000")
		set(contentsFields[17], "3")
		if err := contentsApply(); err != nil {
			t.Fatal(err)
		}
		list := app.char.Possessions(group)
		if len(*list) != 1 || (*list)[0].Count() != 3 || *(*list)[0].UnitCost != 1000 {
			t.Fatalf("%s purchase not applied", group)
		}
		contentsIndex = 0
		contentsLoad()
		set(contentsFields[16], "2000")
		if err := contentsApply(); err != nil {
			t.Fatal(err)
		}
		if len(*list) != 1 || *(*list)[0].UnitCost != 2000 {
			t.Fatalf("%s edit did not replace entry", group)
		}
	}
	if got := app.char.ResourceAllocation(); got.Spent != 12000 || len(got.Issues) != 0 {
		t.Fatalf("native purchase spending: %+v", got)
	}
	app.char = srcapp.NewCharacter()
	app.char.BuildPoints = &srcapp.BuildPointAllocation{Budget: 120, Resources: 5000, Magic: "Mundane"}
	for _, name := range attrs {
		app.char.Attributes[name] = 4
	}
	app.populate()
	contentsGroup = "Ghoul creation"
	contentsRefresh()
	set(contentsFields[10], "Ghoul")
	set(contentsFields[11], "3")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.Ghoul == nil || app.char.EffectiveAttribute("Body") != 6 || app.char.Attributes["Body"] != 4 || app.char.Essence() != 5 {
		t.Fatal("native ghoul creation did not preserve ordinary purchases")
	}
	if err := app.char.BeginCareer(); err != nil {
		t.Fatal(err)
	}
	if err := contentsApply(); err == nil {
		t.Fatal("native ghoul choices changed after career start")
	}
	app.char = srcapp.NewCharacter()
	app.char.BuildPoints = &srcapp.BuildPointAllocation{Budget: 120, Resources: 5000, Magic: "Mundane"}
	app.populate()
	contentsGroup = "Shapeshifter creation"
	contentsRefresh()
	set(contentsFields[10], "Bear")
	set(contentsFields[11], "Animal")
	set(contentsFields[13], "2")
	set(contentsFields[14], "3")
	set(contentsFields[16], "4")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.Race != "Bear shapeshifter" || comboVal(ID_RACE) != app.char.Race || app.char.EffectiveAttribute("Body") != 6 || app.char.Attributes["Body"] != 1 || app.char.AttributeSpent() != 15 {
		t.Fatal("native shapeshifter purchases or metatype selection")
	}
	if err := app.char.BeginCareer(); err != nil {
		t.Fatal(err)
	}
	app.char.Karma = 100
	app.populate()
	contentsGroup = "Attributes"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	send(contentsWindow, WM_COMMAND, 104, 0)
	if app.char.Shapeshifter.AnimalAttributes["Body"] != 3 || app.char.Attributes["Body"] != 1 || app.char.Karma != 86 {
		t.Fatal("native animal advancement overwrote human form")
	}
	contentsGroup = "Shapeshifter creation"
	contentsRefresh()
	set(contentsFields[11], "Human")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.EffectiveAttribute("Body") != 3 || !app.char.AdeptPowersActive() {
		t.Fatal("native form switch failed")
	}
	app.char = srcapp.NewCharacter()
	app.char.Cyberware = []srcapp.Possession{{Name: "Synthetic arm", CatalogID: 4325, Grade: "Alpha", EssenceCost: 1}, {Name: "Datajack", CatalogID: 4263, EssenceCost: .2}}
	app.populate()
	contentsGroup = "Implant installation"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	set(contentsFields[11], "left arm")
	set(contentsFields[13], "left arm")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	contentsIndex = 1
	contentsLoad()
	set(contentsFields[12], "left arm")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.Cyberware[0].LimbPosition != "left arm" {
		t.Fatal("native limb position not saved")
	}
	rows, issues := app.char.ImplantCapacityReport()
	if len(issues) != 0 || len(rows) != 1 || rows[0].Capacity != 4.5 || rows[0].Used != .5 {
		t.Fatalf("native implant assignment: %+v %+v", rows, issues)
	}
	app.char.Cyberware = append(app.char.Cyberware, srcapp.Possession{Name: "Eyes", CatalogID: 4181, EssenceCost: .2}, srcapp.Possession{Name: "Low light", CatalogID: 4214, EssenceCost: .2})
	contentsRefresh()
	contentsIndex = 2
	contentsLoad()
	set(contentsFields[11], "eye")
	set(contentsFields[16], "yes")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	contentsIndex = 3
	contentsLoad()
	set(contentsFields[12], "eye")
	set(contentsFields[17], "yes")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	sensory, si := app.char.SensoryCapacityReport()
	if len(si) != 0 || len(sensory) != 1 || sensory[0].Allowance != .25 || sensory[0].Exempt != .15 {
		t.Fatalf("native sensory assignment: %+v %+v", sensory, si)
	}
	contentsGroup = "Cyberware"
	contentsRefresh()
	contentsIndex = 0
	contentsLoad()
	if get(contentsFields[10]) != "Synthetic arm" {
		t.Fatal("installation editor altered purchase name")
	}
	app.char.Cyberware = append(app.char.Cyberware, srcapp.Possession{Name: "Stepped wired reflexes", CatalogID: 4079})
	contentsGroup = "Initiative profiles"
	contentsRefresh()
	set(contentsFields[10], "1")
	set(contentsFields[11], "8")
	set(contentsFields[12], "2")
	set(contentsFields[13], "hot")
	set(contentsFields[14], "pure DNI")
	if err := contentsApply(); err != nil {
		t.Fatal(err)
	}
	if app.char.WiredActiveLevel == nil || *app.char.WiredActiveLevel != 1 {
		t.Fatal("native wired setting not saved")
	}
	if m, ok := app.char.MatrixProfile(); !ok || m.Dice != 4 {
		t.Fatalf("native Matrix setting: %+v", m)
	}
	app.char.Decks = []srcapp.Possession{{Name: "CMT Avatar"}}
	contentsGroup = "Cyberdeck loadout"
	contentsRefresh()
	set(contentsFields[10], "CMT Avatar")
	set(contentsFields[11], "7/5/5/6/5")
	set(contentsFields[14], "20")
	set(contentsFields[15], "Sleaze|6|108|active\r\nBrowse|6|36|active\r\nArmor|6|108|stored")
	if err := contentsApply(); err != nil {
		t.Fatalf("native stock deck editor: %v", err)
	}
	if app.char.DeckLoadout == nil || app.char.DeckLoadout.DetectionFactor() != 6 || app.char.DeckLoadout.StorageMP != 1400 || len(app.char.DeckIssues()) != 0 {
		t.Fatalf("native deck loadout: %+v, issues: %v", app.char.DeckLoadout, app.char.DeckIssues())
	}
	if app.char.MatrixSetup.MPCP != 7 || app.char.MatrixSetup.ResponseIncrease != 1 || app.char.MatrixSetup.Interface != "hot" {
		t.Fatalf("native Matrix synchronization: %+v", app.char.MatrixSetup)
	}
	set(contentsFields[15], "Sleaze|8|108|active")
	if err := contentsApply(); err == nil || app.char.DeckLoadout.Utilities[0].Rating != 6 {
		t.Fatal("invalid native deck edit changed the saved loadout")
	}
	set(contentsFields[10], "")
	if err := contentsApply(); err != nil || app.char.DeckLoadout != nil || app.char.MatrixSetup.MPCP != 7 {
		t.Fatalf("native deck clear did not retain independent Matrix profile: %v", err)
	}
	contentsDirty = false
	procDestroy.Call(contentsWindow)
	resizeMain(1000, 550)
	var rect rectangle
	user32.NewProc("GetWindowRect").Call(app.controls[ID_RESULTS], uintptr(unsafe.Pointer(&rect)))
	wantHeight := max(50, workspaceBounds(1000, 550).bottom-429)
	if gotHeight := int(rect.Bottom - rect.Top); gotHeight != wantHeight {
		t.Fatalf("catalog panel height after resize = %d, want %d", gotHeight, wantHeight)
	}

}
