package srcapp

import (
	"encoding/json"
	"testing"
)

func TestMedicalGearPlayerSelection(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	restricted := map[int]bool{}
	for _, i := range cat.Entries {
		if i.PlayerMedicalGearRestricted() {
			restricted[i.ID] = true
		}
	}
	expected := map[int]bool{}
	for _, start := range []int{3466, 3478, 3488, 3498, 3508, 3518, 3528, 3538, 3548} {
		for id := start; id < start+4; id++ {
			expected[id] = true
		}
	}
	if len(restricted) != 36 {
		t.Fatalf("restricted %d, expected 36", len(restricted))
	}
	for id := range expected {
		if !restricted[id] {
			t.Fatalf("missing restriction %d", id)
		}
	}
	player := cat.SearchPlayer("", "all", len(cat.Entries))
	if len(player) != len(cat.Entries)-37 {
		t.Fatal("player search count", len(player))
	}
	for _, i := range player {
		if restricted[i.ID] {
			t.Fatal("restricted item visible", i.ID)
		}
	}
	if len(cat.Search("", "all", len(cat.Entries))) != len(cat.Entries) {
		t.Fatal("world records removed")
	}
	// A limit of one must be applied after filtering, not before.
	subset := &Catalogue{Entries: []Item{}}
	for _, id := range []int{3466, 3465} {
		for _, i := range cat.Entries {
			if i.ID == id {
				subset.Entries = append(subset.Entries, i)
			}
		}
	}
	found := subset.SearchPlayer("Medkit", "gear", 1)
	if len(found) != 1 || found[0].ID != 3465 {
		t.Fatal("wrong filtered limit", found)
	}
}

func TestMedicalGearPlayerPurchaseAndLegacyPreservation(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int]Item{}
	for _, i := range cat.Entries {
		byID[i.ID] = i
	}
	for _, career := range []bool{false, true} {
		ch := NewCharacter()
		ch.Career = career
		for _, id := range []int{3466, 3478, 3548} {
			if err := ch.AddPlayerItem(byID[id]); err == nil {
				t.Fatalf("allowed %d career %t", id, career)
			}
			if len(ch.Gear) != 0 {
				t.Fatal("rejected item changed gear")
			}
		}
		if err := ch.AddPlayerItem(byID[3465]); err != nil {
			t.Fatal(err)
		}
		if len(ch.Gear) != 1 || ch.Gear[0].CatalogID != 3465 {
			t.Fatal("valid item not added")
		}
		// Existing NPC / legacy data is not silently destroyed.
		ch.AddItem(byID[3466])
		data, err := json.Marshal(ch)
		if err != nil {
			t.Fatal(err)
		}
		var saved Character
		if err = json.Unmarshal(data, &saved); err != nil {
			t.Fatal(err)
		}
		saved.Repair()
		if len(saved.Gear) != 2 || saved.Gear[1].CatalogID != 3466 {
			t.Fatal("legacy record lost")
		}
	}
	// Unrelated high-rating item is not subject to this specific rule.
	if (Item{Kind: "gear", Category: "Electronics", Fields: map[string]interface{}{"Rating": "9", "Book.Page": "mm.138"}}).PlayerMedicalGearRestricted() {
		t.Fatal("unrelated gear restricted")
	}
}
