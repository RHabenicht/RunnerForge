package srcapp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBookCheckedWatercraftAndMagicSupplies(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name, kind, page string
		price            int
	}{
		{"Aztechnology Nightrunner (methane)", "vehicles", "r3r.160", 30000},
		{"Aztechnology Nightrunner (electric)", "vehicles", "r3r.160", 45625},
		{"Surfstar Marine Seacop", "vehicles", "r3r.161", 170000},
		{"Colorado Craft Cigarette Hydrofoil", "vehicles", "r3r.161", 35000},
		{"Aztechnology Tiburón Patrol Boat", "vehicles", "r3r.161", 650000},
		{"Aztechnology Tiburón Patrol Boat (combat)", "vehicles", "r3r.161", 2670000},
		{"Biohm & Voss River Commander", "vehicles", "r3r.161", 260000},
		{"GMC Riverine", "vehicles", "r3r.162", 100000},
		{"GMC Riverine (security)", "vehicles", "r3r.162", 150000},
		{"GMC Riverine (police)", "vehicles", "r3r.162", 125000},
		{"Zemlya-Poltava Swordsman", "vehicles", "r3r.162", 29000},
		{"Zemlya-Poltava Swordsman (AME)", "vehicles", "r3r.162", 58375},
		{"Zemlya-Poltava Swordsman (P.O.)", "vehicles", "r3r.162", 37000},
		{"Suzuki Watersport (gasoline)", "vehicles", "r3r.162", 10000},
		{"Suzuki Watersport (electric)", "vehicles", "r3r.162", 11000},
		{"Harland & Wolff Classique", "vehicles", "r3r.163", 207500},
		{"Marine Technologies Dolphin II", "vehicles", "r3r.163", 125000},
		{"Biofiber Nutrient Solution (per m²)", "magic_gear", "mits.170", 5},
		{"FAB Strain-I (50 m³ aerosol)", "magic_gear", "mits.170", 5000},
		{"FAB Strain-I (500 m³ aerosol)", "magic_gear", "mits.170", 45000},
		{"FAB Strain-II (aerosol, Force 6, per m³)", "magic_gear", "mits.170", 30},
		{"FAB Strain-II (encased nutrient colony, Force 6, per m³)", "magic_gear", "mits.170", 60},
		{"Guardian Vines (Force 6, per m²)", "magic_gear", "mits.170", 600},
		{"Ritual Sorcery Materials (Combat, Force 6)", "magic_gear", "mits.170", 6000},
		{"Ritual Sorcery Materials (Healing, Force 6)", "magic_gear", "mits.170", 3000},
		{"Spell Formula (Light Drain, Force 6)", "magic_gear", "mits.170", 300},
		{"Spell Formula (Deadly Drain, Force 6)", "magic_gear", "mits.170", 6000},
	}
	ch := NewCharacter()
	for _, tc := range want {
		matches := cat.Search(tc.name, tc.kind, 100)
		var exact []Item
		for _, it := range matches {
			if it.Name == tc.name {
				exact = append(exact, it)
			}
		}
		if len(exact) != 1 || exact[0].Fields["Book.Page"] != tc.page {
			t.Fatalf("book checked entry %q: %v", tc.name, exact)
		}
		ch.AddItem(exact[0])
		p := ch.Gear
		if tc.kind == "magic_gear" {
			p = ch.MagicGear
		} else {
			p = ch.Vehicles
		}
		if p[len(p)-1].UnitCost == nil || *p[len(p)-1].UnitCost != tc.price {
			t.Fatalf("wrong cost for %s: %+v", tc.name, p[len(p)-1])
		}
	}
	if strings.Contains(ch.Vehicles[3].Raw, "SR2") || !strings.Contains(ch.Vehicles[3].Raw, "75 (105)") {
		t.Fatal("hydrofoil operating mode lost or wrong edition")
	}
	if code := ch.MagicGear[3].EquipmentLegality(); !code.Known || code.Category != "U" {
		t.Fatalf("FAB legality not retained: %+v", code)
	}
	path := filepath.Join(t.TempDir(), "book-checked.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || len(loaded.Vehicles) != 17 || len(loaded.MagicGear) != 10 {
		t.Fatalf("round trip: %v, %+v", err, loaded)
	}
}

func TestMITS170LegacyEnchantingNamesAndPages(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range cat.Entries {
		if item.ID < 7979 || item.ID > 8011 {
			continue
		}
		if item.Fields["Book.Page"] != "mits.170" || strings.HasPrefix(item.Name, "Sprecious") {
			t.Fatalf("printed enchanting table correction missing: %+v", item)
		}
	}
	for _, want := range []string{"Semi-precious Gems Raw", "Semi-precious Gems Refined", "Semi-precious Gems Radical"} {
		found := false
		for _, item := range cat.Search(want, "magic_gear", 20) {
			found = found || item.Name == want
		}
		if !found {
			t.Fatalf("corrected enchanting material not searchable: %s", want)
		}
	}
}
