package srcapp

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestArmorCoverage(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4333, InstallID: "t"}, {CatalogID: 4334, InstallID: "h"}, {CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}, {CatalogID: 4335, InstallID: "b", LimbPosition: "right arm"}, {CatalogID: 4336, InstallID: "l", LimbPosition: "left leg"}, {CatalogID: 4336, InstallID: "r", LimbPosition: "right leg"}, {CatalogID: 4399, InstalledIn: "t", ArmorFacing: "front"}, {CatalogID: 4397, InstalledIn: "t", ArmorFacing: "back"}, {CatalogID: 4396, InstalledIn: "h"}, {CatalogID: 4397, InstalledIn: "a"}, {CatalogID: 4397, InstalledIn: "b"}, {CatalogID: 4397, InstalledIn: "l"}, {CatalogID: 4397, InstalledIn: "r"}}
	r := c.LimbArmor()
	if r.Ballistic != 2 || r.Impact != 0 || r.Provisional || len(r.Issues) > 0 {
		t.Fatalf("%+v", r)
	}
	c.Cyberware[6].ArmorFacing = ""
	if !c.LimbArmor().Provisional {
		t.Fatal("missing facing")
	}
}
func TestArmorConcealabilityAndLimits(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4326, Grade: "alpha", InstallID: "l", LimbPosition: "left leg"}, {CatalogID: 4391, Grade: "alpha", InstalledIn: "l", Quantity: 2}, {CatalogID: 4397, Grade: "alpha", InstalledIn: "l"}}
	r := c.LimbArmor()
	v := r.Rows[0]
	if v.Ballistic != 6 || v.Impact != 4 || v.Ablative != 2 || v.Concealability != 7 || v.Provisional {
		t.Fatalf("%+v", v)
	}
	var b bytes.Buffer
	if err := c.ExportHTML(&b); err != nil || !strings.Contains(b.String(), "Cyberlimb plating and concealability") {
		t.Fatal(err)
	}
	c.Cyberware[1].Quantity = 5
	if !c.LimbArmor().Provisional {
		t.Fatal("overlimit armor")
	}
}
func TestNaturalTissueDiscount(t *testing.T) {
	c := limbFixture()
	price := 10000
	c.Cyberware = []Possession{{CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}, {CatalogID: 4338, InstallID: "l", LimbPosition: "right leg"}, {CatalogID: 3991, UnitCost: &price, EssenceCost: 2, Grade: "alpha"}}
	p := c.Cyberware[2]
	if math.Abs(c.NaturalTissueFactor()-.85) > 1e-9 || c.CyberwareUnitCost(p) != 17000 || math.Abs(c.CyberwareEssence(p)-1.36) > 1e-9 {
		t.Fatal(c.NaturalTissueFactor(), c.CyberwareUnitCost(p), c.CyberwareEssence(p))
	}
	c.Bioware = []Possession{{CatalogID: 4683, UnitCost: &price}}
	if c.BiowareUnitCost(c.Bioware[0]) != 8500 {
		t.Fatal("bioware discount")
	}
	c.Cyberware[1].LimbPosition = ""
	if c.NaturalTissueFactor() != .9 {
		t.Fatal("unidentified limb discount")
	}
}
