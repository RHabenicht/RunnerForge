//go:build windows

package main

import (
	"fmt"
	"math"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
)

func designGroup() bool {
	return contentsGroup == "Vehicle designer" || contentsGroup == "Weapon designer"
}

func openBookDesigner(kind string) {
	if kind != "weapon" && kind != "vehicle" {
		return
	}
	if contentsWindow != 0 && !contentsMayDiscard(contentsWindow) {
		return
	}
	openContents()
	if contentsWindow == 0 {
		return
	}
	contentsGroup = "Weapon designer"
	if kind == "vehicle" {
		contentsGroup = "Vehicle designer"
	}
	for i, group := range editorGroups() {
		if group == contentsGroup {
			send(contentsFields[1], CB_SETCURSEL, uintptr(i), 0)
			break
		}
	}
	contentsImportType = ""
	contentsRefresh()
}

func designIndex() (string, int, error) {
	if contentsIndex < 0 || contentsIndex >= len(contentsDesignIndices) {
		return "", -1, fmt.Errorf("select a saved design")
	}
	if contentsGroup == "Vehicle designer" {
		return "Vehicles", contentsDesignIndices[contentsIndex], nil
	}
	return "Gear", contentsDesignIndices[contentsIndex], nil
}

func parseDesignQuantity() (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[17])))
	if err != nil || n < 1 || n > 1000000 {
		return 0, fmt.Errorf("quantity must be 1–1,000,000")
	}
	return n, nil
}

func vehicleDesignDraft() (srcapp.VehicleDesign, error) {
	fields := [3]int{}
	for i, id := range []int{13, 14, 15} {
		n, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[id])))
		if err != nil {
			return srcapp.VehicleDesign{}, fmt.Errorf("enter whole-number speed, acceleration and load")
		}
		fields[i] = n
	}
	cargo, err := strconv.ParseFloat(strings.TrimSpace(get(contentsFields[16])), 64)
	if err != nil || math.IsNaN(cargo) || math.IsInf(cargo, 0) || cargo < 0 || cargo > 100000 {
		return srcapp.VehicleDesign{}, fmt.Errorf("enter cargo in CF, with at most one decimal place")
	}
	tenths := int(math.Round(cargo * 10))
	if math.Abs(cargo*10-float64(tenths)) > 1e-8 {
		return srcapp.VehicleDesign{}, fmt.Errorf("cargo must have at most one decimal place")
	}
	return srcapp.VehicleDesign{Name: strings.TrimSpace(get(contentsFields[10])),
		Chassis: strings.TrimSpace(get(contentsFields[11])), PowerPlant: strings.TrimSpace(get(contentsFields[12])),
		Speed: fields[0], Acceleration: fields[1], Load: fields[2], CargoTenths: tenths}, nil
}

func weaponDesignDraft() (srcapp.WeaponDesign, error) {
	d := srcapp.WeaponDesign{Name: strings.TrimSpace(get(contentsFields[10])),
		Frame: strings.TrimSpace(get(contentsFields[11])), Mode: strings.TrimSpace(get(contentsFields[14])),
		AmmoLoad: strings.TrimSpace(get(contentsFields[15])), Options: map[string]int{}}
	for _, entry := range strings.Split(get(contentsFields[12]), ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		name, level := entry, 1
		if strings.Contains(entry, "=") {
			var value string
			name, value, _ = strings.Cut(entry, "=")
			var err error
			level, err = strconv.Atoi(strings.TrimSpace(value))
			if err != nil || level < 1 {
				return d, fmt.Errorf("enter design options as Name=level, separated by commas")
			}
		}
		name = strings.TrimSpace(name)
		if name == "" || d.Options[name] != 0 {
			return d, fmt.Errorf("enter each design option once by its book name")
		}
		d.Options[name] = level
	}
	for _, entry := range strings.Split(get(contentsFields[13]), ",") {
		if name := strings.TrimSpace(entry); name != "" {
			d.Mods = append(d.Mods, name)
		}
	}
	capacity := strings.TrimSpace(get(contentsFields[16]))
	if capacity != "" {
		var err error
		d.AmmoCapacity, err = strconv.Atoi(capacity)
		if err != nil || d.AmmoCapacity < 0 {
			return d, fmt.Errorf("enter a nonnegative whole-number ammo capacity")
		}
	}
	return d, nil
}

func previewDesignContents() {
	if contentsGroup == "Vehicle designer" {
		d, err := vehicleDesignDraft()
		if err == nil {
			var q srcapp.VehicleDesignQuote
			q, err = d.Quote()
			if err == nil {
				set(contentsFields[116], fmt.Sprintf("%d DP • ¥%d each • %s\r\nSpeed/Accel %s • Cargo/Load %s", q.DesignPoints, q.Nuyen, q.Stats["Handling"], q.Stats["Speed/Accel"], q.Stats["Cargo/Load"]))
				return
			}
		}
		set(contentsFields[116], "Check the book values.\r\n"+err.Error())
		return
	}
	d, err := weaponDesignDraft()
	if err == nil {
		var q srcapp.WeaponDesignQuote
		q, err = d.Quote()
		if err == nil {
			set(contentsFields[116], fmt.Sprintf("%d DP • ¥%d each • %d%s %s\r\nAmmo %d (%s) • RC %d • %.2f kg", q.DesignPoints, q.Nuyen, q.Power, q.Damage, q.Mode, q.Ammo, q.Load, q.Recoil, float64(q.WeightGrams)/1000))
			return
		}
	}
	set(contentsFields[116], "Check the book values.\r\n"+err.Error())
}

func loadDesignContents() {
	var labels []string
	if contentsGroup == "Vehicle designer" {
		labels = []string{"Design name", "Rigger 3 Revised chassis", "Power plant (Gasoline)", "Speed", "Acceleration", "Load (kg)", "Cargo (CF)", "Quantity"}
	} else {
		labels = []string{"Design name", "Cannon Companion frame", "Design options (Name=level, comma-separated)", "Modifications (comma-separated)", "Firing mode (blank = base)", "Ammo loading (blank = base)", "Ammo capacity (0 = base)", "Quantity"}
	}
	for i, label := range labels {
		id := 10 + i
		set(contentsLabels[id], label)
		procShow.Call(contentsLabels[id], SW_SHOW)
		procShow.Call(contentsFields[id], SW_SHOW)
	}
	checked := uintptr(0)
	if contentsGroup == "Vehicle designer" {
		d := srcapp.VehicleDesign{Chassis: "Skiff", PowerPlant: "Gasoline", Speed: 45, Acceleration: 5, Load: 250, CargoTenths: 60}
		if contentsIndex >= 0 {
			_, index, err := designIndex()
			if err == nil && app.char.Vehicles[index].VehicleDesign != nil {
				d = *app.char.Vehicles[index].VehicleDesign
				if app.char.Vehicles[index].CustomShopAuthorized {
					checked = BST_CHECKED
				}
				set(contentsFields[17], strconv.Itoa(app.char.Vehicles[index].Count()))
			}
		}
		set(contentsFields[10], d.Name)
		set(contentsFields[11], d.Chassis)
		set(contentsFields[12], d.PowerPlant)
		set(contentsFields[13], strconv.Itoa(d.Speed))
		set(contentsFields[14], strconv.Itoa(d.Acceleration))
		set(contentsFields[15], strconv.Itoa(d.Load))
		set(contentsFields[16], fmt.Sprintf("%.1f", float64(d.CargoTenths)/10))
	} else {
		d := srcapp.WeaponDesign{Frame: "Light Pistol"}
		if contentsIndex >= 0 {
			_, index, err := designIndex()
			if err == nil && app.char.Gear[index].WeaponDesign != nil {
				d = *app.char.Gear[index].WeaponDesign
				if app.char.Gear[index].CustomShopAuthorized {
					checked = BST_CHECKED
				}
				set(contentsFields[17], strconv.Itoa(app.char.Gear[index].Count()))
			}
		}
		set(contentsFields[10], d.Name)
		set(contentsFields[11], d.Frame)
		options := []string{}
		for _, name := range []string{"Barrel Extension", "Barrel Reduction", "Bullpup Configuration", "Ceramic Components", "Easy Breakdown", "Flechette Only", "Heavy Barrel", "High-Velocity Capability", "Improved Concealability", "Improved FCU", "Increased Power", "Melee Hardening", "Metahuman Design", "Recoil Compensation", "Selectable Clip", "Weight Decrease"} {
			if level := d.Options[name]; level > 0 {
				options = append(options, fmt.Sprintf("%s=%d", name, level))
			}
		}
		set(contentsFields[12], strings.Join(options, ", "))
		set(contentsFields[13], strings.Join(d.Mods, ", "))
		set(contentsFields[14], d.Mode)
		set(contentsFields[15], d.AmmoLoad)
		set(contentsFields[16], strconv.Itoa(d.AmmoCapacity))
	}
	if strings.TrimSpace(get(contentsFields[17])) == "" {
		set(contentsFields[17], "1")
	}
	set(contentsFields[109], "Authorize custom "+strings.ToLower(strings.TrimSuffix(contentsGroup, " designer"))+" shop import")
	send(contentsFields[109], BM_SETCHECK, checked, 0)
	procShow.Call(contentsFields[109], SW_SHOW)
	previewDesignContents()
}

func applyDesignContents() error {
	quantity, err := parseDesignQuantity()
	if err != nil {
		return err
	}
	authorized := send(contentsFields[109], BM_GETCHECK, 0, 0) == BST_CHECKED
	var p srcapp.Possession
	group := "Gear"
	if contentsGroup == "Vehicle designer" {
		group = "Vehicles"
		var d srcapp.VehicleDesign
		d, err = vehicleDesignDraft()
		if err == nil {
			p, err = d.Possession(authorized)
		}
	} else {
		var d srcapp.WeaponDesign
		d, err = weaponDesignDraft()
		if err == nil {
			p, err = d.Possession(authorized)
		}
	}
	if err != nil {
		return err
	}
	p.Quantity = quantity
	if contentsIndex < 0 {
		*app.char.Possessions(group) = append(*app.char.Possessions(group), p)
	} else {
		_, index, err := designIndex()
		if err != nil {
			return err
		}
		if err := app.char.ReplacePossession(group, index, &p); err != nil {
			return err
		}
	}
	app.dirty = true
	app.update()
	contentsRefresh()
	return nil
}

func removeDesignContents() error {
	group, index, err := designIndex()
	if err != nil {
		return err
	}
	return app.char.ReplacePossession(group, index, nil)
}

func showDesignHelp() {
	if contentsGroup == "Vehicle designer" {
		msgbox("Rigger 3 Revised pp.113–115, 198, 202. Supported gasoline chassis:\n"+strings.Join(srcapp.VehicleChassisNames(), ", ")+"\n\nThe worksheet adjusts speed, acceleration, load and cargo from each printed base. It enforces the book's limits and computes a price.", MB_OK)
		return
	}
	msgbox("Cannon Companion pp.74–83. Frames:\n"+strings.Join(srcapp.WeaponFrameNames(), ", ")+"\n\nOptions (use Name=level, e.g. Increased Power=2): Barrel Extension, Barrel Reduction, Bullpup Configuration, Ceramic Components, Easy Breakdown, Flechette Only, Heavy Barrel, High-Velocity Capability, Improved Concealability, Improved FCU, Increased Power, Melee Hardening, Metahuman Design, Recoil Compensation, Selectable Clip, Weight Decrease.\n\nModifications: Foregrip, Shock Pads, Gas Vent II/III/IV, Smartgun System (Internal/External), Silencer, Sound Suppressor, Laser Sight, Bipod, Personalized Grip. Frame-specific limits apply.", MB_OK)
}
