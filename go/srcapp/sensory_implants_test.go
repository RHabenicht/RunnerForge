package srcapp

import (
	"bytes"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func sensoryNear(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-8 {
		t.Fatalf("got %.5f want %.5f", got, want)
	}
}
func sensoryPrice(v int) *int { return &v }
func TestSensoryAllowancesAndPrices(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{
		{CatalogID: 4181, Name: "Eyes", Grade: "Alpha", InstallID: "eyes", EssenceCost: .2, UnitCost: sensoryPrice(5000)},
		{CatalogID: 4214, Name: "Low-light", Grade: "Alpha", InstalledIn: "Eyes", EssenceCost: .2, UnitCost: sensoryPrice(3000), EssenceFree: true},
		{CatalogID: 4227, Name: "Thermographic", Grade: "Alpha", InstalledIn: "eyes", EssenceCost: .2, UnitCost: sensoryPrice(3000), EssenceFree: true},
		{CatalogID: 4191, Name: "Flare", Grade: "Alpha", InstalledIn: "eyes", EssenceCost: .1, UnitCost: sensoryPrice(2000), EssenceFree: true},
		{CatalogID: 4187, Name: "Camera", Grade: "Alpha", InstalledIn: "eyes", EssenceCost: .4, UnitCost: sensoryPrice(5000)},
		{CatalogID: 4168, Name: "Ears", Grade: "Alpha", InstallID: "ears", EssenceCost: .3, UnitCost: sensoryPrice(4000)},
		{CatalogID: 4169, Name: "Dampener", Grade: "Alpha", InstalledIn: "ears", EssenceCost: .1, UnitCost: sensoryPrice(3500), EssenceFree: true},
		{CatalogID: 4170, Name: "Hearing", Grade: "Alpha", InstalledIn: "ears", EssenceCost: .2, UnitCost: sensoryPrice(3500), EssenceFree: true},
		{CatalogID: 4173, Name: "Recorder", Grade: "Alpha", InstalledIn: "ears", EssenceCost: .3, UnitCost: sensoryPrice(7000), EssenceFree: true},
	}
	rows, issues := c.SensoryCapacityReport()
	if len(rows) != 2 || len(issues) != 0 {
		t.Fatalf("%+v %+v", rows, issues)
	}
	sensoryNear(t, rows[0].Exempt, .4)
	sensoryNear(t, rows[0].Total, .72)
	sensoryNear(t, rows[1].Exempt, .48)
	sensoryNear(t, c.Essence(), 5.28)
	if c.ResourceAllocation().Spent != 72000 {
		t.Fatalf("price %d", c.ResourceAllocation().Spent)
	}
	_, issues = c.ImplantCapacityReport()
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	path := filepath.Join(t.TempDir(), "eyes.json")
	if e := SaveJSON(path, c); e != nil {
		t.Fatal(e)
	}
	loaded, e := LoadJSON(path)
	if e != nil {
		t.Fatal(e)
	}
	sensoryNear(t, loaded.Essence(), 5.28)
	var b bytes.Buffer
	if e = loaded.ExportHTML(&b); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(b.String(), "Sensory implant allowances") {
		t.Fatal("no allowance on sheet")
	}
	c.Cyberware[4].EssenceFree = true
	_, issues = c.SensoryCapacityReport()
	if !strings.Contains(strings.Join(issues, " "), "exceeds free Essence allowance") {
		t.Fatal(issues)
	}
	sensoryNear(t, c.Essence(), 4.88) // every eye accessory charged, ears remain free
}
func TestSingleEyeAndGrade(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4181, Name: "Single", InstallID: "eye", Grade: "Alpha", SingleEye: true, EssenceCost: .2, UnitCost: sensoryPrice(5000)}, {CatalogID: 4214, Name: "Low light", InstalledIn: "eye", Grade: "Alpha", EssenceCost: .2, UnitCost: sensoryPrice(3000), EssenceFree: true}, {CatalogID: 4187, Name: "Camera", InstalledIn: "eye", Grade: "Alpha", EssenceCost: .4, UnitCost: sensoryPrice(5000)}}
	sensoryNear(t, c.Essence(), 5.60)
	if got := c.ResourceAllocation().Spent; got != 20500 {
		t.Fatal(got)
	}
	r, _ := c.SensoryCapacityReport()
	sensoryNear(t, r[0].Allowance, .25)
	sensoryNear(t, r[0].Exempt, .12)
	c.Cyberware[1].Grade = "Basic"
	sensoryNear(t, c.Essence(), 5.40)
	if _, i := c.SensoryCapacityReport(); len(i) == 0 {
		t.Fatal("grade mismatch not flagged")
	}
	c.Cyberware[1].Grade = "Alpha"
	c.Cyberware[1].EssenceFree = false
	sensoryNear(t, c.Essence(), 5.48)
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4189, Name: "Dart", Grade: "Alpha", InstalledIn: "eye", EssenceCost: .25}, Possession{CatalogID: 4217, Name: "Opticam", Grade: "Alpha", InstalledIn: "eye", EssenceCost: .5})
	_, i := c.SensoryCapacityReport()
	if !strings.Contains(strings.Join(i, " "), "Too many laser") {
		t.Fatal(i)
	}
}
func TestEyeLimitAndLegacyChanges(t *testing.T) {
	c := NewCharacter()
	v := 4.0
	c.LegacyEssence = &v
	c.Cyberware = []Possession{{CatalogID: 4181, Name: "Eyes", InstallID: "A", EssenceCost: .2}, {CatalogID: 4214, Name: "Low light", EssenceCost: .2}}
	p := c.Cyberware[1]
	p.InstalledIn = "A"
	p.EssenceFree = true
	if e := c.ReplacePossession("Cyberware", 1, &p); e != nil {
		t.Fatal(e)
	}
	sensoryNear(t, c.Essence(), 4.2)
	if e := c.ReplacePossession("Cyberware", 0, nil); e != nil {
		t.Fatal(e)
	}
	sensoryNear(t, c.Essence(), 4.2) // removed .2 host but accessory now costs .2
	c = NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4181, InstallID: "A", EssenceCost: .2}, {CatalogID: 4217, InstalledIn: "A", EssenceCost: .5, Quantity: 2}, {CatalogID: 4214, InstalledIn: "A", EssenceCost: .2}, {CatalogID: 4191, InstalledIn: "A", EssenceCost: .1, EssenceFree: true}}
	_, i := c.SensoryCapacityReport()
	if !strings.Contains(strings.Join(i, " "), "exceeds modification limit") {
		t.Fatal(i)
	}
	sensoryNear(t, c.Essence(), 4.5)
}
func TestInstalledLimbEssence(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4335, Name: "Arm", InstallID: "A", Grade: "Alpha", EssenceCost: 1}, {CatalogID: 4527, Name: "Spur", InstalledIn: "A", EssenceCost: .3}, {CatalogID: 4263, Name: "Datajack", InstalledIn: "A", Grade: "Basic", EssenceCost: .2}}
	sensoryNear(t, c.Essence(), 5.0)
	c.Cyberware[1].InstalledIn = "missing"
	sensoryNear(t, c.Essence(), 4.7)
	c.Cyberware[1].InstalledIn = "A"
	c.Cyberware[1].Quantity = 30
	sensoryNear(t, c.Essence(), 0) // overfull limb receives no installed discount
}
func TestFullLimbEnhancementPriceAndEssence(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4335, Name: "Arm", InstallID: "arm", EssenceCost: 1, UnitCost: sensoryPrice(75000)}, {CatalogID: 4355, Name: "Quickness 4", InstalledIn: "arm", EssenceCost: .3, UnitCost: sensoryPrice(135000)}, {CatalogID: 4367, Name: "Strength 4", InstalledIn: "arm", EssenceCost: .4, UnitCost: sensoryPrice(225000)}, {CatalogID: 4348, Name: "Integrity", InstalledIn: "arm", UnitCost: sensoryPrice(30000), Quantity: 2}}
	sensoryNear(t, c.Essence(), 4.3)
	if got := c.ResourceAllocation().Spent; got != 523500 {
		t.Fatal(got)
	}
	// first is 135000; second 247500; third 66000; limb 75000.
	c.Cyberware[1], c.Cyberware[2] = c.Cyberware[2], c.Cyberware[1]
	if got := c.ResourceAllocation().Spent; got != 514500 {
		t.Fatal(got)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4349, Name: "Extra Quickness", InstalledIn: "arm"})
	_, i := c.ImplantCapacityReport()
	if !strings.Contains(strings.Join(i, " "), "one total enhancement rating") {
		t.Fatal(i)
	}
}
func TestVerifiedDNIPrice(t *testing.T) {
	c, e := LoadCatalogue()
	if e != nil {
		t.Fatal(e)
	}
	for _, item := range c.Entries {
		if item.ID == 4430 {
			if item.Fields["$Cost"] != "4500" {
				t.Fatalf("DNI price: %v", item.Fields["$Cost"])
			}
			return
		}
	}
	t.Fatal("DNI catalog entry missing")
}
