package srcapp

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegalityParsing(t *testing.T) {
	for _, tt := range []struct {
		raw                       string
		known, restricted, permit bool
		severity                  int
		category                  string
	}{
		{"Legal", true, false, false, 0, ""}, {" 5p–q ", true, true, true, 5, "Q"}, {"3-N", true, true, false, 3, "N"}, {"12P - D", true, true, true, 12, "D"}, {"", false, false, false, 0, ""}, {"per device", false, false, false, 0, ""}, {"5P-I", false, false, false, 0, ""}, {"0P-Q", false, false, false, 0, ""}, {"4/8 days", false, false, false, 0, ""},
	} {
		v := ParseLegality(tt.raw)
		if v.Known != tt.known || v.Restricted != tt.restricted || v.PermitAvailable != tt.permit || v.Restriction != tt.severity || v.Category != tt.category {
			t.Fatalf("%q: %+v", tt.raw, v)
		}
	}
}
func TestLegalityCatalogAndFees(t *testing.T) {
	c := NewCharacter()
	n := 4500
	unknown := 100
	c.Cyberware = []Possession{{Name: "DNI", CatalogID: 4430, UnitCost: &n, Grade: "Alpha", Quantity: 2}, {Name: "Skates", CatalogID: 4428}, {Name: "Custom device", UnitCost: &unknown}}
	rows := c.EquipmentLegalityReview()
	if len(rows) != 2 {
		t.Fatalf("%+v", rows)
	}
	r := rows[0]
	if r.Code != "5P-Q" || r.Classification != "Class B cyberware" || !r.HasEstimate || r.PossessionFee != 900 || r.TransportFee != 1800 {
		t.Fatalf("%+v", r)
	}
	if rows[1].HasEstimate || rows[1].Permit != "Unknown" {
		t.Fatalf("%+v", rows[1])
	}
	if c.ResourceAllocation().Spent != 18100 {
		t.Fatal("permit estimate charged to resources")
	}
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range cat.Entries {
		if p.ID == 4430 && p.Fields["LegalCode"] != "5P-Q" {
			t.Fatal("catalog displays old code")
		}
	}
	var b bytes.Buffer
	if err = c.ExportHTML(&b); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"Equipment legality review", "Class B cyberware", "¥900 / ¥1800", "Unverified"} {
		if !strings.Contains(b.String(), v) {
			t.Fatal("missing", v)
		}
	}
}
func TestPaidDNIAdaptation(t *testing.T) {
	c := NewCharacter()
	cost := 1000
	p := Possession{Name: "Custom device", UnitCost: &cost, EssenceCost: .2, DNIAdapted: true, Grade: "Alpha"}
	c.Cyberware = []Possession{p}
	if c.CyberwareUnitCost(p) != 3000 || c.CyberwareEssence(p) != .16 {
		t.Fatal("adaptation price or essence")
	}
	if c.ResourceAllocation().Spent != 3000 {
		t.Fatal("resource total")
	}
	path := filepath.Join(t.TempDir(), "dni.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	d, err := LoadJSON(path)
	if err != nil || !d.Cyberware[0].DNIAdapted {
		t.Fatal("save/load", err)
	}
	p.Quantity = 2
	c.Cyberware = []Possession{p}
	if c.CyberwareUnitCost(p) != 2000 || !strings.Contains(strings.Join(c.Validate(), "\n"), "DNI adaptation requires") {
		t.Fatal("invalid adaptation not flagged")
	}
	p.Quantity = 1
	p.CatalogID = 4335
	if p.CanPurchaseDNIAdaptation() {
		t.Fatal("replacement accepted as device")
	}
}
