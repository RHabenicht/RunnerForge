package srcapp

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func adeptAttributeCatalog(t *testing.T, c *Character, id int) {
	t.Helper()
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range cat.Entries {
		if item.ID == id {
			c.AddItem(item)
			return
		}
	}
	t.Fatalf("missing catalog power %d", id)
}

func TestImprovedPhysicalAttributesAndAboveLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   int
	}{
		{"Body", 4832}, {"Strength", 4834}, {"Quickness", 4836},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := adeptReflexFixture()
			c.Attributes[tc.name] = 5
			before := c.BiologicalNaturalAttribute(tc.name)
			points := c.AttributeSpent()
			adeptAttributeCatalog(t, c, tc.id)
			adeptAttributeCatalog(t, c, tc.id+1) // one ordinary and one above-limit level
			if got := c.BiologicalNaturalAttribute(tc.name); got != before+2 {
				t.Fatalf("natural attribute = %d, want %d", got, before+2)
			}
			if c.EffectiveAttribute(tc.name) != before || c.AttributeSpent() != points {
				t.Fatal("power changed purchased attribute points")
			}
			if c.RacialModifiedLimit(tc.name) != 6 || c.MagicAllocation().PowerSpent != 1.5 {
				t.Fatal("crossing the racial limit costs .5 + 1", c.MagicAllocation())
			}
			if tc.name == "Quickness" && (c.AugmentedQuickness() != 7 || c.Reaction() != 5 || c.CombatPool() != 6) {
				t.Fatal("derived Quickness", c.AugmentedQuickness(), c.Reaction(), c.CombatPool())
			}
			if tc.name == "Body" && c.PhysicalAugmentation().Body != 7 {
				t.Fatal("physical Body did not increase")
			}
			if tc.name == "Strength" && c.PhysicalAugmentation().MeleeStrength != 7 {
				t.Fatal("melee Strength did not increase")
			}
		})
	}
	c := adeptReflexFixture()
	c.Attributes["Quickness"] = 5
	adeptAttributeCatalog(t, c, 4836)
	adeptAttributeCatalog(t, c, 4837)
	if c.BiologicalNaturalAttribute("Quickness") != 7 || c.MagicAllocation().PowerSpent != 1.5 || c.RacialModifiedLimit("Quickness") != 6 {
		t.Fatal("normal and above-limit power failed", c.MagicAllocation())
	}
	c.AdeptPowers[0].Rating = 2
	if c.BiologicalNaturalAttribute("Quickness") != 8 || c.MagicAllocation().PowerSpent != 2 || !strings.Contains(strings.Join(c.AdeptLevelIssues(), " "), "exceed racial modified limit") {
		t.Fatal("multiple levels above limit failed", c.MagicAllocation())
	}
}

func TestImprovedPhysicalAttributeSaveExportAndRemoval(t *testing.T) {
	c := adeptReflexFixture()
	c.Attributes["Quickness"] = 4
	adeptAttributeCatalog(t, c, 4836)
	c.AdeptPowers[0].Rating = 2
	c.AdeptPowers[0].Modifiers = "+1RCK"
	var html bytes.Buffer
	if err := c.ExportHTML(&html); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html.String(), "<td>Quickness</td><td>6</td>") || !strings.Contains(html.String(), "Point cost: 1") {
		t.Fatal("sheet did not show attribute and recalculated total", html.String()[:min(900, html.Len())])
	}
	path := filepath.Join(t.TempDir(), "adept.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BiologicalNaturalAttribute("Quickness") != 6 || loaded.MagicAllocation().PowerSpent != 1 || loaded.AdeptPowers[0].PointCost == nil || *loaded.AdeptPowers[0].PointCost != 1 || loaded.AdeptPowers[0].Modifiers != "+2QCK" {
		t.Fatal("reloading lost effective level/cost", loaded.AdeptPowers, loaded.MagicAllocation())
	}
	if err := loaded.ReplacePossession("Adept powers", 0, nil); err != nil {
		t.Fatal(err)
	}
	if loaded.BiologicalNaturalAttribute("Quickness") != 4 || loaded.MagicAllocation().PowerSpent != 0 {
		t.Fatal("removal did not recalculate")
	}
}

func TestImprovedPhysicalAttributeFormsAndValidation(t *testing.T) {
	c := adeptReflexFixture()
	c.AdeptPowers = []Possession{{Name: "Imp. Physical Attr.(QCK)*", Rating: 2}}
	if c.AugmentedQuickness() != 6 || c.MagicAllocation().PowerSpent != 1 {
		t.Fatal("legacy power name failed")
	}
	c.MagicType = "Mundane"
	if c.AugmentedQuickness() != 4 {
		t.Fatal("mundane character got adept bonus")
	}
	c.MagicType = "Adept"
	c.AdeptPowers[0].Quantity = 2
	if c.AugmentedQuickness() != 4 || !strings.Contains(strings.Join(c.Validate(), " "), "quantity 1") {
		t.Fatal("invalid duplicate level not flagged")
	}
	s := makeShifter(t, "Wolf")
	s.BuildPoints.Magic = "Adept"
	s.AdeptPowers = []Possession{{CatalogID: 4836, Name: "Imp. Physical Attr.(QCK)*", Rating: 2}}
	s.Shapeshifter.Form = "Human"
	human := s.Reaction()
	if s.BiologicalNaturalAttribute("Quickness") != s.FormAttribute("Quickness", "Human")+2 || !strings.Contains(s.ShapeFormSummary(), fmt.Sprintf("Reaction %d", human)) {
		t.Fatal("human form bonuses absent", s.ShapeFormSummary())
	}
	s.Shapeshifter.Form = "Animal"
	if s.BiologicalNaturalAttribute("Quickness") != s.FormAttribute("Quickness", "Animal") || s.PhysicalAugmentation().Quickness != s.FormAttribute("Quickness", "Animal") {
		t.Fatal("animal form gained adept power")
	}
}

func TestImprovedPhysicalAttributeNaturalLinksAndCostOrder(t *testing.T) {
	c := adeptReflexFixture()
	c.Attributes["Quickness"] = 5
	skill := Rated{Name: "Stealth", Category: "Active", Rating: 6, LinkedAttribute: "Quickness"}
	before, _ := c.SkillPointCost(skill)
	adeptAttributeCatalog(t, c, 4837) // add the above-limit entry first
	adeptAttributeCatalog(t, c, 4836)
	if cost, _ := c.SkillPointCost(skill); before != 7 || cost != 6 {
		t.Fatal("natural attribute did not change the linked skill cost", before, cost)
	}
	if c.MagicAllocation().PowerSpent != 1.5 {
		t.Fatal("catalog ordering changed Power Point cost")
	}
	c.Career = true
	c.Karma = 50
	if err := c.AdvanceAttribute("Quickness"); err != nil {
		t.Fatal(err)
	}
	if c.Advancements[0].From != 7 || c.Advancements[0].To != 8 || c.Advancements[0].Karma != 24 || c.BiologicalNaturalAttribute("Quickness") != 8 {
		t.Fatal("career advancement ignored magical natural increase", c.Advancements)
	}
	c.LegacyMagic = new(int)
	if c.BiologicalNaturalAttribute("Quickness") != 6 || c.Reaction() != 5 {
		t.Fatal("lost Magic should suspend adept powers")
	}
}

func TestImprovedPhysicalAttributeTierPrices(t *testing.T) {
	for _, race := range []string{"Human", "Elf", "Dwarf", "Ork", "Troll"} {
		for _, tc := range []struct {
			name, code string
			id         int
		}{
			{"Body", "BOD", 4832}, {"Strength", "STR", 4834}, {"Quickness", "QCK", 4836},
		} {
			t.Run(race+"/"+tc.name, func(t *testing.T) {
				c := adeptReflexFixture()
				c.Race = race
				c.Attributes[tc.name] = 5
				natural := c.BiologicalNaturalAttribute(tc.name)
				adeptAttributeCatalog(t, c, tc.id)
				adeptAttributeCatalog(t, c, tc.id+1)
				for level := 1; level <= 6; level++ {
					for i, unit := range []float64{.5, 1} {
						got, ok := c.AdeptPowerCost(i, level)
						if !ok || got != unit*float64(level) {
							t.Fatalf("tier %d level %d: %g", i, level, got)
						}
						p := c.AdeptPowers[i]
						p.Rating = level
						if !p.NormalizePhysicalAdeptPower() || p.Modifiers != fmt.Sprintf("+%d%s", level, tc.code) || *p.PointCost != got {
							t.Fatal(p)
						}
					}
				}
				room := c.RacialModifiedLimit(tc.name) - natural
				if room < 1 {
					t.Fatal("invalid fixture")
				}
				c.AdeptPowers[0].Rating = room
				c.AdeptPowers[1].Rating = 1
				if room+1 <= c.Magic() {
					if issues := c.AdeptLevelIssues(); len(issues) != 0 {
						t.Fatal(issues)
					}
				}
				if c.BiologicalNaturalAttribute(tc.name) != c.RacialModifiedLimit(tc.name)+1 {
					t.Fatal("above-limit bonus not applied")
				}
				c.AdeptPowers[0].Rating = room + 1
				if !strings.Contains(strings.Join(c.AdeptLevelIssues(), " "), "exceed racial modified limit") {
					t.Fatal("ordinary crossing not flagged")
				}
				c.AdeptPowers[0].Rating = room - 1
				if !strings.Contains(strings.Join(c.AdeptLevelIssues(), " "), "ordinary levels first") {
					t.Fatal("premature above-limit purchase not flagged")
				}
			})
		}
	}
}

func TestPhysicalAdeptImportAndRawPreservation(t *testing.T) {
	c := adeptReflexFixture()
	fields := map[string]string{
		"Power0": "Imp._Phys._Attr.(BOD)*_[2]~1.5~+1ROD~sr3.169",
		"Power1": "Imp._Phys._Attr.(STR)~1.0~+2RTR~sr3.169",
		"Power2": "Imp._Phys._Attr.(QCK)>RACMOD~2.0~+1RCK~sr3.169",
	}
	importLegacyMagic(c, fields)
	for i, mod := range []string{"+2BOD", "+2STR", "+2QCK"} {
		p := c.AdeptPowers[i]
		if p.Rating != 2 || p.Modifiers != mod || p.Raw != fields[fmt.Sprintf("Power%d", i)] {
			t.Fatal(p)
		}
	}
	if c.MagicAllocation().PowerSpent != 4 || len(c.LegacyWarnings) != 1 {
		t.Fatal(c.MagicAllocation(), c.LegacyWarnings)
	}
	path := filepath.Join(t.TempDir(), "imported.json")
	if err := SaveJSON(path, c); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range loaded.AdeptPowers {
		if p.Raw != c.AdeptPowers[i].Raw || p.Modifiers != c.AdeptPowers[i].Modifiers || p.Rating != 2 {
			t.Fatal(p)
		}
	}
	legacy, err := ReadLegacy("testdata/archAdept.sr3")
	if err != nil {
		t.Fatal(err)
	}
	if legacy.AdeptPowers[0].Modifiers != "+1STR" || !strings.Contains(legacy.AdeptPowers[0].Raw, "+1RTR") {
		t.Fatal(legacy.AdeptPowers[0])
	}
}

func TestPhysicalAdeptCatalogIdentifiers(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, item := range cat.Entries {
		if item.Kind != "adept_powers" {
			continue
		}
		mod := fmt.Sprint(item.Fields["Mods"])
		if legacyPhysicalMod.MatchString(mod) && (strings.HasSuffix(mod, "ROD") || strings.HasSuffix(mod, "RCK") || strings.HasSuffix(mod, "RTR")) {
			t.Fatalf("malformed token remains: %s %s", item.Name, mod)
		}
		p := Possession{CatalogID: item.ID}
		if want, ok := p.PhysicalAdeptModifier(1); ok {
			count++
			if mod != want {
				t.Fatal(item.Name, mod, want)
			}
		}
	}
	if count != 6 {
		t.Fatal(count)
	}
}
