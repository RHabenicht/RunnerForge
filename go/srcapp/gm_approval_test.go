package srcapp

import (
	"path/filepath"
	"testing"
)

func TestGMApprovalPurchase(t *testing.T) {
	for _, career := range []bool{false, true} {
		ch := NewCharacter()
		ch.Career = career
		item := Item{ID: 99991, Name: "GM-approved priced test item", Kind: "gear", Fields: map[string]interface{}{"GMApprovalRequired": true, "$Cost": "750"}}
		if err := ch.AddPlayerItem(item); err == nil || len(ch.Gear) != 0 {
			t.Fatal("unchecked purchase succeeded")
		}
		override := 1
		if err := ch.AddPlayerItemWithApproval(item, true, &override); err == nil || len(ch.Gear) != 0 {
			t.Fatal("printed price overridden")
		}
		if err := ch.AddPlayerItemWithApproval(item, true, nil); err != nil {
			t.Fatal(err)
		}
		p := ch.Gear[0]
		if !p.GMApproved || p.GMPriceEntered || *p.UnitCost != 750 {
			t.Fatalf("bad purchase: %+v", p)
		}
		if err := ch.AddPlayerItem(item); err == nil || len(ch.Gear) != 1 {
			t.Fatal("approval leaked to next purchase")
		}
		if ch.ResourceAllocation().Spent != 750 {
			t.Fatal("price not charged")
		}
	}
}
func TestGMEnteredPriceAndRoundTrip(t *testing.T) {
	ch := NewCharacter()
	ch.StressRules = true
	for _, priceField := range []interface{}{nil, "-", "0"} {
		item := Item{ID: 99992, Name: "GM price test", Kind: "magic_gear", Fields: map[string]interface{}{"GMApprovalRequired": true, "GMPriceRequired": true, "$Cost": priceField}}
		before := len(ch.MagicGear)
		if err := ch.AddPlayerItemWithApproval(item, true, nil); err == nil || len(ch.MagicGear) != before {
			t.Fatal("unknown price accepted")
		}
		negative := -1
		if err := ch.AddPlayerItemWithApproval(item, true, &negative); err == nil {
			t.Fatal("negative price accepted")
		}
		price := 350
		if err := ch.AddPlayerItemWithApproval(item, true, &price); err != nil {
			t.Fatal(err)
		}
		price = 999 // caller cannot mutate the saved value
		p := ch.MagicGear[before]
		if !p.GMApproved || !p.GMPriceEntered || *p.UnitCost != 350 {
			t.Fatal("incorrect approval or price")
		}
	}
	path := filepath.Join(t.TempDir(), "character.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.StressRules || len(loaded.MagicGear) != 3 || loaded.ResourceAllocation().Spent != 1050 {
		t.Fatal("save/load lost price or optional rule")
	}
	for _, p := range loaded.MagicGear {
		if !p.GMApproved || !p.GMPriceEntered || *p.UnitCost != 350 {
			t.Fatal("approval not saved")
		}
	}
}
func TestGMApprovalOrdinaryAndUnknownPrice(t *testing.T) {
	ch := NewCharacter()
	ordinary := Item{ID: 99993, Kind: "gear", Name: "Ordinary test item", Fields: map[string]interface{}{"$Cost": "100"}}
	if err := ch.AddPlayerItemWithApproval(ordinary, true, nil); err != nil || ch.Gear[0].GMApproved {
		t.Fatal("ordinary item approval changed")
	}
	missing := Item{ID: 99994, Kind: "gear", Name: "Missing price", Fields: map[string]interface{}{"GMApprovalRequired": true}}
	if !missing.RequiresGMPrice() {
		t.Fatal("missing price not identified")
	}
	zero := 0
	if err := ch.AddPlayerItemWithApproval(missing, true, &zero); err != nil || !ch.Gear[1].GMPriceEntered {
		t.Fatal("explicit GM zero not recorded")
	}
}
