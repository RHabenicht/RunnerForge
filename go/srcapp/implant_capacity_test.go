package srcapp

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestImplantCapacityGradeAndRounding(t *testing.T) {
	for _, tt := range []struct {
		id    int
		grade string
		want  float64
	}{{4335, "", 10}, {4335, "Alpha", 9}, {4335, "Used Beta", 8}, {4335, "Delta", 7.5}, {4323, "Alpha", 2.75}, {4325, "Delta", 3.75}, {4333, "Beta", 5.5}, {4345, "Standard", 10}} {
		p := Possession{CatalogID: tt.id, Grade: tt.grade}
		if got, ok := p.ImplantCapacity(); !ok || got != tt.want {
			t.Fatalf("%+v: got %.2f %t", tt, got, ok)
		}
	}
	for _, p := range []Possession{{CatalogID: 4382}, {CatalogID: 4335, Grade: "unknown"}, {CatalogID: 0, Name: "Cyberarm"}} {
		if _, ok := p.ImplantCapacity(); ok {
			t.Fatalf("inferred capacity for %+v", p)
		}
	}
}
func TestImplantCapacityReportAndSave(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{Name: "Left arm", CatalogID: 4325, Grade: "Alpha", InstallID: "L-arm", EssenceCost: 1}, {Name: "Right arm", CatalogID: 4325, Grade: "Alpha", InstallID: "R-arm", EssenceCost: 1}, {Name: "Armor 2", CatalogID: 4397, Grade: "Alpha", InstalledIn: "l-ARM", Quantity: 2}, {Name: "Datajack", CatalogID: 4263, Grade: "Basic", InstalledIn: "L-arm", EssenceCost: .2}, {Name: "Gyromount", CatalogID: 4417, Grade: "Alpha", InstalledIn: "R-arm"}}
	rows, issues := c.ImplantCapacityReport()
	if len(rows) != 2 || len(issues) != 0 || rows[0].Used != 2.5 || rows[1].Used != 4 || rows[0].Capacity != 4.5 {
		t.Fatalf("%+v %+v", rows, issues)
	}
	before := c.Essence()
	path := filepath.Join(t.TempDir(), "test.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Essence() != before || loaded.ImplantCapacities()[0].Used != 2.5 || loaded.Cyberware[2].InstalledIn != "l-ARM" {
		t.Fatal("round-trip failed")
	}
	var out bytes.Buffer
	if err := loaded.ExportHTML(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Cyberlimb capacity") || !strings.Contains(out.String(), "L-arm") {
		t.Fatal("sheet capacity missing")
	}
}
func TestImplantCapacityValidation(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{Name: "Synthetic arm", CatalogID: 4325, Grade: "Alpha", InstallID: "A"}, {Name: "Armor 10", CatalogID: 4405, Grade: "Basic", InstalledIn: "A"}, {Name: "Unverified", InstalledIn: "A"}, {Name: "Missing", CatalogID: 4263, InstalledIn: "Z"}, {Name: "Pair", CatalogID: 4382}, {Name: "Enhancement", CatalogID: 4349}}
	rows, issues := c.ImplantCapacityReport()
	if len(rows) != 1 || !rows[0].Unresolved || rows[0].Used != 5 {
		t.Fatalf("%+v", rows)
	}
	text := strings.Join(issues, "\n")
	for _, s := range []string{"grade must match", "exceeds capacity", "requires review", "Missing or ambiguous", "Separate paired cyberlimbs", "needs a host"} {
		if !strings.Contains(text, s) {
			t.Fatalf("missing %q in %s", s, text)
		}
	}
	c.Cyberware = append(c.Cyberware, Possession{Name: "Other arm", CatalogID: 4325, InstallID: "a"})
	rows, issues = c.ImplantCapacityReport()
	if !rows[0].Unresolved || !strings.Contains(strings.Join(issues, "\n"), "Duplicate implant host ID") {
		t.Fatal("duplicate host not rejected")
	}
}
func TestKnownAndCustomECU(t *testing.T) {
	for _, tt := range []struct {
		id   int
		want float64
	}{{4349, 0}, {4355, 1}, {4371, 3}, {4378, 3}, {4444, 6}, {4424, 2.5}, {4430, .25}, {4395, 5}} {
		if got, ok := (Possession{CatalogID: tt.id}).ECUCost(); !ok || got != tt.want {
			t.Fatalf("%d: %.2f %t", tt.id, got, ok)
		}
	}
	v := 2.75
	if got, ok := (Possession{CustomECU: &v}).ECUCost(); !ok || got != 2.75 {
		t.Fatal("custom cost missing")
	}
	if got, _ := (Possession{CatalogID: 4263, CustomECU: &v}).ECUCost(); got != .5 {
		t.Fatal("published value overwritten")
	}
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4335, InstallID: "Arm"}, {CatalogID: 4356, InstalledIn: "Arm", CustomECU: &v}}
	if !strings.Contains(strings.Join(c.Validate(), "\n"), "Separate paired limb enhancements") {
		t.Fatal("paired enhancement incorrectly accepted")
	}
}
