package srcapp

import (
	"bytes"
	"strings"
	"testing"
)

func TestProtectiveGorgonExample(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 3923}, {CatalogID: 3936}, {CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}, {CatalogID: 4335, InstallID: "b", LimbPosition: "right arm"}}
	p := c.ProtectiveAugmentation()
	if p.Body != 4 || p.ReplacementUnits != 4 {
		t.Fatalf("%+v", p)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4336, InstallID: "c", LimbPosition: "left leg"})
	p = c.ProtectiveAugmentation()
	if p.Body != 2 || c.PhysicalAugmentation().Body != 7 {
		t.Fatalf("%+v", p)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4333, InstallID: "torso"})
	p = c.ProtectiveAugmentation()
	if p.Body != 1 || p.TorsoBody != 1 || c.PhysicalAugmentation().Body != 8 {
		t.Fatalf("%+v", p)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4336, InstallID: "d", LimbPosition: "right leg"})
	if c.ProtectiveAugmentation().Body != 0 {
		t.Fatal("more than four replacements")
	}
	if c.EffectiveAttribute("Body") != 6 {
		t.Fatal("natural Body changed")
	}
}
func TestProtectiveArmorAndConflicts(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 3924}}
	c.Bioware = []Possession{{CatalogID: 4695}}
	p := c.ProtectiveAugmentation()
	if p.Body != 2 || p.Ballistic != 2 || p.Impact != 3 {
		t.Fatalf("%+v", p)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 3936})
	p = c.ProtectiveAugmentation()
	if p.Body != 2 || p.Ballistic != 1 || p.Impact != 1 || len(p.Issues) != 1 {
		t.Fatalf("%+v", p)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 3923})
	if p = c.ProtectiveAugmentation(); p.Body != 0 || len(p.Issues) != 2 {
		t.Fatalf("%+v", p)
	}
}
func TestReflexKnownSystems(t *testing.T) {
	c := limbFixture()
	c.Cyberware = []Possession{{CatalogID: 4077}, {CatalogID: 4005}}
	if c.Reaction() != 12 || c.InitiativeDice() != 3 {
		t.Fatal(c.ReflexAugmentation())
	}
	c.Bioware = []Possession{{CatalogID: 4744}}
	if r := c.ReflexAugmentation(); len(r.Issues) == 0 || r.Reaction != 0 || r.Dice != 0 {
		t.Fatalf("%+v", r)
	}
	c.Bioware = nil
	c.Cyberware = []Possession{{CatalogID: 3926}}
	c.Bioware = []Possession{{CatalogID: 4745}}
	if c.Reaction() != 7 || c.InitiativeDice() != 4 {
		t.Fatal(c.ReflexAugmentation())
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4619})
	if len(c.ReflexAugmentation().Issues) == 0 {
		t.Fatal("boosted VCR conflict")
	}
	c.Bioware = nil
	c.Cyberware = []Possession{{CatalogID: 3987}}
	if c.Reaction() != 11 || c.InitiativeDice() != 3 || c.CombatPool() != 10 || c.AugmentedQuickness() != 8 {
		t.Fatal(c.ReflexAugmentation())
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4004})
	if r := c.ReflexAugmentation(); r.Quickness != 0 || len(r.Issues) == 0 {
		t.Fatalf("%+v", r)
	}
}
func TestArticulationAndExport(t *testing.T) {
	c := limbFixture()
	c.Bioware = []Possession{{CatalogID: 4678}}
	if c.Reaction() != 7 {
		t.Fatal("articulation")
	}
	c.Cyberware = []Possession{{CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}, {CatalogID: 4335, InstallID: "b", LimbPosition: "right arm"}, {CatalogID: 4353, InstalledIn: "a"}, {CatalogID: 4353, InstalledIn: "b"}}
	if c.ReflexAugmentation().Reaction != 0 {
		t.Fatal("limb reaction bonus supersedes articulation")
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4333, InstallID: "torso"})
	var out bytes.Buffer
	if err := c.ExportHTML(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Protective augmentation") || !strings.Contains(out.String(), "torso &#43;1") {
		t.Fatal("protective report missing")
	}
}
