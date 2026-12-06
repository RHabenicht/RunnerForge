package srcapp

import (
	"strings"
	"testing"
)

func TestStandardUtilitySizingAndPricing(t *testing.T) {
	for _, tc := range []struct {
		name              string
		rating, mp, price int
	}{
		{"Browse", 3, 9, 900}, {"Read/Write", 4, 32, 6400}, {"Sleaze", 6, 108, 21600}, {"Attack D", 6, 180, 36000}, {"Attack Moderate", 7, 147, 73500}, {"Black Hammer", 10, 2000, 2000000}, {"Lock-On", 8, 192, 96000},
	} {
		mp, ok := StandardUtilityMP(tc.name, tc.rating)
		p, pk := StandardUtilityPrice(tc.name, tc.rating)
		if !ok || !pk || mp != tc.mp || p != tc.price {
			t.Fatalf("%+v: %d %d %v %v", tc, mp, p, ok, pk)
		}
	}
	for _, n := range []string{"Attack", "unverified program"} {
		if _, ok := StandardUtilityMP(n, 6); ok {
			t.Fatal(n)
		}
	}
	if _, ok := StandardUtilityMP("Browse", -1); ok {
		t.Fatal("negative rating")
	}
	u, e := ParseDeckUtilities("Sleaze|6|auto|active\r\nAttack D|6||stored\nModified|3|5|stored")
	if e != nil || len(u) != 3 || u[0].MP != 108 || u[1].MP != 180 || u[2].MP != 5 {
		t.Fatal(u, e)
	}
	if _, e = ParseDeckUtilities("Attack|6|auto|active"); e == nil {
		t.Fatal("ambiguous damage level")
	}
	d := avatarLoadout()
	d.Utilities = []DeckUtility{{"LockOn", 2, 12, true}, {"Lock-On", 2, 12, true}}
	if d.Validate() == nil {
		t.Fatal("alias duplicate accepted")
	}
}
func TestDeckPurchaseRecording(t *testing.T) {
	cat, e := LoadCatalogue()
	if e != nil {
		t.Fatal(e)
	}
	c := NewCharacter()
	d := avatarLoadout()
	if e = c.ConfigureDeck(&d); e != nil {
		t.Fatal(e)
	}
	if c.ResourceAllocation().Spent != 0 || !strings.Contains(c.DeckPurchaseSummary(), "¥300400") {
		t.Fatal(c.DeckPurchaseSummary(), c.ResourceAllocation())
	}
	if e = c.ConfigureDeckWithPurchases(d, cat); e != nil {
		t.Fatal(e)
	}
	if len(c.Decks) != 4 || c.ResourceAllocation().Spent != 300400 {
		t.Fatal(c.Decks, c.ResourceAllocation())
	}
	if e = c.ConfigureDeckWithPurchases(d, cat); e != nil || len(c.Decks) != 4 {
		t.Fatal("duplicate", e)
	}
	if !strings.Contains(c.DeckPurchaseSummary(), "0 unrecorded") {
		t.Fatal(c.DeckPurchaseSummary())
	}
	if c.Decks[1].Rating != 6 {
		t.Fatal(c.Decks[1])
	}
	// Removal from loadout never removes an owned possession or refunds it.
	d.Utilities = nil
	if e = c.ConfigureDeckWithPurchases(d, cat); e != nil || c.ResourceAllocation().Spent != 300400 {
		t.Fatal(e)
	}
}
func TestDeckPurchaseFailureAtomic(t *testing.T) {
	cat, e := LoadCatalogue()
	if e != nil {
		t.Fatal(e)
	}
	c := NewCharacter()
	d := avatarLoadout()
	d.Utilities[2].MP = 10
	if e = c.ConfigureDeckWithPurchases(d, cat); e == nil || len(c.Decks) != 0 || c.DeckLoadout != nil || c.MatrixSetup != nil {
		t.Fatal(e, c.Decks)
	}
	d = avatarLoadout()
	d.ActiveMP++
	if e = c.ConfigureDeckWithPurchases(d, cat); e == nil || len(c.Decks) != 0 {
		t.Fatal("modified stock price", e)
	}
	d = avatarLoadout()
	d.Utilities = append(d.Utilities, DeckUtility{"Sleaze", 6, 108, false})
	if e = c.ConfigureDeckWithPurchases(d, cat); e != nil || len(c.Decks) != 4 {
		t.Fatal("duplicate stored copy", e)
	}
}
func TestCoreUtilityCreationLimit(t *testing.T) {
	cat, e := LoadCatalogue()
	if e != nil {
		t.Fatal(e)
	}
	c := NewCharacter()
	d := avatarLoadout()
	d.Utilities = []DeckUtility{{"Browse", 7, 49, true}}
	if e = c.ConfigureDeckWithPurchases(d, cat); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(strings.Join(c.CreationEquipmentIssues(), ";"), "device rating 7 exceeds 6") {
		t.Fatal(c.CreationEquipmentIssues())
	}
	c.Career = true
	if len(c.CreationEquipmentIssues()) != 0 {
		t.Fatal("career restriction")
	}
}

func TestAllCoreUtilityCatalogPrices(t *testing.T) {
	cat, e := LoadCatalogue()
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, i := range cat.Entries {
		r, ok := coreUtilityCatalogueRating(i)
		if !ok {
			continue
		}
		n, _, _ := strings.Cut(i.Name, " Rating [")
		price, _ := StandardUtilityPrice(n, r)
		c := NewCharacter()
		c.AddItem(i)
		if c.Decks[0].UnitCost == nil || *c.Decks[0].UnitCost != price || c.Decks[0].Rating != r {
			t.Fatal(i.Name, c.Decks[0], price)
		}
		count++
	}
	if count != 220 {
		t.Fatalf("expected 220 checked core utility entries, got %d", count)
	}
}
