package srcapp

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func adeptReflexFixture() *Character {
	c := NewCharacter()
	c.MagicType = "Adept"
	c.Priority = map[string]string{"Magic": "B", "Attributes": "A", "Skills": "C", "Resources": "D", "Race": "E"}
	c.Attributes["Quickness"], c.Attributes["Intelligence"] = 4, 4
	return c
}

func TestImprovedReflexesCatalogLevels(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for i, cost := range []float64{2, 3, 5} {
		level := i + 1
		t.Run(fmt.Sprint(level), func(t *testing.T) {
			c := adeptReflexFixture()
			for _, item := range cat.Entries {
				if item.ID == 4837+level {
					c.AddItem(item)
					break
				}
			}
			if len(c.AdeptPowers) != 1 || c.MagicAllocation().PowerSpent != cost {
				t.Fatal("catalog selection or cost", c.AdeptPowers)
			}
			wantR, wantD := 4+2*level, 1+level
			if c.Reaction() != wantR || c.InitiativeDice() != wantD {
				t.Fatal(c.Reaction(), c.InitiativeDice())
			}
			if c.CyberReactionMod() != 0 {
				t.Fatal("adept bonus classified as cyberware")
			}
			if !strings.Contains(c.Summary(), fmt.Sprintf("Reaction %d • Initiative %d + %dD6", wantR, wantR, wantD)) {
				t.Fatal("summary missing bonus")
			}
			var html bytes.Buffer
			if err := c.ExportHTML(&html); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(html.String(), fmt.Sprintf("<td>Reaction</td><td>%d</td>", wantR)) || !strings.Contains(html.String(), fmt.Sprintf("<td>Initiative</td><td>%d + %dD6</td>", wantR, wantD)) {
				t.Fatal("HTML export missing corrected initiative")
			}
			path := filepath.Join(t.TempDir(), "adept.json")
			if err := SaveJSON(path, c); err != nil {
				t.Fatal(err)
			}
			restored, err := LoadJSON(path)
			if err != nil {
				t.Fatal(err)
			}
			if restored.Reaction() != wantR || restored.InitiativeDice() != wantD {
				t.Fatal("save/reload lost bonus")
			}
			if err := restored.ReplacePossession("Adept powers", 0, nil); err != nil {
				t.Fatal(err)
			}
			if restored.Reaction() != 4 || restored.InitiativeDice() != 1 {
				t.Fatal("removal failed to recalculate")
			}
		})
	}
}

func TestImprovedReflexesNoStacking(t *testing.T) {
	c := adeptReflexFixture()
	c.AdeptPowers = []Possession{{CatalogID: 4839}, {CatalogID: 4838}}
	r := c.ReflexAugmentation()
	if r.Reaction != 4 || r.Dice != 2 || len(r.Issues) == 0 {
		t.Fatal(r)
	}
	c.AdeptPowers = c.AdeptPowers[:1]
	for _, tc := range []struct {
		cy, bio []Possession
		r, d    int
	}{
		{[]Possession{{CatalogID: 4075}}, nil, 2, 1},
		{[]Possession{{CatalogID: 4004}}, nil, 1, 0},
		{nil, []Possession{{CatalogID: 4744}}, 0, 1},
	} {
		c.Cyberware, c.Bioware = tc.cy, tc.bio
		r = c.ReflexAugmentation()
		if r.Reaction != tc.r || r.Dice != tc.d || len(r.Issues) == 0 {
			t.Fatal(r)
		}
	}
}

func TestImprovedReflexesLegacyAndForms(t *testing.T) {
	c := adeptReflexFixture()
	c.AdeptPowers = []Possession{{Name: "Imp. Reflexes Level 3", Rating: 1}}
	if c.Reaction() != 10 || c.InitiativeDice() != 4 {
		t.Fatal("legacy name failed")
	}
	c.AdeptPowers = []Possession{{Name: "Improved Reflexes", Rating: 2}}
	if c.Reaction() != 8 || c.InitiativeDice() != 3 {
		t.Fatal("legacy rating failed")
	}
	c.MagicType = "Mundane"
	if c.Reaction() != 4 || c.InitiativeDice() != 1 {
		t.Fatal("mundane gained adept bonuses")
	}
	s := makeShifter(t, "Wolf")
	s.BuildPoints.Magic = "Adept"
	human, animal, dice := s.FormReaction("Human"), s.FormReaction("Animal"), s.FormInitiativeDice("Animal")
	s.AdeptPowers = []Possession{{CatalogID: 4839}}
	if s.FormReaction("Human") != human+4 || s.FormInitiativeDice("Human") != 3 {
		t.Fatal("human form")
	}
	s.Shapeshifter.Form = "Animal"
	if s.Reaction() != animal || s.InitiativeDice() != dice {
		t.Fatal("animal form gained adept bonus")
	}
}
