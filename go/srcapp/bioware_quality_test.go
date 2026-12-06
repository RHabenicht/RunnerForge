package srcapp

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestBiowareQualityAndLimits(t *testing.T) {
	c := limbFixture()
	cost := 20000
	index := .4
	p := Possession{CatalogID: 4683, UnitCost: &cost, BioIndex: &index, BioQuality: "cultured"}
	c.Bioware = []Possession{p}
	if c.BiowareUnitCost(p) != 80000 || math.Abs(c.BioIndex()-.3) > 1e-9 {
		t.Fatal(c.BiowareUnitCost(p), c.BioIndex())
	}
	if len(c.BiowareQualityIssues()) != 1 {
		t.Fatal(c.BiowareQualityIssues())
	}
	c.Career = true
	if len(c.BiowareQualityIssues()) != 0 {
		t.Fatal(c.BiowareQualityIssues())
	}
	p.CatalogID = 4726
	if c.BiowareUnitCost(p) != 20000 || p.ChargedBioIndex() != .4 {
		t.Fatal("double cultured conversion")
	}
	p.BioQuality = "used"
	if _, _, ok := p.BiowareQualityFactors(); ok {
		t.Fatal("used cultured accepted")
	}
	p.CatalogID = 4683
	if c.BiowareUnitCost(p) != 12000 {
		t.Fatal("used pricing")
	}
	ess := 1.
	c.LegacyEssence = &ess
	index = 2
	c.Bioware = []Possession{{BioIndex: &index}}
	if c.EssenceIndex() != 4 || len(c.BiowareQualityIssues()) != 0 {
		t.Fatal(c.BiowareQualityIssues())
	}
	index = 4
	if len(c.BiowareQualityIssues()) != 1 {
		t.Fatal("equality")
	}
	index = 10
	if len(c.BiowareQualityIssues()) != 2 {
		t.Fatal("absolute limit")
	}
}
func TestBiowareCompatibilityAndSheet(t *testing.T) {
	c := limbFixture()
	index := .2
	c.Bioware = []Possession{{CatalogID: 4673, BioIndex: &index, BioQuality: "cultured"}, {CatalogID: 4682}, {CatalogID: 4707}}
	c.Cyberware = []Possession{{CatalogID: 4181}}
	if len(c.BiowareCompatibilityIssues()) != 2 {
		t.Fatal(c.BiowareCompatibilityIssues())
	}
	var out bytes.Buffer
	if err := c.ExportHTML(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Bioware quality: cultured") || !strings.Contains(out.String(), "Essence Index") {
		t.Fatal("missing sheet fields")
	}
}
func TestPartialStrengthPricingAndReaction(t *testing.T) {
	c := limbFixture()
	cost := 100000
	p := Possession{CatalogID: 4363, UnitCost: &cost, InstalledIn: "a", Grade: "alpha"}
	c.Cyberware = []Possession{{CatalogID: 4339, InstallID: "a", LimbPosition: "left arm", Grade: "alpha"}, p}
	if c.CyberwareUnitCost(p) != 80000 || c.CyberwareEssence(p) != 0 || c.ImplantCapacities()[0].Unresolved {
		t.Fatal(c.CyberwareUnitCost(p), c.ImplantCapacities())
	}
	c.Cyberware[0].CatalogID = 4337
	if c.CyberwareUnitCost(p) != 140000 {
		t.Fatal(c.CyberwareUnitCost(p))
	}
	c.Cyberware = []Possession{{CatalogID: 3991}}
	if c.Reaction() != 6 || c.AugmentedQuickness() != 8 || c.CombatPool() != 10 {
		t.Fatal(c.Reaction(), c.AugmentedQuickness(), c.CombatPool())
	}
}

func TestCatalogSpellingCompatibility(t *testing.T) {
	for _, value := range []string{"Catalog", "catalog", "Catalogue", "catalogue"} {
		p := Possession{BioQuality: value}
		price, index, valid := p.BiowareQualityFactors()
		if !valid || price != 1 || index != 1 || p.BioQualityDisplay() != "Catalog" {
			t.Fatalf("quality %q changed: %v %v %v %s", value, price, index, valid, p.BioQualityDisplay())
		}
	}
}
