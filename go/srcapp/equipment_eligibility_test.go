package srcapp

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestAvailabilityParsing(t *testing.T) {
	for _, tt := range []struct {
		raw string
		n   int
		ok  bool
	}{{"8/2 weeks", 8, true}, {" 12/7days ", 12, true}, {"Always", 0, true}, {"0/0", 0, true}, {"9", 9, true}, {"+9", 0, false}, {"+2/+12hrs", 0, false}, {"As wired", 0, false}, {"-", 0, false}, {"NA", 0, false}, {"8-10/2 days", 0, false}, {"", 0, false}} {
		if n, ok := availabilityTarget(tt.raw); n != tt.n || ok != tt.ok {
			t.Fatalf("%q = %d,%t", tt.raw, n, ok)
		}
	}
}
func TestCreationEquipmentRules(t *testing.T) {
	c := NewCharacter()
	c.Gear = []Possession{{CatalogID: 2286, Name: "Micro-transceiver", Rating: 1}, {CatalogID: 1612, Name: "Chemical seal"}}
	c.Cyberware = []Possession{{CatalogID: 4031, Name: "Skillwires"}}
	c.Bioware = []Possession{{CatalogID: 4694, Name: "Orthoskin", BioQuality: "cultured"}}
	got := strings.Join(c.CreationEquipmentIssues(), "\n")
	for _, s := range []string{"Availability 10 exceeds 8: Micro-transceiver", "device rating 10 exceeds 6: Micro-transceiver", "device rating 10 exceeds 6: Chemical seal", "device rating 7 exceeds 6: Skillwires", "Availability 10 exceeds 8: Orthoskin"} {
		if !strings.Contains(got, s) {
			t.Fatalf("missing %q: %s", s, got)
		}
	}
	if strings.Contains(got, "Availability 1 exceeds") {
		t.Fatal("relative availability treated as base")
	}
	if !strings.Contains(strings.Join(c.EquipmentAvailabilityReview(), " "), "Chemical seal") {
		t.Fatal("relative Availability must be flagged for review")
	}
	c.Career = true
	if len(c.CreationEquipmentIssues()) != 0 {
		t.Fatal("creation restrictions applied in career")
	}
}
func TestTorsoEnhancedCharges(t *testing.T) {
	c := limbFixture()
	cost := 225000
	limb := Possession{CatalogID: 4335, InstallID: "a", LimbPosition: "left arm"}
	p := Possession{CatalogID: 4367, Name: "Strength 4", InstalledIn: "a", EssenceCost: .4, UnitCost: &cost}
	c.Cyberware = []Possession{limb, p}
	if got := c.CyberwareEssence(p); math.Abs(got-.4) > 1e-9 {
		t.Fatal(got)
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4333})
	if got := c.CyberwareEssence(p); math.Abs(got-.2) > 1e-9 {
		t.Fatal(got)
	}
	if got := c.CyberwareUnitCost(p); got != cost {
		t.Fatal("torso discount should not alter price", got)
	}
	p.CatalogID = 4376
	p.EssenceCost = .2
	c.Cyberware[1] = p
	if got := c.CyberwareEssence(p); math.Abs(got-.2) > 1e-9 {
		t.Fatal("discount twice", got)
	}
	if r := c.PhysicalAugmentation(); r.Limbs[0].Strength != 8 {
		t.Fatal(r)
	}
	c.Cyberware = c.Cyberware[:2]
	if got := c.CyberwareEssence(p); math.Abs(got-.4) > 1e-9 {
		t.Fatal("discount without torso", got)
	}
	if !c.ImplantCapacities()[0].Unresolved {
		t.Fatal("missing torso allowed")
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4333, Quantity: 2})
	if got := c.CyberwareEssence(p); math.Abs(got-.4) > 1e-9 {
		t.Fatal("discount with duplicate torso", got)
	}
}
func TestAnatomicalRequirements(t *testing.T) {
	for _, tt := range []struct {
		id, host int
		valid    bool
	}{{4417, 4335, true}, {4417, 4336, false}, {4428, 4341, true}, {4428, 4335, false}, {4439, 4334, true}, {4439, 4333, false}, {4416, 4333, false}, {4534, 4337, true}, {4534, 4339, false}} {
		p := Possession{CatalogID: tt.id, InstalledIn: "host"}
		h := Possession{CatalogID: tt.host, InstallID: "host"}
		if (p.anatomicalHostIssue(h) == "") != tt.valid {
			t.Fatal(tt)
		}
	}
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 4336, InstallID: "leg"}, {CatalogID: 4417, InstalledIn: "leg", Name: "Gyromount"}}
	rows, issues := c.ImplantCapacityReport()
	if !rows[0].Unresolved || !strings.Contains(strings.Join(issues, " "), "full cyberarm") {
		t.Fatal(rows, issues)
	}
	if _, ok := c.limbAccessoryCharge(c.Cyberware[1]); ok {
		t.Fatal("invalid placement got discount")
	}
}
func TestEquipmentDependencies(t *testing.T) {
	c := NewCharacter()
	c.Cyberware = []Possession{{CatalogID: 3984}, {CatalogID: 4275}, {CatalogID: 4302, Quantity: 11}, {CatalogID: 4067}, {CatalogID: 4545}, {CatalogID: 3920}, {CatalogID: 4534, Name: "Telescoping"}}
	c.Bioware = []Possession{{CatalogID: 4708, Name: "Symbiotes 1"}, {CatalogID: 4709}, {CatalogID: 4714}, {CatalogID: 4746}, {CatalogID: 4741, Quantity: 2}}
	got := strings.Join(c.EquipmentDependencyIssues(), "\n")
	for _, s := range []string{"internal air tank", "requires a chipjack", "Router ports require", "requires a smartlink", "incompatible with bone lacing", "needs a host assignment", "one bioware implant", "one tailored pheromone"} {
		if !strings.Contains(got, s) {
			t.Fatal(s, got)
		}
	}
	c.Cyberware = append(c.Cyberware, Possession{CatalogID: 4301}, Possession{CatalogID: 3983}, Possession{CatalogID: 4239}, Possession{CatalogID: 4064})
	got = strings.Join(c.EquipmentDependencyIssues(), "\n")
	if strings.Contains(got, "requires a chipjack") || !strings.Contains(got, "exceed ten") {
		t.Fatal(got)
	}
	var buf bytes.Buffer
	if err := c.ExportHTML(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Router ports exceed ten") {
		t.Fatal("dependency missing in exported sheet")
	}
}
