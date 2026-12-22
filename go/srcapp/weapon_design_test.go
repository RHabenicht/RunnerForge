package srcapp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCannonCompanionFirearmDesignAndAuthorization(t *testing.T) {
	d := WeaponDesign{Name: "Thunderer test", Frame: "Shotgun", Mode: "SA/BF", AmmoLoad: "clip",
		Options: map[string]int{"Heavy Barrel": 1, "Increased Power": 2, "Selectable Clip": 1, "Metahuman Design": 1},
		Mods:    []string{"Foregrip", "Shock Pads"}, AmmoCapacity: 10}
	q, err := d.Quote()
	if err != nil {
		t.Fatal(err)
	}
	// CC p.78 example; p.74's clip conversion sets capacity to 4, so
	// raising both clips to 10 costs 24 DP rather than the example's 20.
	if q.DesignPoints != 589 || q.Nuyen != 2945 || q.Power != 10 || q.Recoil != 3 || q.Ammo != 10 || q.FCUQuarters != 1 {
		t.Fatalf("CC book calculation: %+v", q)
	}
	if _, err := d.Possession(false); err == nil {
		t.Fatal("unapproved firearm shop import succeeded")
	}
	p, err := d.Possession(true)
	if err != nil || !p.CustomShopAuthorized || p.WeaponDesign == nil || !strings.Contains(p.Raw, "Recoil Compensation") {
		t.Fatalf("approved firearm: %+v %v", p, err)
	}
	ch := NewCharacter()
	ch.Gear = append(ch.Gear, p)
	path := filepath.Join(t.TempDir(), "firearm.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || loaded.Gear[0].WeaponDesign.Frame != "Shotgun" || *loaded.Gear[0].UnitCost != q.Nuyen {
		t.Fatalf("weapon round trip: %+v %v", loaded, err)
	}
	bad := d
	bad.Options = map[string]int{"Fan Laser": 1}
	if _, err := bad.Quote(); err == nil {
		t.Fatal("nonbook option accepted")
	}
	bad = d
	bad.Mods = []string{"Foregrip", "Bipod"}
	if _, err := bad.Quote(); err == nil {
		t.Fatal("two underbarrel mods accepted")
	}
	// CC p.74 adds belt feed without removing the clip, even though the
	// printed design example on p.78 has inconsistent capacity arithmetic.
	belt, err := (WeaponDesign{Frame: "Light Machine Gun", AmmoLoad: "belt"}).Quote()
	if err != nil || belt.DesignPoints != 435 || belt.Load != "clip/belt" || belt.Ammo != 40 {
		t.Fatalf("belt feed must add to existing clip: %+v %v", belt, err)
	}
	if _, err := (WeaponDesign{Frame: "Taser", AmmoCapacity: 4}).Quote(); err == nil {
		t.Fatal("unlisted internal magazine expansion accepted")
	}
	clip, err := (WeaponDesign{Frame: "Assault Rifle", AmmoCapacity: 40}).Quote()
	if err != nil || clip.DesignPoints != 245 {
		t.Fatalf("extended clip modification: %+v %v", clip, err)
	}
}
