package srcapp

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestMuscleReplacementAllOfficialRatings(t *testing.T) {
	for rating := 1; rating <= 4; rating++ {
		t.Run(fmt.Sprint(rating), func(t *testing.T) {
			c := NewCharacter()
			for _, attribute := range attributeKeys {
				c.Attributes[attribute] = 4
			}
			before := c.AttributeSpent()
			adeptAttributeCatalog(t, c, 3989+rating)
			p := c.Cyberware[0]
			if p.Rating != rating || p.FixedMuscleRating() != rating {
				t.Fatal(p)
			}
			if c.CurrentAttribute("Quickness") != 4+rating || c.CurrentAttribute("Strength") != 4+rating || c.Reaction() != 4 || c.CombatPool() != (12+rating)/2 {
				t.Fatal(c.Summary())
			}
			if c.AttributeSpent() != before || c.BiologicalNaturalAttribute("Quickness") != 4 || c.BiologicalNaturalAttribute("Strength") != 4 {
				t.Fatal("cyberware changed natural ratings or point purchases")
			}
			if c.Essence() != float64(6-rating) || c.ResourceAllocation().Spent != 20000*rating {
				t.Fatal("wrong published Essence or price", c.Essence(), c.ResourceAllocation())
			}
			if !strings.Contains(c.Summary(), fmt.Sprintf("Quickness: %d (natural 4)", 4+rating)) {
				t.Fatal("overview hides muscle bonuses")
			}
			var html bytes.Buffer
			if err := c.ExportHTML(&html); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(html.String(), fmt.Sprintf("<td>Strength</td><td>%d (natural 4)</td>", 4+rating)) {
				t.Fatal("HTML hides muscle bonuses")
			}
			p.Grade = "Alpha"
			if err := c.ReplacePossession("Cyberware", 0, &p); err != nil {
				t.Fatal(err)
			}
			if !closeEnough(c.Essence(), 6-.8*float64(rating)) || c.ResourceAllocation().Spent != 40000*rating || c.CurrentAttribute("Quickness") != 4+rating {
				t.Fatal("grade changed effects or wrong cost", c.Essence(), c.ResourceAllocation())
			}
			path := filepath.Join(t.TempDir(), "muscle.json")
			if err := SaveJSON(path, c); err != nil {
				t.Fatal(err)
			}
			reloaded, err := LoadJSON(path)
			if err != nil {
				t.Fatal(err)
			}
			if reloaded.CurrentAttribute("Strength") != 4+rating {
				t.Fatal("save/reopen lost bonus")
			}
			if err := reloaded.ReplacePossession("Cyberware", 0, nil); err != nil {
				t.Fatal(err)
			}
			if reloaded.CurrentAttribute("Strength") != 4 || reloaded.CurrentAttribute("Quickness") != 4 || reloaded.Essence() != 6 {
				t.Fatal("removal failed to restore values")
			}
		})
	}
}

func TestManualLegacyMuscleReplacement(t *testing.T) {
	c := NewCharacter()
	for _, attribute := range attributeKeys {
		c.Attributes[attribute] = 4
	}
	c.Cyberware = []Possession{{Name: "Muscle Replac. [2](A)-used", Rating: 1}}
	if c.CurrentAttribute("Strength") != 6 || c.CurrentAttribute("Quickness") != 6 || c.Reaction() != 4 {
		t.Fatal(c.Summary())
	}
	c.Bioware = []Possession{{CatalogID: 4688}}
	if c.CurrentAttribute("Strength") != 4 || c.CurrentAttribute("Quickness") != 4 || len(c.PhysicalAugmentation().Issues) == 0 {
		t.Fatal("incompatible muscle systems not detected")
	}
}

func TestAdeptPowerLevelCostsAndEffects(t *testing.T) {
	c := adeptReflexFixture()
	c.Attributes["Willpower"] = 4
	adeptAttributeCatalog(t, c, 4801)
	adeptAttributeCatalog(t, c, 4878)
	adeptAttributeCatalog(t, c, 4799)
	c.AdeptPowers[1].Rating = 3
	c.AdeptPowers[2].Rating = 2
	if c.CombatPool() != 8 || c.MysticArmor() != 3 || c.MagicAllocation().PowerSpent != 4 {
		t.Fatal(c.Summary(), c.MagicAllocation())
	}
	if c.AdeptPowers[0].Rating != 2 {
		t.Fatal("fixed power level not shown")
	}
	if !strings.Contains(c.AdeptEffectsSummary(), "Mystic Armor: +3 Impact") || !strings.Contains(c.AdeptEffectsSummary(), "Combat Sense +2") {
		t.Fatal(c.AdeptEffectsSummary())
	}
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, level int
		cost      float64
	}{{4812, 1, 1}, {4855, 3, .75}, {4872, 1, .25}, {4856, 2, .5}} {
		p := adeptReflexFixture()
		for _, item := range cat.Entries {
			if item.ID == tc.id {
				p.AddItem(item)
				break
			}
		}
		p.AdeptPowers[0].Rating = tc.level
		if p.MagicAllocation().PowerSpent != tc.cost {
			t.Fatal(tc, p.MagicAllocation())
		}
	}
	c.AdeptPowers[1].Rating = 7
	if !strings.Contains(strings.Join(c.AdeptLevelIssues(), " "), "exceed Magic") {
		t.Fatal("missing level cap")
	}
}

func TestImprovedAbilityAndBiowareReflexRules(t *testing.T) {
	c := adeptReflexFixture()
	c.Skills = []Rated{{Name: "Pistols", Rating: 4, Category: "Active", LinkedAttribute: "Quickness"}, {Name: "Rifles", Rating: 4, Category: "Active", LinkedAttribute: "Quickness"}}
	c.AdeptPowers = []Possession{{CatalogID: 4828, Name: "Improved Ability (Combat)", Notes: "Pistols", Rating: 4}, {CatalogID: 4828, Name: "Improved Ability (Combat)", Notes: "Rifles", Rating: 3}}
	if len(c.AdeptLevelIssues()) != 0 || c.ImprovedAbilityDice(c.Skills[0]) != 4 || c.ImprovedAbilityDice(c.Skills[1]) != 3 || c.MagicAllocation().PowerSpent != 3.5 {
		t.Fatal(c.AdeptLevelIssues(), c.MagicAllocation())
	}
	c.AdeptPowers[1].Rating = 5
	if !strings.Contains(strings.Join(c.AdeptLevelIssues(), " "), "base skill or Magic") {
		t.Fatal("missing skill cap")
	}
	c.AdeptPowers = []Possession{{CatalogID: 4839}, {CatalogID: 4882, Rating: 2}}
	c.Bioware = []Possession{{CatalogID: 4744}}
	if got := c.ReflexAugmentation(); got.Reaction != 4 || got.Dice != 2 || len(got.Issues) != 0 {
		t.Fatal(got)
	}
	c.Bioware = append(c.Bioware, Possession{CatalogID: 4740})
	if !strings.Contains(strings.Join(c.AdeptLevelIssues(), " "), "Pain Resistance is incompatible") {
		t.Fatal("missing incompatibility")
	}
}

func TestLegacyMagicArchetypes(t *testing.T) {
	c, err := ReadLegacy("testdata/archAdept.sr3")
	if err != nil {
		t.Fatal(err)
	}
	if c.MagicChoice() != "Adept" || c.Magic() != 6 || len(c.AdeptPowers) != 5 || c.CurrentAttribute("Strength") != 7 || c.Reaction() != 8 || c.InitiativeDice() != 2 || c.MagicAllocation().PowerSpent != 6 {
		t.Fatal(c.Summary(), c.AdeptPowers)
	}
	if c.ImprovedAbilityDice(c.Skills[5]) != 1 {
		t.Fatal(c.Skills[5], c.AdeptPowers[1])
	}
	m, err := ReadLegacy("testdata/archCombatMage.sr3")
	if err != nil {
		t.Fatal(err)
	}
	if m.MagicChoice() != "Full Magician" || len(m.Spells) != 7 || len(m.MagicGear) == 0 || m.Spells[0].Rating < 1 {
		t.Fatal(m.MagicChoice(), m.Spells, m.MagicGear)
	}
	merc, err := ReadLegacy("testdata/archMercenary.sr3")
	if err != nil {
		t.Fatal(err)
	}
	if merc.CurrentAttribute("Strength") != 11 || merc.CurrentAttribute("Quickness") != 7 || merc.Reaction() != 5 {
		t.Fatal(merc.Summary())
	}
}

func closeEnough(a, b float64) bool { return a-b < 1e-8 && b-a < 1e-8 }
