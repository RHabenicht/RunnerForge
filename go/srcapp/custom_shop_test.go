package srcapp

import (
	"bytes"
	"strings"
	"testing"
)

func TestCustomShopAuthorizationAndCharacterSave(t *testing.T) {
	for _, kind := range []string{"vehicle", "weapon"} {
		price := 12750
		item := Possession{Name: "  Player-built " + kind + "  ", UnitCost: &price, Notes: "  Manual handling, damage, accessories, and shop modifications  "}
		if err := item.AuthorizeCustomShopImport(kind, false); err == nil || item.CustomShopAuthorized {
			t.Fatalf("%s imported without authorization", kind)
		}
		missingPrice := item
		missingPrice.UnitCost = nil
		if err := missingPrice.AuthorizeCustomShopImport(kind, true); err == nil {
			t.Fatalf("%s imported without manual shop price", kind)
		}
		missingStats := item
		missingStats.Notes = " "
		if err := missingStats.AuthorizeCustomShopImport(kind, true); err == nil {
			t.Fatalf("%s imported without manually entered statistics", kind)
		}
		if err := item.AuthorizeCustomShopImport(kind, true); err != nil {
			t.Fatal(err)
		}
		ch := NewCharacter()
		if kind == "vehicle" {
			if item.Kind != "vehicles" {
				t.Fatal("vehicle assigned to wrong group")
			}
			ch.Vehicles = append(ch.Vehicles, item)
		} else {
			if item.Kind != "gear" {
				t.Fatal("weapon assigned to wrong group")
			}
			ch.Gear = append(ch.Gear, item)
		}
		if item.CatalogID != 0 || !item.CustomShopAuthorized || item.GMApproved || item.GMPriceEntered || item.Source != "Custom shop (player entry)" || item.CustomShopType != kind || item.Name != "Player-built "+kind {
			t.Fatalf("%s import metadata: %+v", kind, item)
		}
		path := t.TempDir() + "/character.json"
		if err := SaveJSON(path, ch); err != nil {
			t.Fatal(err)
		}
		loaded, err := LoadJSON(path)
		if err != nil {
			t.Fatal(err)
		}
		var saved Possession
		if kind == "vehicle" {
			saved = loaded.Vehicles[0]
		} else {
			saved = loaded.Gear[0]
		}
		if saved.CustomShopType != kind || !saved.CustomShopAuthorized || saved.GMApproved || saved.Notes != "Manual handling, damage, accessories, and shop modifications" || loaded.ResourceAllocation().Spent != price {
			t.Fatalf("%s lost after save: %+v", kind, saved)
		}
		var html bytes.Buffer
		if err := loaded.ExportHTML(&html); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(html.String(), "Custom "+kind+" shop import (authorized; player-entered statistics)") {
			t.Fatalf("%s import not identified on character sheet", kind)
		}
	}
}
