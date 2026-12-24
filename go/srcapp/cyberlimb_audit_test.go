package srcapp

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func purchaseCyberlimb(t *testing.T, c *Character, id int) {
	t.Helper()
	item, ok := eligibilityItem(id)
	if !ok {
		t.Fatalf("missing catalog %d", id)
	}
	if err := c.AddPlayerItem(item); err != nil {
		t.Fatal(err)
	}
}

func TestNewCyberlimbPurchasesAndMetatypes(t *testing.T) {
	for race, want := range map[string]int{"Human": 4, "Elf": 4, "Dwarf": 6, "Ork": 6, "Troll": 8, "Minotaur": 8} {
		t.Run(race, func(t *testing.T) {
			c := limbFixture()
			c.Race = race
			purchaseCyberlimb(t, c, 4382)
			if len(c.Cyberware) != 2 || c.Cyberware[0].InstallID == c.Cyberware[1].InstallID || len(c.ImplantCapacities()) != 2 {
				t.Fatal(c.Cyberware)
			}
			r := c.PhysicalAugmentation()
			if r.Limbs[0].Strength != want || r.Limbs[1].Strength != want || r.Limbs[0].Quickness != 4 || r.Limbs[1].Quickness != 4 || r.Body != c.EffectiveAttribute("Body")+1 || r.UnarmedPower != 2 || len(r.Issues) != 0 {
				t.Fatal(r)
			}
			if c.ResourceAllocation().Spent != 150000 || math.Abs(c.Essence()-4) > 1e-8 {
				t.Fatal(c.ResourceAllocation(), c.Essence())
			}
			// Each purchased enhancement has an independent single-limb row.
			purchaseCyberlimb(t, c, 4352)
			if len(c.Cyberware) != 4 {
				t.Fatal(c.Cyberware)
			}
			for i := 2; i < 4; i++ {
				p := c.Cyberware[i]
				p.InstalledIn = c.Cyberware[i-2].InstallID
				if err := c.ReplacePossession("Cyberware", i, &p); err != nil {
					t.Fatal(err)
				}
			}
			r = c.PhysicalAugmentation()
			if r.Limbs[0].Quickness != 6 || r.Limbs[1].Quickness != 6 || r.CoordinationTN != 0 || len(r.Issues) != 0 || c.ResourceAllocation().Spent != 270000 {
				t.Fatal(r, c.ResourceAllocation())
			}
			if err := c.AddPlayerItem(mustCyberItem(t, 4335)); err == nil {
				t.Fatal("third arm was permitted")
			}
		})
	}
}
func mustCyberItem(t *testing.T, id int) Item {
	t.Helper()
	i, ok := eligibilityItem(id)
	if !ok {
		t.Fatal(id)
	}
	return i
}

func TestSyntheticLimbPremiumAndIntegrity(t *testing.T) {
	c := limbFixture()
	purchaseCyberlimb(t, c, 4325)
	purchaseCyberlimb(t, c, 4351)
	purchaseCyberlimb(t, c, 4348)
	for i := 1; i <= 2; i++ {
		c.Cyberware[i].InstalledIn = c.Cyberware[0].InstallID
	}
	c.Cyberware[2].Quantity = 3
	// 100,000 + 60,000*1.5 + 3*30,000*1.5*1.1.
	if got := c.ResourceAllocation().Spent; got != 338500 {
		t.Fatal(got)
	}
	rows, issues := c.ImplantCapacityReport()
	if len(issues) != 0 || rows[0].Integrity != 3 || rows[0].Used != 3 || rows[0].Capacity != 5 {
		t.Fatal(rows, issues)
	}
	armor := c.LimbArmor()
	if armor.Rows[0].Concealability != 4 {
		t.Fatal(armor)
	}
	c.Cyberware[2].Quantity = 4
	rows, issues = c.ImplantCapacityReport()
	if !rows[0].Unresolved || rows[0].Integrity != 0 || !strings.Contains(strings.Join(issues, " "), "limited to 3") {
		t.Fatal(rows, issues)
	}
	r := c.PhysicalAugmentation()
	if r.Limbs[0].Quickness != 4 || !r.Limbs[0].Replacement || r.UnarmedPower != 1 || !r.Limbs[0].Provisional {
		t.Fatal(r)
	}
}
func TestPartialAndSpecialLimbRules(t *testing.T) {
	c := limbFixture()
	purchaseCyberlimb(t, c, 4329)
	purchaseCyberlimb(t, c, 4363)
	c.Cyberware[1].InstalledIn = c.Cyberware[0].InstallID
	r := c.PhysicalAugmentation()
	if r.Limbs[0].LocalStrength != 6 || r.MeleeStrength != 6 || r.UnarmedPower != 0 || c.CyberwareUnitCost(c.Cyberware[1]) != 60000 {
		t.Fatal(r, c.CyberwareUnitCost(c.Cyberware[1]))
	}
	purchaseCyberlimb(t, c, 4330)
	c.Cyberware[2].InstalledIn = c.Cyberware[0].InstallID
	if c.CyberwareUnitCost(c.Cyberware[2]) != 2500 || c.ImplantCapacities()[0].Used != 1 {
		t.Fatal(c.ImplantCapacities())
	}
	c = limbFixture()
	purchaseCyberlimb(t, c, 4390)
	if !c.PhysicalAugmentation().KidStealthPair || !strings.Contains(c.PhysicalAugmentationSummary(), "jumping Athletics +1 die") {
		t.Fatal(c.PhysicalAugmentationSummary())
	}
	c.Cyberware = c.Cyberware[:1]
	if !strings.Contains(strings.Join(c.PhysicalAugmentation().Issues, " "), "matching pair") {
		t.Fatal(c.PhysicalAugmentation())
	}
}
func TestLegacyPairMigrationAndRoundTrip(t *testing.T) {
	c := limbFixture()
	pair := Possession{CatalogID: 4387, Name: "Legacy leg pair", UnitCost: sensoryPrice(200000), EssenceCost: 2, Raw: "original"}
	c.Cyberware = []Possession{pair}
	path := filepath.Join(t.TempDir(), "old.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	d, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Cyberware) != 2 || d.Cyberware[0].Raw != "original" || d.PhysicalAugmentation().Body != 8 || d.ResourceAllocation().Spent != 200000 || d.Essence() != 4 {
		t.Fatal(d.Cyberware, d.PhysicalAugmentation())
	}
	if err := SaveJSON(path, d); err != nil {
		t.Fatal(err)
	}
	e, err := LoadJSON(path)
	if err != nil || len(e.Cyberware) != 2 {
		t.Fatal(e, err)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4326, LimbPosition: "left leg", InstallID: "l"})
	c.restoreUnambiguousLimbPairs()
	if c.Cyberware[0].CatalogID != 4387 {
		t.Fatal("ambiguous pair was modified")
	}
}
func TestCyberlimbSourceTableCorrections(t *testing.T) {
	for _, tc := range []struct {
		id          int
		field, want string
	}{
		{4348, "Street Index", "1.50"}, {4391, "LegalCode", "4P-Q"}, {4396, "LegalCode", "Legal"}, {4406, "LegalCode", "Legal"},
		{4416, "LegalCode", "5P-N"}, {4449, "$Cost", "25000"}, {4525, "Availability", "6/4 days"},
		{4376, "Availability", "6/4 days"}, {4534, "LegalCode", "Legal"}, {100542, "$Cost", "800"},
	} {
		i := mustCyberItem(t, tc.id)
		if i.Fields[tc.field] != tc.want {
			t.Fatal(tc, i.Fields)
		}
	}
	for _, tc := range []struct {
		id   int
		want float64
	}{{4447, 3}, {4448, 5}, {4449, 5}, {4450, 7}, {4451, 7}, {4452, 7}, {100542, .5}} {
		if got, ok := (Possession{CatalogID: tc.id}).PublishedECU(); !ok || got != tc.want {
			t.Fatal(tc, got, ok)
		}
	}
}

func TestCyberlimbLimitsUseStructuralBodyAndNaturalQuickness(t *testing.T) {
	c := limbFixture()
	c.Attributes["Body"], c.Attributes["Quickness"] = 3, 3
	purchaseCyberlimb(t, c, 4335)
	purchaseCyberlimb(t, c, 4333)
	purchaseCyberlimb(t, c, 4365)
	c.Cyberware[2].InstalledIn = c.Cyberware[0].InstallID
	r := c.PhysicalAugmentation()
	if r.Limbs[0].Strength != 7 || r.Body != 4 || len(r.Issues) != 0 {
		t.Fatal(r)
	}
	c.Bioware = append(c.Bioware, Possession{CatalogID: 4688})
	purchaseCyberlimb(t, c, 4355)
	c.Cyberware[3].InstalledIn = c.Cyberware[0].InstallID
	r = c.PhysicalAugmentation()
	if r.Limbs[0].Quickness != 8 || len(r.Issues) != 0 {
		t.Fatal(r)
	}
}
func TestLegacySamuraiLimbEnhancementAndHistory(t *testing.T) {
	c, err := ReadLegacy("testdata/archStreetSamurai.sr3")
	if err != nil {
		t.Fatal(err)
	}
	r := c.PhysicalAugmentation()
	if r.Limbs[0].Strength != 7 || r.Limbs[1].Strength != 7 || r.MeleeStrength != 6 || r.Quickness != 5 || r.UnarmedPower != 2 || r.Body != 5 || c.Reaction() != 10 {
		t.Fatal(r, c.Reaction())
	}
	if c.ResourceAllocation().Spent != 1000000 || math.Abs(c.Essence()-.09) > 1e-9 {
		t.Fatal(c.ResourceAllocation(), c.Essence())
	}
}
