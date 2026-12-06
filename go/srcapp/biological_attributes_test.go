package srcapp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestPermanentBiologicalAttributes(t *testing.T) {
	c := limbFixture()
	c.Bioware = []Possession{{CatalogID: 4707}, {CatalogID: 4727}}
	if c.PhysicalAugmentation().Body != 7 || c.AugmentedQuickness() != 7 || c.PhysicalAugmentation().MeleeStrength != 7 || c.Reaction() != 8 || c.CombatPool() != 10 {
		t.Fatal(c.PhysicalAugmentation(), c.Reaction(), c.CombatPool())
	}
	if c.BiologicalNaturalAttribute("Intelligence") != 8 || c.EffectiveAttribute("Intelligence") != 6 {
		t.Fatal("base rating altered")
	}
	c.Career = true
	c.Karma = 50
	if e := c.AdvanceAttribute("Intelligence"); e != nil {
		t.Fatal(e)
	}
	if c.Karma != 23 || c.BiologicalNaturalAttribute("Intelligence") != 9 {
		t.Fatal(c.Karma, c.Advancements)
	}
	if e := c.AdvanceAttribute("Intelligence"); e == nil {
		t.Fatal("biological natural maximum ignored")
	}
}
func TestAdrenalActivation(t *testing.T) {
	c := limbFixture()
	c.Career = true
	c.Bioware = []Possession{{CatalogID: 4672, AdrenalActive: true}}
	if c.Reaction() != 10 || c.AugmentedQuickness() != 8 || c.PhysicalAugmentation().MeleeStrength != 10 || c.CombatPool() != 11 {
		t.Fatal(c.Reaction(), c.AugmentedQuickness(), c.PhysicalAugmentation(), c.CombatPool())
	}
	if c.BiologicalNaturalAttribute("Quickness") != 6 {
		t.Fatal("temporary effect altered natural rating")
	}
	b, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	var restored Character
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	if restored.Reaction() != 10 {
		t.Fatal("activation not saved")
	}
	var out bytes.Buffer
	if e = restored.ExportHTML(&out); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "Biological augmentation") {
		t.Fatal("missing report")
	}
	restored.Bioware[0].AdrenalActive = false
	if restored.Reaction() != 6 || restored.CombatPool() != 9 {
		t.Fatal("deactivation")
	}
	c.Career = false
	if c.BiologicalAugmentation().Adrenal != 0 || len(c.BiologicalAugmentation().Issues) == 0 {
		t.Fatal("creation activation")
	}
	c.Career = true
	c.Cyberware = []Possession{{CatalogID: 3986}}
	if c.BiologicalAugmentation().Adrenal != 0 || len(c.ReflexAugmentation().Issues) == 0 {
		t.Fatal("move-by-wire conflict")
	}
}

func TestBiowareBurden(t *testing.T) {
	c := limbFixture()
	ess := 1.
	c.LegacyEssence = &ess
	index := 5.4
	c.Bioware = []Possession{{BioIndex: &index}}
	r := c.BiowareBurden()
	if r.Overflow != 4 || r.HealingTargetModifier != 3 || r.ExcessResistanceDice != 1 || r.ExcessHealingDice != 1 || !r.Overstressed {
		t.Fatalf("%+v", r)
	}
	thyroid, sym, digest := 1.4, 1., 1.
	c.Bioware = []Possession{{CatalogID: 4707, BioIndex: &thyroid}, {CatalogID: 4710, BioIndex: &sym}, {CatalogID: 4677, BioIndex: &digest}}
	r = c.BiowareBurden()
	if r.LifestylePercent != 80 || r.HealingTargetModifier != 2 || r.Overflow != 7 || r.Overstressed {
		t.Fatalf("%+v", r)
	}
}
