package srcapp

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Base frames: Cannon Companion p.75. Weapon design is opt-in, and the
// narrower option list below intentionally refuses anything not checked in
// the printed design and customization rules (pp.74–83).
type weaponFrame struct {
	Power, Conceal, WeightGrams, Ammo, FCUQuarters, DP int
	Damage, Mode, Load, Class                          string
	Mounts                                             []string
	Options                                            map[string]int
	Modes, Loads                                       []string
}

func optionCaps(pairs ...any) map[string]int {
	m := map[string]int{}
	for i := 0; i < len(pairs); i += 2 {
		m[pairs[i].(string)] = pairs[i+1].(int)
	}
	return m
}

var bookWeaponFrames = map[string]weaponFrame{
	"Hold-Out Pistol":    {4, 8, 500, 4, 4, 25, "L", "SS", "clip", "pistol", nil, optionCaps("Ceramic Components", 3, "Flechette Only", 1, "Improved Concealability", 2, "Increased Power", 1, "Melee Hardening", 1, "Metahuman Design", 1), []string{"SA"}, []string{"break"}},
	"Light Pistol":       {6, 6, 1250, 12, 6, 90, "L", "SA", "clip", "pistol", []string{"Barrel", "Top"}, optionCaps("Ceramic Components", 3, "Flechette Only", 1, "Improved Concealability", 2, "Improved FCU", 2, "Increased Power", 1, "Melee Hardening", 1, "Metahuman Design", 1, "Weight Decrease", 2), []string{"SS", "BF", "SA/BF"}, []string{"break", "magazine", "cylinder"}},
	"Machine Pistol":     {6, 6, 3500, 30, 4, 180, "L", "SA/BF", "clip", "pistol", []string{"Barrel", "Top"}, optionCaps("Ceramic Components", 3, "Flechette Only", 1, "Heavy Barrel", 1, "Improved Concealability", 2, "Improved FCU", 6, "Increased Power", 1, "Melee Hardening", 1, "Metahuman Design", 1, "Recoil Compensation", 1, "Selectable Clip", 1, "Weight Decrease", 2), []string{"FA", "BF/FA"}, nil},
	"Heavy Pistol":       {9, 5, 2750, 10, 8, 120, "M", "SA", "clip", "pistol", []string{"Barrel", "Top"}, optionCaps("Ceramic Components", 3, "Flechette Only", 1, "Heavy Barrel", 1, "Improved Concealability", 2, "Improved FCU", 4, "Increased Power", 1, "Melee Hardening", 1, "Metahuman Design", 1, "Recoil Compensation", 1, "Weight Decrease", 6), []string{"SS", "BF", "SA/BF"}, []string{"break", "magazine", "cylinder"}},
	"Submachine Gun":     {6, 4, 4000, 20, 6, 100, "M", "SA/BF", "clip", "smg", []string{"Barrel", "Top", "Under"}, optionCaps("Ceramic Components", 1, "Heavy Barrel", 1, "High-Velocity Capability", 1, "Improved Concealability", 2, "Improved FCU", 4, "Increased Power", 1, "Melee Hardening", 1, "Metahuman Design", 1, "Recoil Compensation", 2, "Selectable Clip", 1, "Weight Decrease", 8), []string{"BF", "FA", "BF/FA", "SA/BF/FA"}, nil},
	"Shotgun":            {8, 3, 4500, 5, 10, 130, "S", "SA", "magazine", "shotgun", []string{"Barrel", "Top", "Under"}, optionCaps("Barrel Extension", 1, "Barrel Reduction", 1, "Bullpup Configuration", 1, "Ceramic Components", 1, "Heavy Barrel", 1, "Improved Concealability", 1, "Improved FCU", 4, "Increased Power", 2, "Melee Hardening", 1, "Metahuman Design", 1, "Recoil Compensation", 1, "Selectable Clip", 1, "Weight Decrease", 6), []string{"SS", "BF", "SA/BF"}, []string{"break", "clip"}},
	"Taser":              {10, 5, 2500, 3, 4, 200, "S Stun", "SA", "magazine", "taser", []string{"Top"}, optionCaps("Ceramic Components", 3, "Improved Concealability", 2, "Increased Power", 2, "Melee Hardening", 1, "Metahuman Design", 1, "Weight Decrease", 2), nil, nil},
	"Sport Rifle":        {7, 2, 4500, 5, 10, 125, "S", "SA", "magazine", "rifle", []string{"Barrel", "Top", "Under"}, optionCaps("Barrel Extension", 1, "Barrel Reduction", 1, "Bullpup Configuration", 1, "Ceramic Components", 1, "Easy Breakdown", 1, "Heavy Barrel", 1, "Improved Concealability", 1, "Improved FCU", 4, "Increased Power", 2, "Melee Hardening", 1, "Metahuman Design", 1, "Recoil Compensation", 1, "Selectable Clip", 1, "Weight Decrease", 6), []string{"SS", "SA/BF"}, []string{"clip"}},
	"Assault Rifle":      {8, 3, 6000, 30, 12, 225, "M", "SA/BF/FA", "clip", "rifle", []string{"Barrel", "Top", "Under"}, optionCaps("Barrel Extension", 1, "Barrel Reduction", 1, "Bullpup Configuration", 1, "Ceramic Components", 1, "Easy Breakdown", 1, "Heavy Barrel", 1, "High-Velocity Capability", 1, "Improved Concealability", 2, "Improved FCU", 1, "Increased Power", 1, "Melee Hardening", 1, "Metahuman Design", 1, "Recoil Compensation", 2, "Selectable Clip", 1, "Weight Decrease", 8), nil, nil},
	"Sniper Rifle":       {14, -1, 6000, 6, 10, 800, "S", "SA", "magazine", "rifle", []string{"Barrel", "Top", "Under"}, optionCaps("Barrel Extension", 1, "Barrel Reduction", 1, "Ceramic Components", 3, "Easy Breakdown", 1, "Heavy Barrel", 1, "Improved FCU", 4, "Increased Power", 2, "Metahuman Design", 1, "Recoil Compensation", 1, "Selectable Clip", 1, "Weight Decrease", 6), []string{"SS"}, []string{"clip"}},
	"Light Machine Gun":  {7, -1, 12000, 40, 16, 425, "S", "BF/FA", "clip", "mg", []string{"Barrel", "Top", "Under"}, optionCaps("Heavy Barrel", 1, "High-Velocity Capability", 1, "Increased Power", 1, "Metahuman Design", 1, "Recoil Compensation", 2, "Selectable Clip", 1, "Weight Decrease", 12), []string{"SA", "BF", "FA", "SA/BF", "SA/BF/FA"}, []string{"belt"}},
	"Medium Machine Gun": {9, -1, 15000, 30, 16, 700, "S", "FA", "clip", "mg", []string{"Barrel", "Top", "Under"}, optionCaps("Heavy Barrel", 1, "High-Velocity Capability", 1, "Increased Power", 1, "Metahuman Design", 1, "Recoil Compensation", 2, "Selectable Clip", 1, "Weight Decrease", 16), nil, []string{"belt"}},
	"Heavy Machine Gun":  {10, -1, 18000, 30, 16, 1000, "S", "FA", "clip", "mg", []string{"Barrel", "Top", "Under"}, optionCaps("Heavy Barrel", 1, "High-Velocity Capability", 1, "Increased Power", 1, "Metahuman Design", 1, "Recoil Compensation", 2, "Selectable Clip", 1, "Weight Decrease", 16), nil, []string{"belt"}},
	"Assault Cannon":     {18, -1, 22000, 20, 16, 1400, "D", "SS", "clip", "cannon", []string{"Barrel", "Top", "Under"}, optionCaps("Heavy Barrel", 1, "Increased Power", 2, "Metahuman Design", 1, "Recoil Compensation", 1, "Weight Decrease", 12), nil, []string{"belt"}},
}

type WeaponDesign struct {
	Name, Frame, Mode, AmmoLoad string
	AmmoCapacity                int
	Options                     map[string]int
	Mods                        []string
}

type WeaponDesignQuote struct {
	DesignPoints, Nuyen, Power, Recoil, Ammo, FCUQuarters int
	WeightGrams, Conceal                                  int
	Damage, Mode, Load                                    string
	Stats                                                 map[string]string
}

func WeaponFrameNames() []string {
	names := make([]string, 0, len(bookWeaponFrames))
	for n := range bookWeaponFrames {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

var ammoDesignDP = map[string]int{"break": -5, "clip": 10, "cylinder": 8, "magazine": 5, "belt": 10}
var modeDesignDP = map[string]int{"SS": -5, "SA": 5, "BF": 100, "FA": 120}
var improvedAmmoFrames = map[string]bool{"Hold-Out Pistol": true, "Light Pistol": true, "Heavy Pistol": true, "Shotgun": true, "Sport Rifle": true, "Sniper Rifle": true}

func modeCost(mode string) (dp, fcu, grams int) {
	for _, part := range strings.Split(mode, "/") {
		dp += modeDesignDP[part]
		if part == "BF" || part == "FA" {
			fcu -= 4
			grams += 500
		}
	}
	return
}

func allowedChoice(v string, choices []string) bool {
	for _, choice := range choices {
		if v == choice {
			return true
		}
	}
	return false
}

func (d WeaponDesign) Quote() (WeaponDesignQuote, error) {
	f, ok := bookWeaponFrames[d.Frame]
	if !ok {
		return WeaponDesignQuote{}, fmt.Errorf("choose a printed Cannon Companion firearm frame")
	}
	q := WeaponDesignQuote{DesignPoints: f.DP, Power: f.Power, WeightGrams: f.WeightGrams,
		Conceal: f.Conceal, Ammo: f.Ammo, FCUQuarters: f.FCUQuarters, Damage: f.Damage, Mode: f.Mode, Load: f.Load}
	if d.Mode != "" && d.Mode != f.Mode {
		if !allowedChoice(d.Mode, f.Modes) {
			return q, fmt.Errorf("firing mode %s is not allowed for %s", d.Mode, d.Frame)
		}
		oldDP, oldFCU, oldGrams := modeCost(f.Mode)
		newDP, newFCU, newGrams := modeCost(d.Mode)
		q.DesignPoints += newDP - oldDP
		q.FCUQuarters += newFCU - oldFCU
		q.WeightGrams += newGrams - oldGrams
		q.Mode = d.Mode
	}
	if d.AmmoLoad != "" && d.AmmoLoad != f.Load {
		if !allowedChoice(d.AmmoLoad, f.Loads) {
			return q, fmt.Errorf("ammo loading %s is not allowed for %s", d.AmmoLoad, d.Frame)
		}
		if d.AmmoLoad == "belt" {
			// CC p.74: belt feed is added to the existing loading method.
			q.DesignPoints += ammoDesignDP["belt"]
			q.Load += "/belt"
		} else {
			q.DesignPoints += ammoDesignDP[d.AmmoLoad] - ammoDesignDP[f.Load]
			q.Load = d.AmmoLoad
			q.Ammo = 4
			if d.AmmoLoad == "break" {
				q.Ammo = 1
				q.Conceal++
			} else if d.AmmoLoad == "clip" || d.AmmoLoad == "cylinder" {
				q.Conceal--
			}
		}
	}
	for name, level := range d.Options {
		cap := f.Options[name]
		if name == "Recoil Compensation" && d.Options["High-Velocity Capability"] > 0 {
			cap++ // CC p.77: high-velocity designs gain one level.
		}
		if cap == 0 || level < 1 || level > cap {
			return q, fmt.Errorf("%s level %d is not available for %s", name, level, d.Frame)
		}
		switch name {
		case "Heavy Barrel":
			q.DesignPoints += 25
			q.FCUQuarters--
			q.WeightGrams += 500
			q.Recoil++
		case "Increased Power":
			q.DesignPoints += 80 * level
			q.FCUQuarters -= level
			q.WeightGrams += 250 * level
			q.Power += level
		case "Recoil Compensation":
			q.DesignPoints += 70 * level
			q.FCUQuarters -= 2 * level
			q.WeightGrams += 250 * level
			q.Recoil += level
		case "Improved FCU":
			q.DesignPoints += 10 * level
			q.FCUQuarters += level
		case "Improved Concealability":
			q.DesignPoints += 20 * level
			q.FCUQuarters -= level
			q.Conceal += level
		case "Selectable Clip":
			q.DesignPoints += 35
			q.FCUQuarters -= 2
			q.WeightGrams += 100
			q.Conceal--
		case "Metahuman Design":
			q.DesignPoints += 20
		case "Weight Decrease":
			q.DesignPoints += 5 * level
			q.WeightGrams -= 250 * level
		case "Flechette Only":
			q.DesignPoints += 10
			q.FCUQuarters += 2
		case "Ceramic Components":
			q.DesignPoints += 20 * level
			q.FCUQuarters -= level
			q.WeightGrams -= 100 * level
		case "Bullpup Configuration":
			q.DesignPoints += 25
			q.FCUQuarters -= 2
			q.Conceal += 2
			q.Recoil++
		case "Barrel Extension":
			q.DesignPoints += 15
			q.FCUQuarters -= 2
			q.WeightGrams += 250
			q.Conceal -= 2
		case "Barrel Reduction":
			q.DesignPoints += 8
			q.FCUQuarters -= 2
			q.WeightGrams -= 250
			q.Conceal += 2
		case "Melee Hardening":
			q.DesignPoints += 15
			q.FCUQuarters -= 2
			q.WeightGrams += 250
		case "Easy Breakdown":
			q.DesignPoints += 40
			q.FCUQuarters -= 4
		case "High-Velocity Capability":
			q.DesignPoints += 100
			q.FCUQuarters -= 6
			q.WeightGrams += 1000
		default:
			return q, fmt.Errorf("unsupported option %q", name)
		}
	}
	if d.Options["Bullpup Configuration"] > 0 && d.Options["Improved Concealability"] > 0 || d.Options["Barrel Extension"] > 0 && d.Options["Barrel Reduction"] > 0 {
		return q, fmt.Errorf("incompatible design options")
	}
	if d.Options["High-Velocity Capability"] > 0 && !(strings.Contains(q.Mode, "BF") && strings.Contains(q.Mode, "FA")) {
		return q, fmt.Errorf("high velocity requires burst and full-auto modes")
	}
	if d.Options["Selectable Clip"] > 0 && !strings.HasPrefix(q.Load, "clip") {
		return q, fmt.Errorf("selectable clip requires clip loading")
	}
	if d.AmmoCapacity > 0 {
		if q.Load != "clip" && !improvedAmmoFrames[d.Frame] {
			return q, fmt.Errorf("improved ammo capacity is not available for %s", d.Frame)
		}
		if d.AmmoCapacity < q.Ammo {
			return q, fmt.Errorf("ammo capacity cannot drop below the frame")
		}
		maxRounds := map[string]int{"clip": 50, "magazine": 10, "cylinder": 7}[q.Load]
		if maxRounds == 0 || d.AmmoCapacity > maxRounds {
			return q, fmt.Errorf("ammo capacity exceeds the printed loading limit")
		}
		count := d.AmmoCapacity - q.Ammo
		q.DesignPoints += 2 * count
		if d.Options["Selectable Clip"] > 0 {
			q.DesignPoints += 2 * count // both clips need the added rounds
		}
		if q.Load == "magazine" || q.Load == "cylinder" {
			q.FCUQuarters -= count / 2
			q.Conceal -= count / 4
		}
		q.Ammo = d.AmmoCapacity
	}
	usedMounts := map[string]bool{}
	installed := map[string]bool{}
	for _, name := range d.Mods {
		name = strings.TrimSpace(name)
		if installed[name] {
			return q, fmt.Errorf("duplicate modification %s", name)
		}
		installed[name] = true
		mount := ""
		switch name {
		case "Foregrip":
			if f.Class == "pistol" || f.Class == "taser" {
				return q, fmt.Errorf("foregrip needs an underbarrel mount")
			}
			q.DesignPoints += 50
			q.WeightGrams += 500
			q.Recoil++
			mount = "Under"
		case "Shock Pads":
			if f.Class != "rifle" && f.Class != "shotgun" && f.Class != "mg" && f.Class != "cannon" {
				return q, fmt.Errorf("shock pads require rifle-sized or larger weapons")
			}
			q.DesignPoints += 40
			q.WeightGrams += 2500
			q.Recoil++
		case "Gas Vent II":
			q.DesignPoints += 90
			q.WeightGrams += 500
			q.FCUQuarters -= 2
			q.Recoil += 2
			mount = "Barrel"
		case "Gas Vent III":
			q.DesignPoints += 140
			q.WeightGrams += 750
			q.FCUQuarters -= 3
			q.Recoil += 3
			mount = "Barrel"
		case "Gas Vent IV":
			q.DesignPoints += 200
			q.WeightGrams += 750
			q.FCUQuarters -= 4
			q.Recoil += 4
			mount = "Barrel"
		case "Smartgun System (Internal)":
			q.DesignPoints += f.DP
			q.WeightGrams += 500
			q.FCUQuarters -= 2
		case "Smartgun System (External)":
			q.DesignPoints += 120
			q.WeightGrams += 1000
			mount = "Top"
		case "Silencer":
			if strings.Contains(q.Mode, "BF") || strings.Contains(q.Mode, "FA") || q.Load == "cylinder" {
				return q, fmt.Errorf("silencer requires SS/SA and non-cylinder loading")
			}
			q.DesignPoints += 100
			q.WeightGrams += 200
			mount = "Barrel"
		case "Sound Suppressor":
			if !(strings.Contains(q.Mode, "BF") || strings.Contains(q.Mode, "FA")) {
				return q, fmt.Errorf("sound suppressor requires BF or FA")
			}
			q.DesignPoints += 150
			q.WeightGrams += 500
			mount = "Barrel"
		case "Laser Sight":
			q.DesignPoints += 100
			q.WeightGrams += 250
			mount = "Top"
		case "Bipod":
			if f.Class == "smg" {
				return q, fmt.Errorf("bipods are unavailable to submachine guns")
			}
			q.DesignPoints += 80
			q.WeightGrams += 2000
			q.Recoil += 2
			mount = "Under"
		case "Personalized Grip":
			q.DesignPoints += 25 // RC applies only to the owner
		default:
			return q, fmt.Errorf("modification %q is not in this book-checked worksheet", name)
		}
		if mount != "" {
			if !allowedChoice(mount, f.Mounts) || usedMounts[mount] || (mount == "Barrel" && d.Options["High-Velocity Capability"] > 0) {
				return q, fmt.Errorf("no free %s mount for %s", mount, name)
			}
			usedMounts[mount] = true
		}
	}
	if installed["Laser Sight"] && (installed["Smartgun System (Internal)"] || installed["Smartgun System (External)"]) || installed["Smartgun System (Internal)"] && installed["Smartgun System (External)"] {
		return q, fmt.Errorf("laser sights and smartgun systems cannot be combined")
	}
	if q.FCUQuarters < 0 || q.WeightGrams <= 0 {
		return q, fmt.Errorf("design exceeds its internal space or has invalid weight")
	}
	q.Nuyen = q.DesignPoints * 5
	conceal := "—"
	if q.Conceal >= 0 {
		conceal = fmt.Sprint(q.Conceal)
	}
	ammoText := fmt.Sprintf("%d (%s)", q.Ammo, q.Load)
	if d.Options["Selectable Clip"] > 0 {
		ammoText = fmt.Sprintf("%d(c)/%d(c)", q.Ammo, q.Ammo)
	}
	q.Stats = map[string]string{
		"Power": fmt.Sprint(q.Power), "Damage": q.Damage, "Mode": q.Mode,
		"Concealability": conceal, "Weight": fmt.Sprintf("%.2f kg", float64(q.WeightGrams)/1000),
		"Ammo": ammoText, "Recoil Compensation": fmt.Sprint(q.Recoil),
		"FCU Remaining": fmt.Sprintf("%.2f", float64(q.FCUQuarters)/4),
		"Design Points": fmt.Sprint(q.DesignPoints), "Book.Page": "cc.74-83",
	}
	return q, nil
}

func (d WeaponDesign) Possession(authorized bool) (Possession, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return Possession{}, fmt.Errorf("enter a firearm design name")
	}
	q, err := d.Quote()
	if err != nil {
		return Possession{}, err
	}
	stats, _ := json.Marshal(q.Stats)
	p := Possession{Name: d.Name, UnitCost: &q.Nuyen, Kind: "gear", Quantity: 1,
		Source: "Cannon Companion pp.74–83", WeaponDesign: &d,
		Notes: fmt.Sprintf("%s: %s%s, %s, %s, Ammo %s, RC %s, Weight %s; %d DP", d.Frame, q.Stats["Power"], q.Damage, q.Mode, q.Stats["Concealability"], q.Stats["Ammo"], q.Stats["Recoil Compensation"], q.Stats["Weight"], q.DesignPoints),
	}
	if err := p.AuthorizeCustomShopImport("weapon", authorized); err != nil {
		return Possession{}, err
	}
	p.Raw = string(stats)
	return p, nil
}
