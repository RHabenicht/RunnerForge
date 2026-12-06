package srcapp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func avatarLoadout() DeckLoadout {
	d, _ := StockDeck("CMT Avatar")
	d.Bod, d.Evasion, d.Masking, d.Sensor = 5, 5, 6, 5
	d.Utilities = []DeckUtility{{"Sleaze", 6, 108, true}, {"Browse", 6, 36, true}, {"Armor", 6, 108, false}}
	d.DataMP = 20
	return d
}
func TestDeckLoadoutStockAndMemory(t *testing.T) {
	d := avatarLoadout()
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if a, s := d.MemoryUsed(); a != 144 || s != 272 {
		t.Fatal(a, s)
	}
	if d.DetectionFactor() != 6 {
		t.Fatal(d.DetectionFactor())
	}
	d.Utilities[0].Active = false
	if d.DetectionFactor() != 3 {
		t.Fatal("stored Sleaze affected DF")
	}
	if _, ok := StockDeck("invented"); ok {
		t.Fatal("invented stock model")
	}
	for _, name := range []string{"Allegiance Sigma", "Sony CTY-360-D", "Novatech Hyperdeck-6", "CMT Avatar", "Renraku Kraftwerk-8", "Transys Highlander", "Novatech Slimcase-10", "Fairlight Excalibur"} {
		x, ok := StockDeck(name)
		if !ok || x.ResponseIncrease > min(3, x.MPCP/4) {
			t.Fatal(name, x)
		}
	}
}
func TestDeckLoadoutInvalid(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*DeckLoadout)
	}{
		{"persona total", func(d *DeckLoadout) { d.Bod = 7 }},
		{"persona single", func(d *DeckLoadout) { d.Bod = 8; d.Evasion = 1 }},
		{"required Bod", func(d *DeckLoadout) { d.Bod = 0 }},
		{"response", func(d *DeckLoadout) { d.ResponseIncrease = 2 }},
		{"utility rating", func(d *DeckLoadout) { d.Utilities[0].Rating = 8 }},
		{"duplicate active", func(d *DeckLoadout) { d.Utilities = append(d.Utilities, d.Utilities[0]) }},
		{"active capacity", func(d *DeckLoadout) { d.ActiveMP = 143 }},
		{"storage capacity", func(d *DeckLoadout) { d.StorageMP = 271 }},
		{"missing I/O", func(d *DeckLoadout) { d.IOSpeed = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := avatarLoadout()
			tc.change(&d)
			if d.Validate() == nil {
				t.Fatal("invalid design accepted")
			}
		})
	}
}
func TestDeckLoadoutConfigurationPersistence(t *testing.T) {
	c := limbFixture()
	d := avatarLoadout()
	c.Decks = []Possession{{Name: d.Name}}
	if err := c.ConfigureDeck(&d); err != nil {
		t.Fatal(err)
	}
	if c.MatrixSetup.MPCP != 7 || c.MatrixSetup.ResponseIncrease != 1 || c.MatrixSetup.Interface != "cold" {
		t.Fatal(c.MatrixSetup)
	}
	d.Utilities[0].Rating = 1
	if c.DeckLoadout.Utilities[0].Rating != 6 {
		t.Fatal("alias")
	}
	m := *c.MatrixSetup
	m.Interface = "hot"
	m.Connection = "pure dni"
	if err := c.ConfigureInitiative(nil, &m); err != nil {
		t.Fatal(err)
	}
	m.MPCP = 8
	if c.ConfigureInitiative(nil, &m) == nil {
		t.Fatal("inconsistent profile")
	}
	if len(c.DeckIssues()) != 0 {
		t.Fatal(c.DeckIssues())
	}
	c.Decks = nil
	if len(c.DeckIssues()) == 0 {
		t.Fatal("missing purchase warning")
	}
	b, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	var restored Character
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = restored.ExportHTML(&out); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "Detection Factor 6") || !strings.Contains(out.String(), "Sleaze") {
		t.Fatal("missing sheet loadout")
	}
	restored.MatrixSetup.MPCP = 8
	if _, ok := restored.MatrixProfile(); ok {
		t.Fatal("inconsistent saved profile")
	}
	if err := restored.ConfigureDeck(nil); err != nil || restored.DeckLoadout != nil {
		t.Fatal("clear")
	}
}
func TestParseDeckUtilities(t *testing.T) {
	u, e := ParseDeckUtilities("Sleaze|6|108|active\r\nBrowse|6|36|stored\r\n")
	if e != nil || len(u) != 2 || !u[0].Active || u[1].Active {
		t.Fatal(u, e)
	}
	if _, e = ParseDeckUtilities("Sleaze|6|108|unknown"); e == nil {
		t.Fatal("invalid mode")
	}
}
