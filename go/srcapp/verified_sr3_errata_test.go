package srcapp

import (
	"strconv"
	"testing"
)

func TestOfficialThirdEditionErrataCatalog(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	items := map[int]Item{}
	for _, item := range cat.Entries {
		items[item.ID] = item
	}
	if items[127].Fields["Damage"] != "6S" || items[9].Category != "Weapons / Melee weapons / Clubs/Pole Arms/Staffs" {
		t.Fatal("SR3 p.275–276 errata missing")
	}
	if items[88].Fields["Damage"] != "(STR - 1)M Stun + 7S Stun" || items[1974].Fields["Concealability"] != "4" {
		t.Fatal("SR3 p.275 and p.287 errata missing")
	}
	if items[8321].Name != "Winged Aircraft" || (Rated{Name: "Fixed-Wing Aircraft"}).Link() != "Reaction" {
		t.Fatal("corrected skill name or legacy save compatibility missing")
	}
	for rating := 1; rating <= 10; rating++ {
		if items[3695+rating].Fields["$Cost"] != strconv.Itoa(rating*500) {
			t.Fatalf("FAE Bomb %d did not use Man & Machine errata price", rating)
		}
	}
	if items[3563].Fields["Legal"] != "6P-X" || items[4683].Fields["LegalCode"] != "4P-Q" {
		t.Fatal("Man & Machine errata legality missing")
	}
	if items[3164].Fields["$Cost"] != "25" || items[3165].Fields["$Cost"] != "50" ||
		items[3169].Fields["Concealability"] != "6" || items[3308].Fields["Concealability"] != "6" {
		t.Fatal("SR3 p.296 memory-chip or skillsoft-jukebox errata missing")
	}
	for _, tc := range []struct {
		id   int
		name string
		cost string
	}{{100540, "Wire Clippers", "25"}, {100541, "Neuro-stun VIII", "20"}} {
		if items[tc.id].Name != tc.name || items[tc.id].Fields["$Cost"] != tc.cost {
			t.Fatalf("missing errata gear %+v: %+v", tc, items[tc.id])
		}
	}
}
