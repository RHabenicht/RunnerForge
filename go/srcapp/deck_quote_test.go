package srcapp

import (
	"encoding/json"
	"strings"
	"testing"
)

func suzyQuoteDeck() DeckLoadout {
	return DeckLoadout{Name: "Custom shop deck", MPCP: 8, Bod: 6, Evasion: 6, Masking: 6, Sensor: 6, Hardening: 4, ResponseIncrease: 2, ActiveMP: 1000, StorageMP: 1500, IOSpeed: 480, Construction: &DeckConstruction{ASIST: "hot", ICCM: true, RASOverride: true, CableCost: 53}}
}
func TestCustomDeckQuote(t *testing.T) {
	d := suzyQuoteDeck()
	q, e := d.ConstructionQuote()
	// Matrix p.66 example uses RI hardware multiplier 2 instead of table's 2×RI.
	// Corrected total is 128 nuyen above the printed example.
	if e != nil || q.HardwareHalf != 6096 || q.SoftwareHalf != 844800 || q.OtherHalf != 69336 || q.WholeNuyen() != 460116 {
		t.Fatal(q, e)
	}
	d.Construction.RealityFilter = true
	q, e = d.ConstructionQuote()
	if e != nil || q.WholeNuyen() != 516948 {
		t.Fatal(q, e)
	}
	d.Construction.Discount = 5
	q, e = d.ConstructionQuote()
	if e != nil || q.WholeNuyen() != 491101 {
		t.Fatal(q, e)
	}
	for m, want := range map[int]int64{1: 10, 2: 25, 3: 60, 4: 65, 5: 70, 6: 90, 7: 100, 8: 110, 9: 120, 10: 140, 12: 140} {
		if deckSoftwareMultiplier(m) != want {
			t.Fatal(m)
		}
	}
}
func TestCustomDeckColdAndValidation(t *testing.T) {
	d := DeckLoadout{Name: "Small", MPCP: 3, Bod: 2, Evasion: 2, Masking: 2, Sensor: 3, ActiveMP: 101, StorageMP: 200, IOSpeed: 100, Construction: &DeckConstruction{ASIST: "cold"}}
	q, e := d.ConstructionQuote()
	if e != nil || q.HardwareHalf != 270 || q.SoftwareHalf != 15120 || q.OtherHalf != 10985 || q.TotalHalf != 26375 {
		t.Fatal(q, e)
	}
	for _, change := range []func(*DeckLoadout){func(d *DeckLoadout) { d.IOSpeed = 301 }, func(d *DeckLoadout) { d.IOSpeed = 105 }, func(d *DeckLoadout) { d.Construction.Discount = 26 }, func(d *DeckLoadout) { d.Construction.CableCost = -1 }, func(d *DeckLoadout) { d.Construction.ASIST = "unknown" }} {
		x := d
		o := *d.Construction
		x.Construction = &o
		change(&x)
		if _, e = x.ConstructionQuote(); e == nil {
			t.Fatal("invalid accepted", x)
		}
	}
	x := suzyQuoteDeck()
	x.Construction.ASIST = "cold"
	if _, e = x.ConstructionQuote(); e == nil {
		t.Fatal("cold RI accepted")
	}
}
func TestCustomDeckQuoteSaveAndInventory(t *testing.T) {
	c := NewCharacter()
	d := suzyQuoteDeck()
	if e := c.ConfigureDeck(&d); e != nil {
		t.Fatal(e)
	}
	d.Construction.CableCost = 0
	if c.DeckLoadout.Construction.CableCost != 53 {
		t.Fatal("alias")
	}
	if !strings.Contains(c.DeckLoadoutSummary(), "460116") || c.ResourceAllocation().Spent != 0 {
		t.Fatal(c.DeckLoadoutSummary())
	}
	cat, e := LoadCatalogue()
	if e != nil {
		t.Fatal(e)
	}
	if e = c.ConfigureDeckWithPurchases(*c.DeckLoadout, cat); e == nil || len(c.Decks) != 0 {
		t.Fatal("quote charged", e)
	}
	b, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	var restored Character
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	if restored.DeckLoadout.Construction.String() != "hot/yes/no/yes/53/0/0" {
		t.Fatal(restored.DeckLoadout)
	}
	o, e := ParseDeckConstruction(restored.DeckLoadout.Construction.String())
	if e != nil || *o != *restored.DeckLoadout.Construction {
		t.Fatal(o, e)
	}
	if _, e = ParseDeckConstruction("hot/maybe/no/yes/53/0/0"); e == nil {
		t.Fatal("bad flag")
	}
	m := *c.MatrixSetup
	m.RealityFilter = true
	if e = c.ConfigureInitiative(nil, &m); e == nil {
		t.Fatal("missing filter accepted")
	}
}

func TestExtendedDeckQuotes(t *testing.T) {
	for _, tc := range []struct {
		kind         string
		rating, cost int
		extra        int64
	}{
		{"cellular", 4, 1000, 1560}, {"radio", 3, 600, 915}, {"laser", 0, 2000, 2560}, {"microwave", 0, 3000, 3560}, {"satellite", 0, 5000, 5560},
	} {
		d := suzyQuoteDeck()
		o := d.Construction
		o.Wireless, o.WirelessRating, o.WirelessDeviceCost = tc.kind, tc.rating, tc.cost
		o.Maser = true
		o.MiscCost = 101
		q, e := d.ConstructionQuote()
		// Accessories cost 111.1 nuyen, rounded to 111.5.
		if e != nil || q.OtherHalf != 69336+2*(tc.extra+3000)+223 || q.TotalHalf != 920232+2*(tc.extra+3000)+223 {
			t.Fatal(tc, q, e)
		}
		p, e := ParseDeckConstruction(o.String())
		if e != nil || *p != *o {
			t.Fatal(p, e)
		}
	}
	d := suzyQuoteDeck()
	d.Construction.Hardwired = "response,active"
	q, e := d.ConstructionQuote()
	// Response: 256 + 56,320; active memory: 7,500. Add 10%.
	if e != nil || q.HardwireHalf != 12816 || q.TotalHalf != 933048 {
		t.Fatal(q, e)
	}
	d.Construction.Discount = 5
	q, e = d.ConstructionQuote()
	if e != nil || q.TotalHalf != 886396 {
		t.Fatal(q, e)
	}
	d.Construction.Hardwired = "all"
	q, e = d.ConstructionQuote()
	if e != nil || q.HardwireHalf != 80457 {
		t.Fatal(q, e)
	}
}
func TestExtendedDeckInvalid(t *testing.T) {
	for _, change := range []func(*DeckConstruction){
		func(o *DeckConstruction) { o.Wireless = "unknown" },
		func(o *DeckConstruction) { o.Wireless = "radio"; o.WirelessDeviceCost = 100 },
		func(o *DeckConstruction) { o.Wireless = "laser"; o.WirelessRating = 2; o.WirelessDeviceCost = 100 },
		func(o *DeckConstruction) { o.WirelessDeviceCost = 1 },
		func(o *DeckConstruction) { o.MiscCost = -1 },
		func(o *DeckConstruction) { o.Hardwired = "mpcp" },
		func(o *DeckConstruction) { o.Hardwired = "active,active" },
		func(o *DeckConstruction) { o.Hardwired = "maser" },
	} {
		d := suzyQuoteDeck()
		change(d.Construction)
		if _, e := d.ConstructionQuote(); e == nil {
			t.Fatal(d.Construction)
		}
	}
	if _, e := ParseDeckConstruction("hot/no/no/no/0/0/0/radio/3/100/maybe/0/none"); e == nil {
		t.Fatal("invalid flag")
	}
}
func TestExtendedDeckSave(t *testing.T) {
	d := suzyQuoteDeck()
	d.Construction.Wireless = "satellite"
	d.Construction.WirelessDeviceCost = 5000
	d.Construction.MiscCost = 500
	d.Construction.Hardwired = "wireless"
	d.Construction.Maser = true
	c := NewCharacter()
	if e := c.ConfigureDeck(&d); e != nil {
		t.Fatal(e)
	}
	b, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	var restored Character
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	if *restored.DeckLoadout.Construction != *d.Construction {
		t.Fatal(restored.DeckLoadout.Construction)
	}
	if restored.ResourceAllocation().Spent != 0 {
		t.Fatal("quote changed inventory")
	}
}
