package srcapp

import (
	"path/filepath"
	"testing"
)

func TestVerifiedMagicalCompoundAcquisition(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]int{"Animal Tongue": 0, "Deepweed": 0, "Immortal Flower": 0, "Little Smoke": 0, "Rock Lizard Blood": 0, "Spirit Strength": 0, "Witch's Moss": 0, "Altyerre": 0, "Kuman-Nhepa": 0, "Wudu'aku": 0, "Overdrive": 750, "Trance": 300, "Ecuadorian Gold": 450}
	for _, career := range []bool{false, true} {
		ch := NewCharacter()
		ch.Career = career
		total := 0
		for name, price := range cases {
			t.Run(name+map[bool]string{true: "/career", false: "/creation"}[career], func(t *testing.T) {
				matches := cat.SearchPlayer(name, "gear", 100)
				filtered := []Item{}
				for _, item := range matches {
					if item.Name == name {
						if !item.RequiresGMApproval() {
							t.Fatal("ungated alias")
						}
						if item.Category == "Drugs and Chemicals (per dose) / Magical Compounds" {
							filtered = append(filtered, item)
						}
					}
				}
				matches = filtered
				if len(matches) != 1 || matches[0].Name != name {
					t.Fatalf("expected unique %s: %v", name, matches)
				}
				i := matches[0]
				if !i.RequiresGMApproval() || i.RequiresGMPrice() != (price == 0) {
					t.Fatal("incorrect metadata")
				}
				if err := ch.AddPlayerItem(i); err == nil {
					t.Fatal("unapproved purchase accepted")
				}
				var entered *int
				expected := price
				if price == 0 {
					if err := ch.AddPlayerItemWithApproval(i, true, nil); err == nil {
						t.Fatal("missing GM price accepted")
					}
					expected = 123
					entered = &expected
				}
				if err := ch.AddPlayerItemWithApproval(i, true, entered); err != nil {
					t.Fatal(err)
				}
				p := ch.Gear[len(ch.Gear)-1]
				if !p.GMApproved || p.GMPriceEntered != (price == 0) || p.UnitCost == nil || *p.UnitCost != expected {
					t.Fatalf("incorrect purchase %+v", p)
				}
				total += expected
			})
		}
		path := filepath.Join(t.TempDir(), "compounds.json")
		if err := SaveJSON(path, ch); err != nil {
			t.Fatal(err)
		}
		loaded, err := LoadJSON(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(loaded.Gear) != 13 || loaded.ResourceAllocation().Spent != total {
			t.Fatalf("round trip: %+v", loaded.ResourceAllocation())
		}
	}
}
