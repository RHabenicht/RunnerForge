package srcapp

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func limbFixture() *Character {
	c := NewCharacter()
	for _, k := range attributeKeys {
		c.Attributes[k] = 6
	}
	return c
}
func TestCyberlimbSampleQuickness(t *testing.T) {
	c := limbFixture()
	c.Attributes["Intelligence"] = 5
	c.Attributes["Willpower"] = 5
	c.Cyberware = []Possession{{CatalogID: 4335, InstallID: "a", Name: "Arm A", LimbPosition: "left arm"}, {CatalogID: 4335, InstallID: "b", Name: "Arm B", LimbPosition: "right arm"}}
	r := c.PhysicalAugmentation()
	if r.Quickness != 5 || r.MeleeStrength != 5 || r.Body != 7 || r.UnarmedPower != 2 || r.CoordinationTN != 0 || len(r.Issues) != 0 {
		t.Fatalf("%+v", r)
	}
	if c.Reaction() != 5 || c.CombatPool() != 7 || c.EffectiveAttribute("Quickness") != 6 {
		t.Fatal("derived or natural attributes wrong")
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4351, InstalledIn: "a"})
	r = c.PhysicalAugmentation()
	if r.CoordinationTN != 2 || r.Limbs[0].Quickness != 6 {
		t.Fatalf("%+v", r)
	}
}
func TestCyberlimbMeleeExample(t *testing.T) {
	c := limbFixture()
	c.Attributes["Strength"] = 5
	c.Cyberware = []Possession{{CatalogID: 3991}, {CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}, {CatalogID: 4336, InstallID: "l", LimbPosition: "right leg"}, {CatalogID: 4367, InstalledIn: "a"}, {CatalogID: 4369, InstalledIn: "l"}}
	r := c.PhysicalAugmentation()
	if r.MeleeStrength != 7 || r.Limbs[0].Strength != 8 || r.Limbs[3].Strength != 9 || r.Limbs[1].Strength != 7 || r.UnarmedPower != 2 || len(r.Issues) != 0 {
		t.Fatalf("%+v", r)
	}
	if c.EffectiveAttribute("Strength") != 5 {
		t.Fatal("natural value overwritten")
	}
	c.Bioware = append(c.Bioware, Possession{CatalogID: 4683})
	if !strings.Contains(strings.Join(c.PhysicalAugmentation().Issues, "\n"), "incompatible") {
		t.Fatal("stacking not detected")
	}
}
func TestCyberlimbPositionValidationAndRoundTrip(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4336, Name: "Left leg", InstallID: "l", LimbPosition: "left leg"}, {CatalogID: 4326, Name: "Right leg", InstallID: "r", LimbPosition: "right leg"}}
	if c.PhysicalAugmentation().Body != 8 {
		t.Fatal("leg pair")
	}
	path := filepath.Join(t.TempDir(), "test.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	d, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if d.Cyberware[1].LimbPosition != "right leg" || d.PhysicalAugmentation().Body != 8 {
		t.Fatal("round trip")
	}
	var out bytes.Buffer
	if err := d.ExportHTML(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Physical augmentation") || !strings.Contains(out.String(), "right leg") {
		t.Fatal("export missing")
	}
	d.Cyberware[1].LimbPosition = "left leg"
	if len(d.PhysicalAugmentation().Issues) == 0 || d.PhysicalAugmentation().Body != 6 {
		t.Fatal("overlap not detected")
	}
	d.Cyberware[1].LimbPosition = "right arm"
	if len(d.PhysicalAugmentation().Issues) == 0 {
		t.Fatal("wrong anatomy")
	}
}
func TestCyberlimbMetavariantAndLimits(t *testing.T) {
	c := limbFixture()
	c.Race = "Minotaur"
	c.Cyberware = []Possession{{CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}}
	if c.PhysicalAugmentation().Limbs[0].Strength != 8 {
		t.Fatal("parent metatype")
	}
	c.Race = "Human"
	c.Attributes["Body"] = 2
	c.Attributes["Quickness"] = 2
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4361, InstalledIn: "a"}, Possession{CatalogID: 4349, InstalledIn: "a"})
	r := c.PhysicalAugmentation()
	if len(r.Issues) != 2 || r.Limbs[0].Strength != 4 || r.Limbs[0].Quickness != 4 {
		t.Fatalf("%+v", r)
	}
}
func TestNaturalMuscleBonusesAndCareer(t *testing.T) {
	c := limbFixture()
	c.Attributes["Strength"] = 3
	c.Attributes["Quickness"] = 3
	c.Bioware = []Possession{{CatalogID: 4684}, {CatalogID: 4688}}
	r := c.PhysicalAugmentation()
	if r.MeleeStrength != 5 || r.Quickness != 5 {
		t.Fatalf("%+v", r)
	}
	c.Career = true
	c.Karma = 20
	if err := c.AdvanceAttribute("Quickness"); err != nil {
		t.Fatal(err)
	}
	if c.Karma != 8 || c.EffectiveAttribute("Quickness") != 4 || c.AugmentedQuickness() != 6 {
		t.Fatal("karma did not use natural biological rating")
	}
}
